package chat

import (
	"bufio"
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// doesNotBlock fails the test when fn takes far longer than it should.
func doesNotBlock(t *testing.T, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		fn()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal(what, "is blocked by a client that stopped reading")
	}
}

// A client that stopped reading has a full buffer. Telling it something must
// not wait for room while holding its lock, because Broadcast needs that lock.
func TestFullClientDoesNotBlockBroadcast(t *testing.T) {
	s := newServer(nil)
	client := &Client{Id: 1, server: s, send: make(chan []byte, 1), User: &models.User{ID: "user"}}
	s.clients[client.Id] = client
	client.send <- []byte("unread")

	doesNotBlock(t, "sendPayload", func() { client.sendAction("message") })
	doesNotBlock(t, "Broadcast", func() {
		if err := s.Broadcast(events.EventPayload{"type": "MESSAGE"}); err != nil {
			t.Error(err)
		}
	})

	select {
	case id := <-s.unregister:
		if id != client.Id {
			t.Errorf("client %d was dropped, want %d", id, client.Id)
		}
	case <-time.After(20 * time.Second):
		t.Error("the client that stopped reading was not dropped")
	}
}

// pipeHijacker serves a websocket over a net.Pipe, where every write waits for
// the other side to read it.
type pipeHijacker struct {
	http.ResponseWriter
	conn net.Conn
}

func (p pipeHijacker) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return p.conn, bufio.NewReadWriter(bufio.NewReader(p.conn), bufio.NewWriter(p.conn)), nil
}

func TestSlowWriteDoesNotHoldTheClientLock(t *testing.T) {
	serverSide, browserSide := net.Pipe()
	defer browserSide.Close()

	request := httptest.NewRequest(http.MethodGet, "/ws", nil)
	for name, value := range map[string]string{
		"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ==",
	} {
		request.Header.Set(name, value)
	}
	response := make(chan error, 1)
	browser := bufio.NewReader(browserSide)
	go func() {
		_, err := http.ReadResponse(browser, request)
		response <- err
	}()
	conn, err := upgrader.Upgrade(pipeHijacker{httptest.NewRecorder(), serverSide}, request, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-response; err != nil {
		t.Fatal(err)
	}

	client := &Client{conn: conn, send: make(chan []byte, 2), User: &models.User{ID: "user"}}
	client.send <- []byte("first")
	client.send <- bytes.Repeat([]byte("x"), 100_000)
	go client.writePump()

	// The first byte has arrived, so the rest of the write is waiting.
	if _, err := browserSide.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	doesNotBlock(t, "close", client.close)
}
