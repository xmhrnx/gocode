package host

import (
	"context"
	"sync"
	"time"

	"gocode/internal/remote/direct"
	"gocode/internal/remote/rendezvous"
)

// relayGrace keeps the desktop in its rendezvous room this long after
// its agent stops working, so a device away from home sees how it ended.
const relayGrace = 2 * time.Minute

// relayRetry is how long the desktop waits before reconnecting.
const relayRetry = 10 * time.Second

// relayLoop keeps the desktop in its rendezvous room until stopped, and
// takes the devices that connect directly after being introduced.
type relayLoop struct {
	cancel context.CancelFunc
	url    string
	mu     sync.Mutex
	in     bool
}

// SetWorking tells the host whether an agent is working: the desktop is
// in its rendezvous room only then, and for a while after.
func (h *Host) SetWorking(working bool) {
	h.mu.Lock()
	changed := h.working != working
	h.working = working
	if changed && h.grace != nil {
		h.grace.Stop() // an earlier pause's timer would cut this one short
		h.grace = nil
	}
	if changed && !working {
		h.grace = time.AfterFunc(relayGrace, h.syncRelay)
	}
	h.mu.Unlock()
	if changed && working {
		h.syncRelay()
	}
}

// syncRelay joins or leaves the room to match the settings and whether
// an agent works.
func (h *Host) syncRelay() {
	h.mu.Lock()
	want := h.relayURL != "" && h.listener != nil && h.working
	loop := h.relay
	if loop != nil && (!want || loop.url != h.relayURL) {
		h.relay = nil
		loop.cancel()
		loop = nil
	}
	if want && loop == nil {
		ctx, cancel := context.WithCancel(context.Background())
		loop = &relayLoop{cancel: cancel, url: h.relayURL}
		h.relay = loop
		go loop.run(ctx, h)
	}
	h.mu.Unlock()
	h.changed()
}

func (l *relayLoop) connected() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.in
}

func (l *relayLoop) set(in bool, h *Host) {
	l.mu.Lock()
	l.in = in
	l.mu.Unlock()
	h.changed()
}

// run opens the UDP endpoint devices connect to, holds the room and
// answers each offer, reconnecting after a failure.
func (l *relayLoop) run(ctx context.Context, h *Host) {
	ep, err := direct.Open()
	if err != nil {
		return
	}
	defer ep.Close()
	ln, err := ep.Listen()
	if err != nil {
		return
	}
	defer ln.Close()
	go func() {
		for {
			stream, err := ln.Accept(ctx)
			if err != nil {
				return
			}
			go h.serve(stream)
		}
	}()
	for ctx.Err() == nil {
		control, err := rendezvous.Listen(ctx, l.url, h.cfg.Room)
		if err == nil {
			l.set(true, h)
			stop := context.AfterFunc(ctx, func() { control.Close() })
			for {
				offer, err := control.Next()
				if err != nil {
					break
				}
				go func() {
					ep.Punch(offer.Candidates)
					_ = control.Answer(offer.ID, ep.Candidates(ctx))
				}()
			}
			stop()
			control.Close()
			l.set(false, h)
		}
		select {
		case <-ctx.Done():
		case <-time.After(relayRetry):
		}
	}
}
