//go:build !linux

package projectexec

import "context"

func auditableProject(context.Context, string) bool { return false }
