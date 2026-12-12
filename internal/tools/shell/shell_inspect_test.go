package shelltools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestDiscoveryCommandsRunWithoutALaunchableShell(t *testing.T) {
	project := t.TempDir()
	install := t.TempDir()
	bin := filepath.Join(install, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	goName := "go"
	if runtime.GOOS == "windows" {
		goName = "go.exe"
	}
	goPath := filepath.Join(bin, goName)
	// The fixture is deliberately not a valid executable. Discovery must
	// read its installation metadata, not launch a tool or shell.
	if err := os.WriteFile(goPath, []byte("not executable code"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "VERSION"), []byte("go1.26.11\ntime 2026-12-10\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	env := tools.Env{WorkDir: project, Shell: filepath.Join(project, "no-shell-present")}
	for command, want := range map[string]string{
		"command -v go || which go": goPath,
		"Get-Command go -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source": goPath,
		"where.exe go 2>NUL && go version":                                      "go version go1.26.11",
		"which go; go env GOVERSION":                                            "go1.26.11",
		"go env -json GOROOT GOVERSION":                                         `"GOVERSION": "go1.26.11"`,
		`ls -la "` + bin + `"`:                                                  goName,
		`find "` + install + `" -name "` + goName + `"`:                         goName,
		`Get-ChildItem -Path "` + install + `" -Filter ` + goName + ` -Recurse`: goName,
		"something-unique-12345 --version || echo not installed":                "not installed",
	} {
		result := runTool(t, Bash{}, env, bashArgs{Command: command})
		if result.IsError || !strings.Contains(result.Output, want) {
			t.Errorf("%q: %+v, want %q", command, result, want)
		}
	}
	res := (tools.FindTools{}).Run(t.Context(), env, []byte(`{"names":["go","something-unique-12345"]}`))
	if res.IsError || !strings.Contains(res.Output, goPath) || !strings.Contains(res.Output, "go1.26.11") || !strings.Contains(res.Output, "not found") {
		t.Fatalf("tool discovery: %+v", res)
	}
	if got := runTool(t, Bash{}, env, bashArgs{Command: "ls", WorkDir: bin}); got.IsError || !strings.Contains(got.Output, goName) {
		t.Fatalf("inspect from an outside directory: %+v", got)
	}
}

func TestDiscoveryNeverClassifiesWritesOrShellExpansionAsReads(t *testing.T) {
	for _, command := range []string{
		"command -v go && go test ./...", "which go; rm -rf .", "where.exe go > output.txt",
		`which $(touch marker)`, `ls "$HOME"`, "echo %SECRET%", "Get-Command go | Invoke-Expression",
		"go env -w GOPATH=/somewhere", "go env -u GOPATH", "go version > version.txt", "node --version && arbitrary",
		"find . -name go -delete", "Get-ChildItem . -Filter go -Recurse | Remove-Item",
	} {
		args, _ := json.Marshal(bashArgs{Command: command})
		if got := BashInspection(Bash{}, args); got.Access() == tools.AccessRead {
			t.Fatalf("%q was treated as a native inspection", command)
		}
	}
}
