package shelltools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gocode/internal/tools"
)

func TestWritePathsOnlyReportsWrites(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cases use Unix paths")
	}
	env := tools.Env{WorkDir: "/work/project"}
	call := func(command string) []string {
		args, _ := json.Marshal(map[string]string{"command": command})
		return (Bash{}).WritePaths(env, args)
	}
	tests := []struct {
		command string
		want    []string
	}{
		{"ls /usr/local/go/bin 2>/dev/null; echo $PATH", nil},
		{"find /Users/me/go/pkg/mod -maxdepth 2 -name 'x' 2>/dev/null; echo done", nil},
		{"grep -rn install /usr/local/go/src", nil},
		{"export PATH=/usr/local/go/bin:$PATH && go test ./...", nil},
		{"cat ../notes.txt", nil},
		{"cp /outside/a.txt ./b.txt", []string{"/work/project/b.txt"}},
		{"cp -r /outside/src ./src", []string{"/work/project/src"}},
		{"mv ./a /tmp/b", []string{"/tmp/b"}},
		{"rm -rf /tmp/x", []string{"/tmp/x"}},
		{"mkdir -p a/b", []string{"/work/project/a/b"}},
		{"touch a.txt", []string{"/work/project/a.txt"}},
		{"chmod 644 a.txt", []string{"/work/project/a.txt"}},
		{"echo x > /tmp/out.log", []string{"/tmp/out.log"}},
		{"go build -o ./bin/app ./...", []string{"/work/project/bin/app"}},
		{"curl -o /tmp/page.html https://example.com", []string{"/tmp/page.html"}},
		{"sed -i '' s/a/b/ a.txt", []string{"/work/project/a.txt"}},
		{"sed -n '1,20p' a.txt", nil},
		{"tee /tmp/a.log", []string{"/tmp/a.log"}},
	}
	for _, tt := range tests {
		got := call(tt.command)
		if len(got) != len(tt.want) {
			t.Errorf("%q: got %v, want %v", tt.command, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("%q: got %v, want %v", tt.command, got, tt.want)
				break
			}
		}
	}
}

func TestModifiesNullRedirectWithSemicolon(t *testing.T) {
	for _, command := range []string{
		"ls /usr/local/go/bin 2>/dev/null; echo done",
		"find /Users/me/go/pkg/mod -name x 2>/dev/null; ls",
		"cat x 2>/dev/null; grep -i sdk y",
	} {
		if Modifies(command) {
			t.Errorf("Modifies(%q) = true, want false", command)
		}
	}
}

func TestReadOnlyCommandRejectsWritingGit(t *testing.T) {
	for _, command := range []string{"git branch -d old", "git remote add origin x", "git config user.name x"} {
		if ReadOnlyCommand(command) {
			t.Errorf("%q was treated as a read", command)
		}
	}
	for _, command := range []string{"git status", "git diff", "git log -3", "git ls-files"} {
		if !ReadOnlyCommand(command) {
			t.Errorf("%q was not treated as a read", command)
		}
	}
	for _, command := range []string{"go env -w GOPATH=/tmp", "go env -u GOPATH"} {
		if ReadOnlyCommand(command) {
			t.Errorf("%q was treated as a read", command)
		}
	}
	if !ReadOnlyCommand("go env GOPATH") {
		t.Error("go env GOPATH was not treated as a read")
	}
}

func TestReadOnlyCommandRejectsFindExec(t *testing.T) {
	if ReadOnlyCommand("find . -name x -exec rm {} \\;") {
		t.Error("find -exec was treated as a read")
	}
	if !ReadOnlyCommand("find . -name '*.go'") {
		t.Error("plain find was not treated as a read")
	}
}

func TestShellSegmentsRespectQuotes(t *testing.T) {
	got := shellSegments(`echo "a;b" && rm -rf x | tee y`)
	want := []string{`echo "a;b"`, "rm -rf x", "tee y"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("segment %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWritePathsResolveTilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	args, _ := json.Marshal(map[string]string{"command": "echo x > ~/out.log"})
	got := (Bash{}).WritePaths(tools.Env{WorkDir: t.TempDir()}, args)
	want := filepath.Join(home, "out.log")
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %v, want [%s]", got, want)
	}
}
