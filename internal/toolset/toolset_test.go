package toolset

import "testing"

func TestDefaultRegistry(t *testing.T) {
	names := []string{"bash", "download_file", "edit_file", "find_tools", "git_inspect", "glob", "grep", "list_dir", "lsp", "memory", "read_file", "session_search", "todo_write", "web_fetch", "write_file"}
	specs := Default().Specs(nil)
	if len(specs) != len(names) {
		t.Fatalf("got %d tools", len(specs))
	}
	for i, spec := range specs {
		if spec.Name != names[i] {
			t.Errorf("tool %d is %q, want %q", i, spec.Name, names[i])
		}
	}
}
