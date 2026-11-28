set dotenv-load

APP_NAME := "slyb"

default:
    @just --list

build: palette
    go build -ldflags "-X github.com/slyotis/slybrowser/internal/slyb.Version=${SLYB_VERSION:-dev}" -o dist/{{APP_NAME}} ./cmd/slyb

install: install-cli
    `go env GOPATH`/bin/{{APP_NAME}} install

install-cli: build
    install -m 755 dist/{{APP_NAME}} `go env GOPATH`/bin/{{APP_NAME}}
    `go env GOPATH`/bin/{{APP_NAME}} version

install-cli-completion: install-cli
    `go env GOPATH`/bin/{{APP_NAME}} completion --auto

install-cli-skill: install-cli
    `go env GOPATH`/bin/{{APP_NAME}} skill install

test name="":
    go vet ./...
    go test ./... {{ if name != "" { "-run " + quote(name) } else { "" } }}

dev *args:
    go run ./cmd/slyb {{args}}

import source *args:
    go run ./cmd/import {{source}} {{args}}

icon:
    mkdir -p dist/slyb.iconset
    for size in 16 32 128 256 512; do rsvg-convert -w $size -h $size app/owl.svg -o dist/slyb.iconset/icon_${size}x${size}.png; rsvg-convert -w $((size * 2)) -h $((size * 2)) app/owl.svg -o dist/slyb.iconset/icon_${size}x${size}@2x.png; done
    iconutil -c icns dist/slyb.iconset -o app/slyb.icns
    rsvg-convert -w 256 -h 256 app/owl.svg -o raycast/slyb.png

palette:
    mkdir -p raycast/bin
    swiftc -O app/palette.swift -o raycast/bin/slyb-palette
