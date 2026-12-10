package chat

import (
	"sync"

	"gocode/internal/agent"
)

// eventQueue schedules one UI callback for all events waiting for the next
// frame. A terminal callback posted after Run returns still follows the
// last batch. It never holds the lock while calling the UI.
type eventQueue struct {
	mu      sync.Mutex
	pending []agent.Event
	post    func(func())
	apply   func([]agent.Event)
}

func (q *eventQueue) push(ev agent.Event) {
	q.mu.Lock()
	first := len(q.pending) == 0
	q.pending = append(q.pending, ev)
	q.mu.Unlock()
	if first {
		q.post(q.flush)
	}
}

func (q *eventQueue) flush() {
	q.mu.Lock()
	batch := q.pending
	q.pending = nil
	q.mu.Unlock()
	q.apply(batch)
}
