package agenttools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// SessionSearch recalls work from earlier chats. It is the lightweight
// counterpart of Hermes' session search and DeepSeek Harness' session
// query: a model can find a past decision or command without the whole
// transcript being in context.
type SessionSearch struct{}

type sessionSearchArgs struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

const (
	defaultSessionResults = 5
	maxSessionResults     = 20
	maxSessionFileBytes   = 64 << 20
)

// Spec describes session_search to the model.
func (SessionSearch) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "session_search",
		Description: "Search your earlier chats on this computer for a phrase, file, command or decision. " +
			"Returns the matching chat, its date and a short excerpt. Use it to recall what was tried before instead of guessing, or when the user refers to earlier work.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "query": {"type": "string", "description": "Words or a phrase to find in chat titles, messages and tool output."},
    "limit": {"type": "integer", "minimum": 1, "maximum": 20, "description": "Maximum chats to return. Defaults to 5."}
  },
  "required": ["query"],
  "additionalProperties": false
}`),
	}
}

// Access reports that session_search only reads stored chats.
func (SessionSearch) Access() tools.Access { return tools.AccessRead }

// Summary names the query.
func (SessionSearch) Summary(raw json.RawMessage) string {
	var args sessionSearchArgs
	tools.SummaryArgs(raw, &args)
	if args.Query == "" {
		return "Search earlier chats"
	}
	return "Search chats for " + tools.Shorten(args.Query, 60)
}

// Run searches stored session JSON files.
func (SessionSearch) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args sessionSearchArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	query := strings.TrimSpace(args.Query)
	if query == "" {
		return tools.Errorf("query is required")
	}
	if env.SessionsDir == "" {
		return tools.Errorf("chat history isn't available in this run")
	}
	limit := args.Limit
	if limit <= 0 {
		limit = defaultSessionResults
	}
	limit = min(limit, maxSessionResults)
	folded := strings.ToLower(query)
	type hit struct {
		title   string
		id      string
		updated time.Time
		snippet string
	}
	var hits []hit
	entries, err := os.ReadDir(env.SessionsDir)
	if err != nil {
		return tools.Errorf("read chat history: %v", err)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return tools.Errorf("%v", err)
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.Size() > maxSessionFileBytes {
			continue
		}
		data, err := os.ReadFile(filepath.Join(env.SessionsDir, entry.Name()))
		if err != nil {
			continue
		}
		var sess storedSession
		if json.Unmarshal(data, &sess) != nil {
			continue
		}
		snippet := sessionSnippet(&sess, folded)
		if snippet == "" {
			continue
		}
		hits = append(hits, hit{title: sess.Title, id: sess.ID, updated: sess.Updated, snippet: snippet})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].updated.After(hits[j].updated) })
	if len(hits) == 0 {
		return tools.Result{Output: fmt.Sprintf("No earlier chats match %q.", query)}
	}
	var out strings.Builder
	for i, h := range hits {
		if i >= limit {
			break
		}
		title := h.title
		if title == "" {
			title = "Untitled chat"
		}
		fmt.Fprintf(&out, "%s — %s (%s)\n  …%s…\n", title, h.updated.Format("2006-01-02 15:04"), h.id, h.snippet)
	}
	return tools.Result{Output: strings.TrimSuffix(out.String(), "\n")}
}
