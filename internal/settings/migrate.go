package settings

import "slices"

// currentVersion is the settings format written by this build.
const currentVersion = 12

// migrate updates settings written by older builds.
func (s *Settings) migrate() {
	if s.Version < 2 {
		s.migrateLimits()
	}
	if s.Version < 3 && s.Chat.SendKey == "shift+enter" {
		// Shift+Enter as the send key isn't offered any more; Ctrl+Enter
		// keeps the point of it: plain Enter never sends.
		s.Chat.SendKey = SendCtrlEnter
	}
	if s.Terminal != nil {
		// The terminal tab is gone; its shell setting was the agent's too.
		if s.Agent.Shell == "" {
			s.Agent.Shell = s.Terminal.Shell
		}
		s.Terminal = nil
	}
	if s.General.LegacyWorkDir != "" {
		// New chats now get folders of their own; the folder they all
		// used to start in is where those go.
		if s.General.ProjectsDir == "" {
			s.General.ProjectsDir = s.General.LegacyWorkDir
		}
		s.General.LegacyWorkDir = ""
	}
	if s.Version < 6 {
		s.Sounds = Default().Sounds // new: on, for every event
	}
	if s.Version < 7 && s.Appearance.Theme == "midnight" {
		// Midnight was the default; the default now follows the system
		// (Obsidian when dark, Sand when light).
		s.Appearance.Theme = "system"
	}
	if s.Version < 8 {
		s.Browser = Default().Browser // new: on, so the extension just works
	}
	if s.Version < 10 && s.Browser.Port == 47821 {
		// GoDownload listens on 47821 first; the bridge moved out of its way.
		s.Browser.Port = 47831
	}
	if s.Version < 11 {
		s.Phone.ShareChats = true // new: chats are shared by default
	}
	if s.Version < 12 && s.Agent.ProtectedPaths != nil {
		// System folders left the default protected paths: changes outside
		// the project folder are denied anyway, and reading them is fine.
		s.Agent.ProtectedPaths = slices.DeleteFunc(s.Agent.ProtectedPaths, func(path string) bool {
			return slices.Contains(oldSystemPaths, path)
		})
	}
	s.Version = currentVersion
}

// migrateLimits drops the first release's step and reply limits (60 steps,
// 16000 tokens) when they are still the defaults: they stopped long tasks
// for no benefit. Values the user chose are kept. Compaction is new, so
// it starts on.
func (s *Settings) migrateLimits() {
	if s.Agent.MaxSteps == 60 {
		s.Agent.MaxSteps = 0
	}
	if s.Agent.MaxOutputTokens == 16000 {
		s.Agent.MaxOutputTokens = 0
	}
	s.Agent.AutoCompact = true
}

// oldSystemPaths were in the default protected paths until version 12.
var oldSystemPaths = []string{
	`C:\Windows`, `C:\Program Files`, `C:\Program Files (x86)`, `C:\ProgramData`,
	"/System", "/etc", "/private/etc", "/boot", "/sys", "/bin", "/sbin", "/usr/bin", "/usr/sbin",
}
