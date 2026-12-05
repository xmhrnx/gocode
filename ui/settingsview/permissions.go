package settingsview

import (
	"slices"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode"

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
		{title: "Reading files", description: "Reading, listing and searching files in the project.",
			keywords: "read permission access", control: choice(s, &a.ReadPolicy, policies)},
		{title: "Changing files", description: "Creating and editing files. You see a diff before approving.",
			keywords: "write edit permission access", control: choice(s, &a.WritePolicy, policies)},
		{title: "Running commands", description: "Running shell commands, tests and builds.",
			keywords: "bash shell execute permission access", control: choice(s, &a.ExecutePolicy, policies)},
		{title: "Fetching web pages", description: "Downloading pages and documentation from the internet.",
			keywords: "web fetch network internet permission", control: choice(s, &a.NetworkPolicy, policies)},
		{title: "Access outside the project folder", description: "How long \"Full access, outside the project too\" lasts before falling back to the project folder only.",
			keywords: "full access outside project folder timer time limit unrestricted",
			control:  intChoice(s, &a.OutsideAccessMinutes, outsideAccessMinutes, outsideAccessLabel)},
		{title: "Protected paths", description: "Folders and files the agent may never touch, in any mode, one per line. ~ is your home folder.",
			keywords: "protected blocked forbidden paths folders private system files secrets keys deny", wide: true,
			control: pathListEditor(s, &a.ProtectedPaths, tools.DefaultProtectedPaths())},
		{title: "Allowed paths", description: "Folders inside protected paths the agent may use anyway, one per line: by default GoCode's skills and plugins, whose instructions point at their own files. Reading them never asks; changing them is asked about like anything outside the project.",
			keywords: "allowed whitelist exceptions paths folders protected skills plugins references", wide: true,
			control: pathListEditor(s, &a.AllowedPaths, tools.DefaultAllowedPaths())},
		{title: "Tool folders", description: "Where compilers, SDKs and other tools are installed, one per line. The agent may look in them and run what they hold without asking, in any mode, even where they're protected, so it can find the tools a task needs; changing them is never allowed this way. The folders on your PATH are included too.",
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

var outsideAccessMinutes = []int{5, 15, 30, 60, 120, 240, settings.NoTimeLimit}

func outsideAccessLabel(minutes int) string {
	switch {
	case minutes == settings.NoTimeLimit:
		return "Until I turn it off"
	case minutes < 60:
		return strconv.Itoa(minutes) + " minutes"
	case minutes == 60:
		return "1 hour"
	}
	return strconv.Itoa(minutes/60) + " hours"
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
