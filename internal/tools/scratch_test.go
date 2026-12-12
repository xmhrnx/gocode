package tools

import (
	"testing"
)

func TestScratchPath(t *testing.T) {
	env := Env{WorkDir: "/work/project"}
	if !ScratchPath(env, "/tmp/build.log") {
		t.Error("/tmp is scratch")
	}
	if ScratchPath(env, "/work/project/main.go") {
		t.Error("project file is not scratch")
	}
	if ScratchPath(env, "/Users/me/.ssh/key") {
		t.Error("home file is not scratch")
	}
}
