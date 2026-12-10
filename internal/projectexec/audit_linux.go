//go:build linux

package projectexec

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var mountEscapes = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

func auditableProject(ctx context.Context, root string) bool {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	defer f.Close()
	mounts := bufio.NewScanner(f)
	for mounts.Scan() {
		fields := strings.Fields(mounts.Text())
		if len(fields) < 5 {
			return false
		}
		mount := mountEscapes.Replace(fields[4])
		if mount != root && inside(mount, root) {
			return false
		}
	}
	if mounts.Err() != nil {
		return false
	}
	const maxAudited = 150_000
	var seen int
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path == filepath.Join(root, ".git") && d.IsDir() {
			return fs.SkipDir // mounted read-only
		}
		seen++
		if seen > maxAudited {
			return errors.New("project audit exceeded its file limit")
		}
		if d.Type()&(fs.ModeSocket|fs.ModeDevice|fs.ModeNamedPipe) != 0 {
			return errors.New("project contains a host socket, device or pipe")
		}
		if d.Type().IsRegular() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			stat, ok := info.Sys().(*syscall.Stat_t)
			if !ok || stat.Nlink != 1 {
				return errors.New("project contains a hard-linked file")
			}
		}
		return nil
	})
	return err == nil
}
