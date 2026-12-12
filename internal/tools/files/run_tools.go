package filetools

import (
	"context"
	"encoding/json"

	"gocode/internal/tools"
)

// RunGlob runs the glob tool for another package.
func RunGlob(ctx context.Context, env tools.Env, path, pattern string) tools.Result {
	raw, _ := json.Marshal(globArgs{Path: path, Pattern: pattern})
	return (Glob{}).Run(ctx, env, raw)
}

// RunListDir runs the list_dir tool for another package.
func RunListDir(ctx context.Context, env tools.Env, path string, depth int) tools.Result {
	raw, _ := json.Marshal(listDirArgs{Path: path, Depth: depth})
	return (ListDir{}).Run(ctx, env, raw)
}
