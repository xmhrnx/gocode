package session

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gocode/internal/settings"
)

// Store keeps sessions as one JSON file each in a folder.
type Store struct {
	Dir string
}

// Save writes the session.
func (s Store) Save(sess *Session) error {
	// Encoded straight into the file: a long chat is many megabytes, and
	// it's saved often.
	return settings.WriteFileAtomicFunc(s.path(sess.ID), func(w io.Writer) error {
		if err := json.NewEncoder(w).Encode(sess); err != nil {
			return fmt.Errorf("encode session: %w", err)
		}
		return nil
	})
}

// Load reads the session with the given ID.
func (s Store) Load(id string) (*Session, error) {
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}
	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, fmt.Errorf("parse session %s: %w", id, err)
	}
	if sess.ToolDisplays == nil {
		sess.ToolDisplays = map[string]string{}
	}
	sess.repair()
	return &sess, nil
}

// Delete removes the session.
func (s Store) Delete(id string) error {
	if dir := MediaCacheDir(id); dir != "" {
		_ = os.RemoveAll(dir) // only copies made for opening
	}
	return os.Remove(s.path(id))
}

// List returns summaries of every stored session, newest first. Files
// that fail to parse are skipped, so one corrupt file can't hide the rest.
func (s Store) List() ([]Summary, error) {
	entries, err := os.ReadDir(s.Dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	var summaries []Summary
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok {
			continue
		}
		if summary, err := s.readSummary(id); err == nil {
			summaries = append(summaries, summary)
		}
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Updated.After(summaries[j].Updated) })
	return summaries, nil
}

// readSummary decodes only the summary fields, skipping the messages.
// Summaries are cached by file and modification time: remote access
// lists every chat often, and most haven't changed.
func (s Store) readSummary(id string) (Summary, error) {
	path := s.path(id)
	info, err := os.Stat(path)
	if err != nil {
		return Summary{}, err
	}
	if cached, ok := summaryCache.Load(path); ok && cached.(cachedSummary).mod.Equal(info.ModTime()) {
		return cached.(cachedSummary).summary, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Summary{}, err
	}
	var summary Summary
	if err = json.Unmarshal(data, &summary); err == nil {
		summaryCache.Store(path, cachedSummary{mod: info.ModTime(), summary: summary})
	}
	return summary, err
}

// summaryCache holds summaries already read, by file path.
var summaryCache sync.Map

// cachedSummary is a summary and the modification time it was read at.
type cachedSummary struct {
	mod     time.Time
	summary Summary
}

func (s Store) path(id string) string { return filepath.Join(s.Dir, id+".json") }
