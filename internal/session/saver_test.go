package session

import (
	"sync/atomic"
	"testing"
)

func TestSaverWritesTheNewestSave(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	var saver Saver
	var failures atomic.Int32
	for i := range 50 {
		saver.Save(store, &Session{ID: "chat", Title: string(rune('a' + i%26))}, func(error) { failures.Add(1) })
	}
	Wait()
	got, err := store.Load("chat")
	if err != nil {
		t.Fatal(err)
	}
	if want := string(rune('a' + 49%26)); got.Title != want {
		t.Errorf("title = %q, want the newest, %q", got.Title, want)
	}
	if failures.Load() != 0 {
		t.Errorf("%d saves failed", failures.Load())
	}
}
