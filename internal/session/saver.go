package session

import (
	"sync"
	"time"
)

// saveGap is the least time between two saves of one chat. A running
// agent changes the chat many times a second, and each save writes all
// of it, which grows with the chat.
const saveGap = time.Second

var (
	// pendingSaves are the saves not yet written, for Wait.
	pendingSaves sync.WaitGroup
	// quitting is closed by Wait, which cuts the gap between saves short.
	quitting = make(chan struct{})
	quitOnce sync.Once
)

// Saver writes one chat in the background, one save at a time: a save
// asked for while another is being written replaces any that waits, so
// only the newest is written, and saves are at least saveGap apart. The
// zero value is ready to use.
type Saver struct {
	mu      sync.Mutex
	next    *Session
	running bool
}

// Save writes sess, a snapshot the caller no longer changes, soon. onErr
// is called, from the writing goroutine, if writing fails.
func (s *Saver) Save(store Store, sess *Session, onErr func(error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = sess
	if s.running {
		return
	}
	s.running = true
	pendingSaves.Add(1)
	go s.write(store, onErr)
}

func (s *Saver) write(store Store, onErr func(error)) {
	defer pendingSaves.Done()
	for {
		s.mu.Lock()
		sess := s.next
		s.next = nil
		if sess == nil {
			s.running = false
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
		if err := store.Save(sess); err != nil && onErr != nil {
			onErr(err)
		}
		select {
		case <-time.After(saveGap):
		case <-quitting:
		}
	}
}

// Wait waits for every chat's pending save to be written, for quitting.
// The gap between saves is cut short: what waits is written at once.
func Wait() {
	quitOnce.Do(func() { close(quitting) })
	pendingSaves.Wait()
}
