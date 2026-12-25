package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

// Clients connect while messages are broadcast.
// Run with -race to detect unsynchronized access to the clients.
func TestWebSocketServer_ConnectWhileBroadcasting(t *testing.T) {
	buzzerStream := make(chan buzzerHit)
	socket := NewWebSocketServer(buzzerStream)
	go socket.Broadcasting()

	webserver := NewWebserver("", socket, nil)
	server := httptest.NewServer(http.HandlerFunc(webserver.websocketHandler))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, _, err := websocket.DefaultDialer.Dial(url, nil)
			if err != nil {
				t.Errorf("connecting failed: %s", err)
				return
			}
			defer conn.Close()
			buzzerStream <- buzzerHit{Color: buzzerColorRed}
		}()
	}
	wg.Wait()
}
