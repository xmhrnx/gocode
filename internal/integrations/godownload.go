package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"gocode/internal/tools"
)

// GoDownload hands downloads to GoDownload when it's installed, allowed
// and offers the tools in docs/godownload-mcp.md; otherwise it declines,
// and the download tool downloads itself.
type GoDownload struct {
	Runner *Runner
	// Allowed reports whether the user lets GoCode use it.
	Allowed func() bool
	// Tools returns the connected MCP servers' tools.
	Tools func() []tools.Tool
}

// The tools GoDownload serves for other apps (docs/godownload-mcp.md).
const (
	addDownloadTool = "mcp__godownload__add_download"
	getDownloadTool = "mcp__godownload__get_download"
	// pollEvery is how often a download's progress is asked for.
	pollEvery = 500 * time.Millisecond
)

// downloadStatus is what get_download returns.
type downloadStatus struct {
	Status     string `json:"status"` // queued, downloading, paused, completed, failed
	BytesDone  int64  `json:"bytes_done"`
	BytesTotal int64  `json:"bytes_total"`
	Path       string `json:"path"`
	Error      string `json:"error"`
}

// Name names the manager.
func (g GoDownload) Name() string { return "GoDownload" }

// Download hands url to GoDownload and follows it until it's done.
func (g GoDownload) Download(ctx context.Context, url, path string, report func(done, total int64)) (bool, error) {
	app, _ := Lookup("godownload")
	if g.Allowed != nil && !g.Allowed() || Find(app) == "" {
		return false, nil
	}
	if err := g.Runner.Start(ctx, app); err != nil {
		return false, nil // open without access, or failing: download here instead
	}
	add, get := g.waitFor(ctx, addDownloadTool), g.waitFor(ctx, getDownloadTool)
	if add == nil || get == nil {
		return false, nil // a GoDownload without these tools yet
	}
	var added struct {
		ID string `json:"id"`
	}
	if err := call(ctx, add, map[string]any{"url": url, "folder": filepath.Dir(path), "file_name": filepath.Base(path)}, &added); err != nil || added.ID == "" {
		return false, nil
	}
	for {
		var st downloadStatus
		if err := call(ctx, get, map[string]any{"id": added.ID}, &st); err != nil {
			return true, err
		}
		report(st.BytesDone, st.BytesTotal)
		switch st.Status {
		case "completed":
			if st.Path != "" && filepath.Clean(st.Path) != filepath.Clean(path) {
				return true, fmt.Errorf("GoDownload saved it to %s instead", st.Path)
			}
			return true, nil
		case "failed":
			return true, errors.New(st.Error)
		}
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case <-time.After(pollEvery):
		}
	}
}

// waitFor returns the named tool once GoDownload's server has connected,
// or nil when it doesn't offer it.
func (g GoDownload) waitFor(ctx context.Context, name string) tools.Tool {
	deadline := time.Now().Add(toolsWait)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		some := false
		for _, t := range g.Tools() {
			if t.Spec().Name == name {
				return t
			}
			if strings.HasPrefix(t.Spec().Name, "mcp__godownload__") {
				some = true
			}
		}
		if some {
			return nil // connected, but without this tool
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

// call runs an MCP tool with args and decodes its JSON result into out.
func call(ctx context.Context, tool tools.Tool, args any, out any) error {
	raw, _ := json.Marshal(args)
	result := tool.Run(ctx, tools.Env{}, raw)
	if result.IsError {
		return errors.New(result.Output)
	}
	return json.Unmarshal([]byte(result.Output), out)
}
