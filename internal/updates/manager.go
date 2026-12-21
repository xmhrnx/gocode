package updates

import (
	"context"
	"net/http"
	"runtime"
	"time"
)

// Manager's state belongs to the UI thread. Network and file IO run in
// workers, which post their results back to the UI.
type Manager struct {
	ctx                context.Context
	client             *http.Client
	post               func(func())
	dir, kind, current string
	automatic          bool
	cancelCheck        context.CancelFunc
	ready              installer
	Status             string
	Version            string
	Busy               bool
}

func New(ctx context.Context, client *http.Client, dir string, post func(func())) *Manager {
	return newManager(ctx, client, dir, post, releaseTag, packageType())
}

func newManager(ctx context.Context, client *http.Client, dir string, post func(func()), current, kind string) *Manager {
	if _, ok := version(current); !ok || kind == "" {
		return nil
	}
	m := &Manager{ctx: ctx, client: client, dir: dir, kind: kind, post: post, current: current}
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				post(func() {
					if m.automatic {
						m.Check()
					}
				})
			}
		}
	}()
	return m
}

func (m *Manager) SetAutomatic(on bool) {
	if m.automatic == on {
		return
	}
	m.automatic = on
	if on {
		m.Check()
	} else if m.cancelCheck != nil {
		m.cancelCheck()
	}
}

func (m *Manager) Check() {
	if m.Busy || m.ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelCheck = cancel
	m.Busy, m.Status = true, "Checking for updates…"
	go func() {
		checkCtx, stop := context.WithTimeout(ctx, 15*time.Second)
		r, err := fetchRelease(checkCtx, m.client)
		stop()
		var a *asset
		if err == nil {
			a, err = r.selectAsset(m.current, m.kind, runtime.GOARCH)
		}
		var file installer
		if err == nil && a != nil {
			m.post(func() {
				m.Status = "Downloading GoCode " + r.Tag + "…"
			})
			downloadCtx, stop := context.WithTimeout(ctx, 15*time.Minute)
			file, err = a.download(downloadCtx, m.client, m.dir)
			stop()
		}
		m.post(func() {
			defer cancel()
			m.cancelCheck, m.Busy = nil, false
			switch {
			case ctx.Err() != nil:
				m.Status = ""
				if m.automatic {
					m.Check() // Re-enabled while cancellation was in flight.
				}
			case err == errNotPublished:
				m.ready, m.Version = installer{}, ""
				m.Status = "The installer isn't available yet. Check again later."
			case err != nil:
				m.Status = "Update check failed. Try again later."
				if a != nil {
					m.ready, m.Version = installer{}, ""
					m.Status = "Couldn’t download or verify the update."
				}
			case a == nil:
				m.ready, m.Version, m.Status = installer{}, "", "GoCode is up to date."
			default:
				m.ready, m.Version, m.Status = file, r.Tag, ""
			}
		})
	}()
}

// Prepare verifies the cached installer again just before handing it to
// the operating system. The caller decides when the app can close.
func (m *Manager) Prepare(launch func(string)) {
	if m.Busy || m.Version == "" || m.ctx.Err() != nil {
		return
	}
	m.Busy, m.Status = true, "Verifying update…"
	file := m.ready
	go func() {
		err := file.verifyFile()
		m.post(func() {
			m.Busy, m.Status = false, ""
			if err != nil {
				m.ready, m.Version = installer{}, ""
				m.Status = "Installer changed. Check again to download a fresh copy."
				return
			}
			if m.ctx.Err() == nil {
				launch(file.path)
			}
		})
	}()
}
