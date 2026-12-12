package agenttools

import (
	"context"
	"os/exec"

	"gocode/internal/tools"
)

func findGopls(env tools.Env) (string, bool) {
	if path, err := exec.LookPath("gopls"); err == nil {
		return path, true
	}
	return tools.FindCLI(env, "gopls")
}

func errorsIsDeadline(ctx context.Context) bool {
	return ctx.Err() == context.DeadlineExceeded
}
