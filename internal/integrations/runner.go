package integrations

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"gocode/internal/settings"
)

// startWait bounds how long an app may take to start serving MCP.
const startWait = 20 * time.Second

// Runner starts apps with MCP on and keeps track of the ones running. It
// is safe for concurrent use.
type Runner struct {
	mu      sync.Mutex
	running map[string]*running
	// starting holds the apps being opened, closed once each is up or
	// failed, so a second Start waits instead of opening another copy.
	starting map[string]chan struct{}
	onChange func()
}

// running is an app GoCode started, serving MCP on port.
type running struct {
	app  App
	port int
	cmd  *exec.Cmd
}

// NewRunner returns a runner with nothing running.
func NewRunner() *Runner {
	return &Runner{running: map[string]*running{}, starting: map[string]chan struct{}{}}
}

// OnChange sets fn to run, on any goroutine, when an app starts or stops.
func (r *Runner) OnChange(fn func()) {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

// ErrAlreadyOpen is returned for an app that was already open without
// MCP: a second start only brings the open window forward.
var ErrAlreadyOpen = errors.New("is already open, without access for the agent: close it, and GoCode will open it with access")

// Start opens app with MCP on, unless GoCode already did and it still
// runs. It returns once the app serves MCP.
func (r *Runner) Start(ctx context.Context, app App) error {
	for {
		r.mu.Lock()
		if _, ok := r.running[app.ID]; ok {
			r.mu.Unlock()
			return nil
		}
		wait, busy := r.starting[app.ID]
		if !busy {
			done := make(chan struct{})
			r.starting[app.ID] = done
			r.mu.Unlock()
			defer func() {
				r.mu.Lock()
				delete(r.starting, app.ID)
				r.mu.Unlock()
				close(done)
			}()
			break
		}
		r.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	path := Find(app)
	if path == "" {
		return fmt.Errorf("%s isn't installed", app.Name)
	}
	port, err := freePort()
	if err != nil {
		return err
	}
	cmd := exec.Command(path)
	cmd.Env = append(os.Environ(), "GIODE_MCP=1", "GIODE_MCP_ADDR=127.0.0.1:"+strconv.Itoa(port))
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("couldn't open %s: %w", app.Name, err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	if err := waitForPort(ctx, port, exited); err != nil {
		_ = cmd.Process.Kill()
		if errors.Is(err, errExited) {
			return fmt.Errorf("%s %w", app.Name, ErrAlreadyOpen)
		}
		return fmt.Errorf("%s didn't start: %w", app.Name, err)
	}
	r.mu.Lock()
	r.running[app.ID] = &running{app: app, port: port, cmd: cmd}
	r.mu.Unlock()
	r.changed()
	go func() {
		<-exited
		r.mu.Lock()
		delete(r.running, app.ID)
		r.mu.Unlock()
		r.changed()
	}()
	return nil
}

// Running reports whether GoCode started app and it still runs.
func (r *Runner) Running(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.running[id]
	return ok
}

// Servers are the MCP servers of the apps running, to add to the user's.
func (r *Runner) Servers() []settings.MCPServer {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []settings.MCPServer
	for _, app := range Catalog { // in catalog order, for a stable list
		if run, ok := r.running[app.ID]; ok {
			out = append(out, settings.MCPServer{Name: app.ID, Transport: "http", Enabled: true,
				URL: fmt.Sprintf("http://127.0.0.1:%d/mcp", run.port)})
		}
	}
	return out
}

func (r *Runner) changed() {
	r.mu.Lock()
	fn := r.onChange
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

var errExited = errors.New("it closed right away")

// waitForPort waits until something listens on port, the process exits,
// or the wait runs out.
func waitForPort(ctx context.Context, port int, exited <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, startWait)
	defer cancel()
	addr := "127.0.0.1:" + strconv.Itoa(port)
	for {
		if conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
			conn.Close()
			return nil
		}
		select {
		case <-exited:
			return errExited
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// freePort returns a local TCP port nothing listens on.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
