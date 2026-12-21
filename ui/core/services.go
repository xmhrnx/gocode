// Package core holds what every screen shares: the app, the settings, the
// stores, and the Tab contract the workspace manages.
package core

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"gocode/internal/browser"
	"gocode/internal/catalog"
	"gocode/internal/computer"
	"gocode/internal/integrations"
	"gocode/internal/mcp"
	"gocode/internal/plugins"
	"gocode/internal/remote/host"
	"gocode/internal/secrets"
	"gocode/internal/session"
	"gocode/internal/settings"
	"gocode/internal/updates"
)

// Services is shared by every screen. Its fields are read and changed on
// the UI goroutine unless noted.
type Services struct {
	App          *giode.App
	Settings     *settings.Settings
	SettingsPath string
	// Keys, Sessions, Models and HTTP are safe from any goroutine.
	Keys          secrets.Store
	Sessions      session.Store
	Models        *catalog.ModelStore
	HTTP          *http.Client
	Updates       *updates.Manager
	InstallUpdate func()
	// MCP connects to the user's MCP servers; safe from any goroutine.
	MCP *mcp.Manager
	// Computer grants local desktop access to one chat at a time.
	Computer *computer.Controller
	// Browser is the bridge to the browser extension; safe from any
	// goroutine.
	Browser *browser.Bridge
	// ShowBrowser opens a page in the desktop browser panel from any goroutine.
	ShowBrowser func(context.Context, string) error
	// EvaluateBrowser runs an app-owned command on the visible page.
	EvaluateBrowser func(context.Context, string) (string, error)
	// Apps starts the user's other Giode apps for the agent; safe from
	// any goroutine.
	Apps *integrations.Runner
	// Phone serves the GoCode mobile app; safe from any goroutine. Nil
	// in tests.
	Phone *host.Host
	// Plugins runs the services of the user's plugins; safe from any
	// goroutine.
	Plugins *plugins.Manager
	// SkillsDir is where installed skills live, PluginsDir plugins.
	SkillsDir  string
	PluginsDir string
	// TabsPath is where the open tabs are remembered.
	TabsPath string
	Toasts   *toaster.Toaster

	// soundTrouble reports, once, that sounds can't play.
	soundTrouble sync.Once

	saveMu      sync.Mutex
	saveTimer   *time.Timer
	unsaved     []byte // settings waiting for saveTimer, encoded
	listeners   map[int]func()
	nextListen  int
	revision    int
	openFactory OpenFactory
}

// OpenFactory opens new tabs; the workspace provides it.
type OpenFactory interface {
	// OpenChat opens a chat in workDir (empty: the default folder) with
	// prompt in its composer.
	OpenChat(workDir, prompt string)
	OpenSettings(category string)
}

// SetOpenFactory connects the workspace.
func (s *Services) SetOpenFactory(f OpenFactory) { s.openFactory = f }

// Open returns the tab opener.
func (s *Services) Open() OpenFactory { return s.openFactory }

// SettingsRevision changes every time the settings change, for memo deps.
func (s *Services) SettingsRevision() int { return s.revision }

// OnSettingsChanged registers fn to run after every settings change and
// returns a function that unregisters it, for tabs that close.
func (s *Services) OnSettingsChanged(fn func()) (unsubscribe func()) {
	if s.listeners == nil {
		s.listeners = map[int]func(){}
	}
	s.nextListen++
	id := s.nextListen
	s.listeners[id] = fn
	return func() { delete(s.listeners, id) }
}

// SettingsChanged notifies listeners and saves the settings shortly after,
// coalescing bursts of changes (dragging a slider) into one write.
func (s *Services) SettingsChanged() {
	s.revision++
	for _, fn := range s.listeners {
		fn()
	}
	// Encoded now, on the UI goroutine: a copy of the struct would share
	// its slices and maps with the settings the UI keeps changing.
	data, err := settings.Encode(*s.Settings)
	if err != nil {
		s.Error("Couldn't save settings: " + err.Error())
		return
	}
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.unsaved = data
	if s.saveTimer != nil {
		s.saveTimer.Stop()
	}
	s.saveTimer = time.AfterFunc(400*time.Millisecond, s.FlushSettings)
}

// FlushSettings writes settings changed since the last save; the app calls
// it before quitting so the last change isn't lost.
func (s *Services) FlushSettings() {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	if s.saveTimer != nil {
		s.saveTimer.Stop()
	}
	if s.unsaved == nil {
		return
	}
	data := s.unsaved
	s.unsaved = nil
	if err := settings.WriteFileAtomic(s.SettingsPath, data); err != nil {
		s.Error("Couldn't save settings: " + err.Error())
	}
}

// Error shows an error toast; safe from any goroutine.
func (s *Services) Error(message string) {
	s.Toasts.Show(giode.ToastError, message)
}

// Info shows an informational toast; safe from any goroutine.
func (s *Services) Info(message string) {
	s.Toasts.Show(giode.ToastInfo, message)
}

// NotifyPhones tells connected phones that a chat changed.
func (s *Services) NotifyPhones() {
	if s.Phone != nil {
		s.Phone.Changed()
	}
}
