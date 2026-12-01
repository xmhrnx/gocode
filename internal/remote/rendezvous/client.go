// Package rendezvous introduces a device to a desktop through the
// rendezvous Worker (relay/ in this repository) when they aren't on the
// same network: each tells the other the addresses it may be reached at,
// and they connect directly (package direct). The Worker passes those
// address lists and nothing else; no chat data goes through it.
//
// A desktop holds a connection to its room while its agent works; a
// device that arrives sends its addresses, the Worker hands them to the
// desktop with an ID, and the desktop's answer goes back the same way.
package rendezvous

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/websocket"
)

// ErrOffline is returned to a device whose desktop isn't in its room.
var ErrOffline = errors.New("the computer isn't reachable from here: it's off, or none of its chats is working")

// origin is sent with every connection; the Worker doesn't check it.
const origin = "https://gocode.app"

// answerWait bounds how long a device waits for the desktop's answer.
const answerWait = 15 * time.Second

// Message is what goes through the Worker: an offer of addresses from a
// device, or the desktop's answer to the offer with the same ID.
type Message struct {
	Type       string   `json:"type"`
	ID         string   `json:"id,omitempty"`
	Candidates []string `json:"candidates"`
}

// Message types.
const (
	TypeOffer  = "offer"
	TypeAnswer = "answer"
)

// Introduce sends this device's addresses to the desktop in room and
// returns the desktop's.
func Introduce(ctx context.Context, base, room string, candidates []string) ([]string, error) {
	ws, err := dial(ctx, base, "phone/"+room)
	var dialErr *websocket.DialError
	if errors.As(err, &dialErr) && dialErr.Err == websocket.ErrBadStatus {
		return nil, ErrOffline // the Worker answers 404 when no desktop is in the room
	}
	if err != nil {
		return nil, err
	}
	defer ws.Close()
	if err := websocket.JSON.Send(ws, Message{Type: TypeOffer, Candidates: candidates}); err != nil {
		return nil, err
	}
	_ = ws.SetReadDeadline(time.Now().Add(answerWait))
	var answer Message
	if err := websocket.JSON.Receive(ws, &answer); err != nil || answer.Type != TypeAnswer {
		return nil, fmt.Errorf("the computer didn't answer")
	}
	return answer.Candidates, nil
}

// Control is a desktop's connection to its room.
type Control struct{ ws *websocket.Conn }

// Listen connects the desktop to its room.
func Listen(ctx context.Context, base, room string) (*Control, error) {
	ws, err := dial(ctx, base, "desktop/"+room)
	if err != nil {
		return nil, err
	}
	return &Control{ws: ws}, nil
}

// Next waits for a device's offer.
func (c *Control) Next() (Message, error) {
	for {
		var msg Message
		if err := websocket.JSON.Receive(c.ws, &msg); err != nil {
			return Message{}, err
		}
		if msg.Type == TypeOffer && msg.ID != "" {
			return msg, nil
		}
	}
}

// Answer sends the desktop's addresses to the device that offered id.
func (c *Control) Answer(id string, candidates []string) error {
	return websocket.JSON.Send(c.ws, Message{Type: TypeAnswer, ID: id, Candidates: candidates})
}

// Close disconnects the desktop from its room.
func (c *Control) Close() error { return c.ws.Close() }

func dial(ctx context.Context, base, path string) (*websocket.Conn, error) {
	target, err := wsURL(base, path)
	if err != nil {
		return nil, err
	}
	config, err := websocket.NewConfig(target, origin)
	if err != nil {
		return nil, err
	}
	return config.DialContext(ctx)
}

// wsURL turns the Worker's address (https://… or http://…) into the
// WebSocket address of path.
func wsURL(base, path string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(base), "/"))
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("the rendezvous address %q isn't a web address", base)
	}
	switch u.Scheme {
	case "https", "wss":
		u.Scheme = "wss"
	case "http", "ws":
		u.Scheme = "ws"
	default:
		return "", fmt.Errorf("the rendezvous address %q isn't a web address", base)
	}
	return u.String() + "/v1/" + path, nil
}
