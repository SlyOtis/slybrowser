package slyb

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"

	"golang.org/x/net/websocket"
)

const remoteUpstream = "ws://127.0.0.1:9222/session"

type proxyClient struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (client *proxyClient) send(message any) {
	client.mu.Lock()
	defer client.mu.Unlock()
	_ = websocket.JSON.Send(client.conn, message)
}

type proxyRoute struct {
	client *proxyClient
	id     json.RawMessage
	method string
}

type RemoteProxy struct {
	mu          sync.Mutex
	upstream    *websocket.Conn
	clients     map[*proxyClient]bool
	routes      map[int]proxyRoute
	next        int
	session     json.RawMessage
	upstreamURL string
}

func NewRemoteProxy(upstream string) *RemoteProxy {
	return &RemoteProxy{upstreamURL: upstream, clients: map[*proxyClient]bool{}, routes: map[int]proxyRoute{}}
}

func (proxy *RemoteProxy) connect() error {
	if proxy.upstream != nil {
		return nil
	}
	conn, err := websocket.Dial(proxy.upstreamURL, "", "http://127.0.0.1")
	if err != nil {
		return err
	}
	proxy.upstream = conn
	go proxy.pump(conn)
	return nil
}

func (proxy *RemoteProxy) pump(conn *websocket.Conn) {
	for {
		var message map[string]json.RawMessage
		if err := websocket.JSON.Receive(conn, &message); err != nil {
			break
		}
		var id int
		if raw, ok := message["id"]; ok && json.Unmarshal(raw, &id) == nil {
			proxy.mu.Lock()
			route, found := proxy.routes[id]
			delete(proxy.routes, id)
			proxy.mu.Unlock()
			if found {
				if route.method == "session.new" {
					var kind string
					_ = json.Unmarshal(message["type"], &kind)
					if kind == "success" {
						proxy.mu.Lock()
						proxy.session = message["result"]
						proxy.mu.Unlock()
					}
				}
				message["id"] = route.id
				route.client.send(message)
			}
			continue
		}
		proxy.mu.Lock()
		clients := make([]*proxyClient, 0, len(proxy.clients))
		for client := range proxy.clients {
			clients = append(clients, client)
		}
		proxy.mu.Unlock()
		for _, client := range clients {
			client.send(message)
		}
	}
	proxy.mu.Lock()
	if proxy.upstream == conn {
		proxy.upstream, proxy.session = nil, nil
	}
	proxy.mu.Unlock()
}

func (proxy *RemoteProxy) handle(conn *websocket.Conn) {
	client := &proxyClient{conn: conn}
	proxy.mu.Lock()
	proxy.clients[client] = true
	proxy.mu.Unlock()
	defer func() {
		proxy.mu.Lock()
		delete(proxy.clients, client)
		last := len(proxy.clients) == 0
		upstream := proxy.upstream
		proxy.mu.Unlock()
		if last && upstream != nil {
			_ = upstream.Close()
		}
	}()
	for {
		var message map[string]json.RawMessage
		if err := websocket.JSON.Receive(conn, &message); err != nil {
			return
		}
		var method string
		_ = json.Unmarshal(message["method"], &method)
		proxy.mu.Lock()
		answered := false
		switch {
		case method == "session.new" && proxy.session != nil:
			client.send(map[string]json.RawMessage{"type": json.RawMessage(`"success"`), "id": message["id"], "result": proxy.session})
			answered = true
		case method == "session.end" && len(proxy.clients) > 1:
			client.send(map[string]json.RawMessage{"type": json.RawMessage(`"success"`), "id": message["id"], "result": json.RawMessage(`{}`)})
			answered = true
		}
		if answered {
			proxy.mu.Unlock()
			continue
		}
		if err := proxy.connect(); err != nil {
			proxy.mu.Unlock()
			client.send(map[string]any{"type": "error", "id": message["id"], "error": "unknown error", "message": err.Error()})
			continue
		}
		proxy.next++
		id := proxy.next
		proxy.routes[id] = proxyRoute{client: client, id: message["id"], method: method}
		message["id"], _ = json.Marshal(id)
		upstream := proxy.upstream
		proxy.mu.Unlock()
		if err := websocket.JSON.Send(upstream, message); err != nil {
			client.send(map[string]any{"type": "error", "id": message["id"], "error": "unknown error", "message": err.Error()})
		}
	}
}

func (proxy *RemoteProxy) Serve(ctx context.Context, port int) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	server := &http.Server{Handler: websocket.Server{Handshake: func(*websocket.Config, *http.Request) error { return nil }, Handler: proxy.handle}}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	if err := server.Serve(listener); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}
