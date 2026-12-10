package tools

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gocode/internal/llm"
	"gocode/internal/proc"
)

// GitInspect exposes common repository observations without arbitrary shell
// arguments, hooks, external diff tools, pagination, or optional index writes.
type GitInspect struct{}

type gitInspectArgs struct {
	Action string `json:"action"`
}

func (GitInspect) Access() Access { return AccessRead }

func (GitInspect) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name:        "git_inspect",
		Description: "Inspect Git in the project without changing files or using a shell. Actions: status (branch and paths), diff (unstaged patch), staged_diff (staged patch), log (latest 10 commits).",
		Parameters: json.RawMessage(`{
  "type":"object",
  "properties":{"action":{"type":"string","enum":["status","diff","staged_diff","log"]}},
  "required":["action"],
  "additionalProperties":false
}`),
	}
}

func (GitInspect) Summary(raw json.RawMessage) string {
	var args gitInspectArgs
	summaryArgs(raw, &args)
	return "Inspect Git: " + shorten(args.Action, 40)
}

func (GitInspect) Run(ctx context.Context, env Env, raw json.RawMessage) Result {
	var args gitInspectArgs
	if err := decodeArgs(raw, &args); err != nil {
		return Errorf("%v", err)
	}
	if env.WorkDir == "" {
		return Errorf("open a project folder before inspecting Git")
	}
	var action []string
	switch args.Action {
	case "status":
		action = []string{"status", "--short", "--branch", "--ignore-submodules=dirty"}
	case "diff", "staged_diff":
		action = []string{"diff", "--no-ext-diff", "--no-textconv", "--ignore-submodules=dirty"}
		if args.Action == "staged_diff" {
			action = append(action, "--cached")
		}
	case "log":
		action = []string{"log", "-10", "--oneline", "--no-decorate", "--no-show-signature"}
	default:
		return Errorf("unknown Git action %q; use status, diff, staged_diff, or log", args.Action)
	}
	repo, err := filepath.EvalSymlinks(env.WorkDir)
	if err != nil {
		return Errorf("open Git project: %v", err)
	}
	runCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var environment []string
	// Do not inherit settings that redirect Git to another repository or
	// inject command configuration. Include the project directory itself.
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			environment = append(environment, item)
		}
	}
	environment = append(environment, "GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CEILING_DIRECTORIES="+filepath.Dir(repo))
	newCommand := func(args ...string) *exec.Cmd {
		gitArgs := append([]string{"--no-pager", "-c", "core.fsmonitor=false", "-c", "color.ui=false"}, args...)
		cmd := exec.CommandContext(runCtx, "git", gitArgs...)
		cmd.Dir, cmd.Env, cmd.WaitDelay = repo, environment, commandWaitDelay
		proc.StartGroup(cmd)
		cmd.Cancel = func() error { return proc.KillGroup(cmd) }
		return cmd
	}
	if args.Action == "status" || args.Action == "diff" {
		// Git can execute clean/process filters while reading worktree paths,
		// even with external diff and text conversion disabled. Do not run
		// them as part of unattended inspection.
		check := newCommand("config", "--includes", "--get-regexp", `^filter\..+\.(clean|process)$`)
		if err := check.Run(); err == nil {
			return Errorf("this repository configures Git filters that may run external code; use staged_diff or log, or a reviewed shell command")
		} else if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 1 {
			return Errorf("could not check repository settings before inspecting the worktree: %v", err)
		}
	}
	cmd := newCommand(action...)
	output := newHeadTailBuffer(outputLimit(env))
	cmd.Stdout, cmd.Stderr = output, output
	err = cmd.Run()
	return commandResult(runCtx, ctx, output.String(), err, 15*time.Second)
}
