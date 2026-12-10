package settingsview

import (
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/agent"
	"gocode/internal/settings"
	"gocode/internal/tools"
	"gocode/ui/core"
	"gocode/ui/theme"
)

var policies = []option[settings.Policy]{
	{settings.PolicyAsk, "Ask every time"},
	{settings.PolicyAllow, "Allow"},
	{settings.PolicyDeny, "Never allow"},
}

func permissionEntries(s *core.Services) []entry {
	a := &s.Settings.Agent
	entries := []entry{
		{title: "Reading files", description: "Reading, listing and searching files. Project mode can read unprotected files without a separate prompt.",
			keywords: "read permission access", control: choice(s, &a.ReadPolicy, policies)},
		{title: "Changing files", description: "Native file tools only write inside the project. Project mode includes whole-file replacements. Never allow also disables the shell.",
			keywords: "write edit permission access", control: choice(s, &a.WritePolicy, policies)},
		{title: "Running commands", description: "Project mode runs commands without asking only when Linux Bubblewrap can restrict filesystem writes. Host shell commands still need review unless you already approved the exact call.",
			keywords: "bash shell execute permission access", control: choice(s, &a.ExecutePolicy, policies)},
		{title: "Network access", description: "Fetching pages, searching, downloading and inspecting shared browser tabs. Browser actions that can change state still require review.",
			keywords: "web fetch network internet permission", control: choice(s, &a.NetworkPolicy, policies)},
		{title: "Protected paths", description: "One file or folder per line. GoCode blocks native access to protected paths except configured exceptions. An approved host shell is not sandboxed. ~ is your home folder.",
			keywords: "protected blocked forbidden paths folders private system files secrets keys deny", wide: true,
			control: pathListEditor(s, &a.ProtectedPaths, tools.DefaultProtectedPaths())},
		{title: "Allowed paths", description: "One read exception per line. GoCode's own skills and plugins are included by default. These reads follow the Read policy without a separate outside-project review. Native tools cannot write outside the project.",
			keywords: "allowed whitelist exceptions paths folders protected skills plugins references", wide: true,
			control: pathListEditor(s, &a.AllowedPaths, tools.DefaultAllowedPaths())},
		{title: "Tool folders", description: "Compiler, SDK and tool directories the agent can inspect, one per line. Directories on PATH are included. These exceptions do not grant approval to run programs.",
			keywords: "tools toolchain compilers sdk path find installed program files usr local homebrew go node python", wide: true,
			control: pathListEditor(s, &a.ToolPaths, tools.DefaultToolPaths())},
	}
	for _, spec := range append(tools.Default().Specs(nil), agent.TaskSpec()) {
		entries = append(entries, entry{
			title: "Tool: " + spec.Name, description: firstSentence(spec.Description),
			keywords: "tool enable disable " + spec.Name, control: toolSwitch(s, spec.Name),
		})
	}
	return entries
}

// toolSwitch turns one tool on or off for the agent.
func toolSwitch(s *core.Services, name string) giode.Element {
	sw := giode.Input.Switch("")
	sw.SetChecked(!contains(s.Settings.Agent.DisabledTools, name))
	sw.OnChange(func(on bool) {
		disabled := remove(s.Settings.Agent.DisabledTools, name)
		if !on {
			disabled = append(disabled, name)
		}
		s.Settings.Agent.DisabledTools = disabled
		s.SettingsChanged()
	})
	return sw
}

// pathListEditor edits a list of paths, one per line, with a button to go
// back to the defaults.
func pathListEditor(s *core.Services, value *[]string, defaults []string) giode.Element {
	field := giode.Input.Text("e.g. ~/.ssh", giode.Styles{Width: -1, Background: theme.Canvas, BorderColor: theme.Border,
		BorderRadius: 8, Color: theme.Text, FontSize: theme.Sizes.Small}).Lines(4, 18)
	field.SetText(strings.Join(*value, "\n"))
	field.OnChange(func(text string) {
		paths := []string{} // not nil: an emptied list stays empty
		for _, line := range strings.Split(text, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				paths = append(paths, line)
			}
		}
		*value = paths
		s.SettingsChanged()
	})
	reset := giode.Button("Reset to default", giode.Styles{Color: theme.Muted, Background: theme.Hover,
		FontSize: theme.Sizes.Small, BorderRadius: 7, Padding: giode.SymmetricInset(10, 5)}).Variant(giode.VariantGhost)
	reset.OnClick(func() {
		*value = slices.Clone(defaults)
		field.SetText(strings.Join(defaults, "\n"))
		s.SettingsChanged()
	})
	return giode.Stack(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignEnd}, field, reset)
}
