package settings

// currentVersion is the settings format written by this build.
const currentVersion = 11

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
	if s.Version < 9 && s.Appearance.TitleBarStyle == "windows" {
		// "windows" was the default everywhere, Macs included; the default
		// now follows the system.
		s.Appearance.TitleBarStyle = TitleBarSystem
	}
	if s.Version < 10 && s.Browser.Port == 47821 {
		// GoDownload listens on 47821 first; the bridge moved out of its way.
		s.Browser.Port = 47831
	}
	if s.Version < 11 {
		s.Phone.ShareChats = true // new: chats are shared by default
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
