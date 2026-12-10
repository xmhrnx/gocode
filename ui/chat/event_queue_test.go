package chat

import (
	"slices"
	"testing"

	"gocode/internal/agent"
)

func TestEventQueuePreservesOrderWithOnePostPerBatch(t *testing.T) {
	var callbacks []func()
	var got []string
	q := eventQueue{
		post: func(fn func()) { callbacks = append(callbacks, fn) },
		apply: func(batch []agent.Event) {
			for _, ev := range batch {
				got = append(got, ev.Text)
			}
		},
	}
	for _, s := range []string{"thinking", "text", "commit"} {
		q.push(agent.Event{Text: s})
	}
	if len(callbacks) != 1 {
		t.Fatalf("posted %d callbacks for one batch", len(callbacks))
	}
	callbacks[0]()
	q.push(agent.Event{Text: "last"})
	callbacks[1]()
	if !slices.Equal(got, []string{"thinking", "text", "commit", "last"}) {
		t.Fatalf("event order = %v", got)
	}
}
