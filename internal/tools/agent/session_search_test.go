package agenttools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func writeSessionFixture(t *testing.T, dir, id, title, text string) {
	t.Helper()
	data := `{"id":"` + id + `","title":"` + title + `","updated":"2026-12-10T12:00:00Z","messages":[{"role":"user","parts":[{"kind":"text","text":"` + text + `"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, id+".json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSessionSearchFindsEarlierWork(t *testing.T) {
	dir := t.TempDir()
	writeSessionFixture(t, dir, "one", "Database work", "we fixed the database migration lock")
	writeSessionFixture(t, dir, "two", "UI work", "the button spacing was wrong")
	env := tools.Env{SessionsDir: dir}
	result := runTool(t, SessionSearch{}, env, sessionSearchArgs{Query: "database migration"})
	if result.IsError || !strings.Contains(result.Output, "Database work") || !strings.Contains(result.Output, "one") {
		t.Fatalf("search: %+v", result)
	}
	if strings.Contains(result.Output, "UI work") {
		t.Fatalf("unrelated session: %s", result.Output)
	}
	none := runTool(t, SessionSearch{}, env, sessionSearchArgs{Query: "nothing matches this"})
	if none.IsError || !strings.Contains(none.Output, "No earlier chats") {
		t.Fatalf("no match: %+v", none)
	}
}

func TestSessionSearchRequiresQuery(t *testing.T) {
	result := runTool(t, SessionSearch{}, tools.Env{SessionsDir: t.TempDir()}, sessionSearchArgs{})
	if !result.IsError || !strings.Contains(result.Output, "query is required") {
		t.Fatalf("empty query: %+v", result)
	}
}
