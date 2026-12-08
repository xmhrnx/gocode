package plugins

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"gocode/internal/proc"
	"gocode/internal/settings"
)

// startTimeout bounds how long a service may take to answer.
const startTimeout = 30 * time.Second

// Manager starts the services of enabled plugins and stops the ones it
// started when GoCode quits. It is safe for concurrent use.
type Manager struct {
	http    *http.Client
	mu      sync.Mutex
	started map[string]*service
	closed  bool // after Close nothing more is started
}

// service is a program the manager started.
type service struct {
	cmd    *exec.Cmd
	output *tail
	done   chan struct{} // closed when it exits
	err    error         // how it exited, set before done is closed
}

func (s *service) running() bool {
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

// NewManager returns a manager checking health with client.
func NewManager(client *http.Client) *Manager {
	if client == nil {
		client = &http.Client{}
	}
	return &Manager{http: &http.Client{Timeout: 3 * time.Second, Transport: client.Transport}, started: map[string]*service{}}
}

// Active returns the plugins that are on and set up.
func Active(all []settings.Plugin) []settings.Plugin {
	var out []settings.Plugin
	for _, p := range all {
		if p.Enabled && p.Ready {
			out = append(out, p)
		}
	}
	return out
}

// Ensure makes sure every active plugin's service is serving, starting
// the ones that aren't. It blocks, so call it off the UI goroutine.
func (m *Manager) Ensure(ctx context.Context, active []settings.Plugin) error {
	for _, p := range active {
		if p.Manifest.Service == nil {
			continue
		}
		if err := m.ensure(ctx, p); err != nil {
			return fmt.Errorf("plugin %s: %w", p.Manifest.Name, err)
		}
	}
	return nil
}

func (m *Manager) ensure(ctx context.Context, p settings.Plugin) error {
	spec := p.Manifest.Service
	health := Expand(spec.Health, p.Dir)
	if m.healthy(ctx, health) {
		return nil
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return errors.New("GoCode is closing")
	}
	svc := m.started[p.Manifest.Name]
	if svc == nil || !svc.running() {
		cmd, err := commandFor(context.Background(), expandAll(spec.Command, p.Dir), p.Dir)
		if err != nil {
			m.mu.Unlock()
			return err
		}
		proc.StartGroup(cmd)
		svc = &service{cmd: cmd, output: &tail{}, done: make(chan struct{})}
		cmd.Stdout, cmd.Stderr = svc.output, svc.output
		if err := cmd.Start(); err != nil {
			m.mu.Unlock()
			return fmt.Errorf("start %s: %w", strings.Join(spec.Command, " "), err)
		}
		m.started[p.Manifest.Name] = svc
		go func() { svc.err = cmd.Wait(); close(svc.done) }()
	}
	m.mu.Unlock()
	exited := svc.done
	deadline := time.Now().Add(startTimeout)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-exited:
			// A failure won't be serving; a clean exit may have left a
			// daemon behind that will, so keep checking for that one.
			if svc.err != nil && !m.healthy(ctx, health) {
				return fmt.Errorf("%s stopped (%w): %s", spec.Command[0], svc.err, lastLines(svc.output.String(), 6))
			}
			exited = nil
		case <-time.After(300 * time.Millisecond):
		}
		if m.healthy(ctx, health) {
			return nil
		}
	}
	if out := svc.output.String(); out != "" {
		return fmt.Errorf("%s didn't answer at %s within %s: %s", spec.Command[0], health, startTimeout, lastLines(out, 6))
	}
	return fmt.Errorf("%s didn't answer at %s within %s", spec.Command[0], health, startTimeout)
}

func (m *Manager) healthy(ctx context.Context, url string) bool {
	if url == "" {
		return true
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := m.http.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// Close stops the services this manager started.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	for name, svc := range m.started {
		if svc.running() {
			_ = proc.KillGroup(svc.cmd)
		}
		delete(m.started, name)
	}
}

// tail keeps the last bytes a service wrote, to explain a failed start.
type tail struct {
	mu   sync.Mutex
	data []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = append(t.data, p...)
	if len(t.data) > 2000 {
		t.data = t.data[len(t.data)-2000:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.data))
}
