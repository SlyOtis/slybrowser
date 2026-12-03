package slyb

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/websocket"
)

func TestReadFileName(t *testing.T) {
	if got := readFileName(2, "https://www.linkedin.com/in/jeff/?a=1"); got != "003-www-linkedin-com-in-jeff.txt" {
		t.Fatalf("got %s", got)
	}
}

func TestIdleDefaults(t *testing.T) {
	idle := Idle{BackgroundUnloadAfterMinutes: 3}.filled()
	if idle.BackgroundUnloadAfterMinutes != 3 || idle.UnloadAfterMinutes != 60 || idle.MemoryPressureAfterMinutes != 10 || idle.TabMemoryLimitMB != 1024 || idle.MemoryPressureFreePercent != 15 {
		t.Fatalf("got %+v", idle)
	}
}

func TestRemoteProxyServesTwoClientsOneSession(t *testing.T) {
	sessions := 0
	upstream := httptest.NewServer(websocket.Server{
		Handshake: func(*websocket.Config, *http.Request) error { return nil },
		Handler: func(conn *websocket.Conn) {
			for {
				var message map[string]any
				if websocket.JSON.Receive(conn, &message) != nil {
					return
				}
				if message["method"] == "session.new" {
					sessions++
				}
				_ = websocket.JSON.Send(conn, map[string]any{"type": "success", "id": message["id"], "result": map[string]any{"sessionId": "one", "echo": message["method"]}})
			}
		},
	})
	defer upstream.Close()
	proxy := NewRemoteProxy("ws" + strings.TrimPrefix(upstream.URL, "http"))
	front := httptest.NewServer(websocket.Server{Handshake: func(*websocket.Config, *http.Request) error { return nil }, Handler: proxy.handle})
	defer front.Close()
	dial := func() *websocket.Conn {
		conn, err := websocket.Dial("ws"+strings.TrimPrefix(front.URL, "http"), "", "http://127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	ask := func(conn *websocket.Conn, id int) map[string]any {
		if err := websocket.JSON.Send(conn, map[string]any{"id": id, "method": "session.new", "params": map[string]any{}}); err != nil {
			t.Fatal(err)
		}
		var answer map[string]any
		if err := websocket.JSON.Receive(conn, &answer); err != nil {
			t.Fatal(err)
		}
		return answer
	}
	one, two := dial(), dial()
	first, second := ask(one, 7), ask(two, 9)
	if first["id"] != float64(7) || second["id"] != float64(9) {
		raw, _ := json.Marshal([]any{first, second})
		t.Fatalf("ids not restored: %s", raw)
	}
	if sessions != 1 {
		t.Fatalf("upstream saw %d session.new", sessions)
	}
}
