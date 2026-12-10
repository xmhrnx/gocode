// Package projectexec provides a filesystem write boundary for project shell
// commands. There is no unrestricted fallback after selecting a sandbox.
package projectexec

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Sandbox holds private scratch shared by the commands of one agent run.
type Sandbox struct {
	backend, root, scratch string
	protected              []string
	rootInfo               os.FileInfo
}

// Prepare tries a system-installed Bubblewrap with the real project mount
// layout. Presence in PATH alone doesn't mean the kernel allows it to run.
// It returns nil on unsupported systems, where host shell calls need review.
func Prepare(ctx context.Context, project string, protected []string) *Sandbox {
	if runtime.GOOS != "linux" || !filepath.IsAbs(project) {
		return nil
	}
	var binary string
	for _, path := range []string{"/usr/bin/bwrap", "/bin/bwrap"} {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			binary = path
			break
		}
	}
	if binary == "" {
		return nil
	}
	root, err := filepath.EvalSymlinks(project)
	if err != nil || root == "/" || root == "/tmp" || root == "/var/tmp" || inside(root, "/dev") || inside(root, "/proc") || inside(root, "/run/user") {
		return nil
	}
	rootInfo, err := os.Stat(root)
	if err != nil || !rootInfo.IsDir() {
		return nil
	}
	scratch, err := os.MkdirTemp("", "gocode-project-shell-")
	if err != nil {
		return nil
	}
	s := &Sandbox{backend: binary, root: root, scratch: scratch, protected: slices.Clone(protected), rootInfo: rootInfo}
	probe, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd, err := s.Command(probe, root, "/bin/true", nil, false)
	if err != nil || cmd.Run() != nil {
		s.Close()
		return nil
	}
	// A writable mount can otherwise modify another name for an inode
	// (hard links) or a nested mount that points outside the checkout.
	if !auditableProject(ctx, root) {
		s.Close()
		return nil
	}
	return s
}

func (s *Sandbox) Close() { _ = os.RemoveAll(s.scratch) }

// Command prepares one restricted shell launch. Paths are revalidated on
// each call so a moved project or changed workdir cannot widen the mount.
func (s *Sandbox) Command(ctx context.Context, dir, program string, args []string, offline bool) (*exec.Cmd, error) {
	root, err := filepath.EvalSymlinks(s.root)
	if err != nil || root != s.root {
		return nil, errors.New("sandbox project directory moved; start a new run")
	}
	info, err := os.Stat(root)
	if err != nil || s.rootInfo == nil || !os.SameFile(s.rootInfo, info) {
		return nil, errors.New("sandbox project directory changed; start a new run")
	}
	work, err := filepath.EvalSymlinks(dir)
	if err != nil || !inside(work, s.root) {
		return nil, errors.New("sandbox workdir must resolve inside its project")
	}
	program, err = exec.LookPath(program)
	if err != nil {
		return nil, err
	}
	mounts, err := s.mounts(work)
	if err != nil {
		return nil, err
	}
	if offline {
		mounts = append(mounts, "--unshare-net")
	}
	argv := append(mounts, "--", program)
	cmd := exec.CommandContext(ctx, s.backend, append(argv, args...)...)
	cmd.Dir = s.root
	cmd.Env = commandEnv()
	return cmd, nil
}

func (s *Sandbox) mounts(work string) ([]string, error) {
	args := []string{"--unshare-user", "--disable-userns", "--unshare-pid", "--unshare-ipc", "--unshare-uts",
		"--cap-drop", "ALL", "--new-session", "--die-with-parent", "--ro-bind", "/", "/",
		"--dev", "/dev", "--proc", "/proc", "--bind", s.scratch, "/tmp", "--tmpfs", "/var/tmp"}
	if info, err := os.Stat("/run/user"); err == nil && info.IsDir() {
		args = append(args, "--tmpfs", "/run/user")
	}
	args = append(args, "--bind", s.root, s.root)
	metadata := filepath.Join(s.root, ".git")
	if info, err := os.Lstat(metadata); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("cannot mount symbolic Git metadata read-only")
		}
		args = append(args, "--ro-bind", metadata, metadata)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	// Hide named protected data and common host control sockets, not just
	// the paths the command visibly mentions. Ignore missing paths.
	protected := append(slices.Clone(s.protected), "/run/docker.sock", "/run/podman/podman.sock", "/run/dbus/system_bus_socket")
	var hidden []string
	for _, path := range protected {
		real, err := filepath.EvalSymlinks(path)
		if err != nil || inside(real, "/proc") || inside(real, "/dev") {
			continue
		}
		if inside(s.root, real) {
			return nil, errors.New("sandbox project overlaps a protected directory")
		}
		hidden = append(hidden, real)
	}
	slices.SortFunc(hidden, func(a, b string) int { return len(a) - len(b) })
	var masked []string
	for _, path := range hidden {
		if slices.ContainsFunc(masked, func(parent string) bool { return inside(path, parent) }) {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			args = append(args, "--tmpfs", path, "--remount-ro", path)
		} else {
			args = append(args, "--ro-bind", "/dev/null", path)
		}
		masked = append(masked, path)
	}
	return append(args, "--chdir", work), nil
}

func inside(path, parent string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && filepath.IsLocal(rel)
}

// Keep tools and locale, not unrelated credentials, preload hooks or agents.
// Tool caches are shared for the current run, then discarded.
func commandEnv() []string {
	var env []string
	for _, name := range []string{"PATH", "HOME", "USER", "LANG", "LC_ALL", "TERM", "TZ", "SSL_CERT_FILE", "SSL_CERT_DIR"} {
		if value, ok := os.LookupEnv(name); ok && !strings.ContainsRune(value, 0) {
			env = append(env, name+"="+value)
		}
	}
	return append(env, "TMPDIR=/tmp", "XDG_CACHE_HOME=/tmp/cache", "GOCACHE=/tmp/cache/go-build",
		"GOMODCACHE=/tmp/cache/go-mod", "npm_config_cache=/tmp/cache/npm", "PYTHONPYCACHEPREFIX=/tmp/cache/pyc")
}
