// Package rendezvoustest is a stand-in for the rendezvous Worker, for
// tests: the same paths and behaviour, in one process.
package rendezvoustest

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/websocket"

	"gocode/internal/remote/rendezvous"
)

// Server is a running stand-in.
type Server struct {
	*httptest.Server
	mu       sync.Mutex
	desktops map[string]*websocket.Conn
	waiting  map[string]chan rendezvous.Message
}

// New starts a stand-in; Close stops it.
func New() *Server {
	s := &Server{desktops: map[string]*websocket.Conn{}, waiting: map[string]chan rendezvous.Message{}}
	mux := http.NewServeMux()
	mux.Handle("/v1/desktop/", websocket.Handler(s.desktop))
	mux.HandleFunc("/v1/phone/", s.phone)
	s.Server = httptest.NewServer(mux)
	return s
}

func (s *Server) desktop(ws *websocket.Conn) {
	room := strings.TrimPrefix(ws.Request().URL.Path, "/v1/desktop/")
	s.mu.Lock()
	s.desktops[room] = ws
	s.mu.Unlock()
	for {
		var msg rendezvous.Message
		if websocket.JSON.Receive(ws, &msg) != nil {
			break
		}
		s.mu.Lock()
		reply := s.waiting[msg.ID]
		s.mu.Unlock()
		if msg.Type == rendezvous.TypeAnswer && reply != nil {
			reply <- msg
		}
	}
	s.mu.Lock()
	if s.desktops[room] == ws {
		delete(s.desktops, room)
	}
	s.mu.Unlock()
}

func (s *Server) phone(w http.ResponseWriter, r *http.Request) {
	room := strings.TrimPrefix(r.URL.Path, "/v1/phone/")
	s.mu.Lock()
	desk := s.desktops[room]
	s.mu.Unlock()
	if desk == nil {
		http.Error(w, "the desktop is offline", http.StatusNotFound)
		return
	}
	websocket.Handler(func(ws *websocket.Conn) {
		var offer rendezvous.Message
		if websocket.JSON.Receive(ws, &offer) != nil {
			return
		}
		id := newID()
		reply := make(chan rendezvous.Message, 1)
		s.mu.Lock()
		s.waiting[id] = reply
		s.mu.Unlock()
		offer.ID = id
		_ = websocket.JSON.Send(desk, offer)
		select {
		case answer := <-reply:
			answer.ID = ""
			_ = websocket.JSON.Send(ws, answer)
		case <-time.After(15 * time.Second):
		}
	}).ServeHTTP(w, r)
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
