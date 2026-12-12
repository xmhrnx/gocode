package agent

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"gocode/internal/settings"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
	shelltools "gocode/internal/tools/shell"
)

// Mode is a chat's overall stance on tool use, picked in the composer.
type Mode string

// Permissions decides whether a tool call needs the user's approval.
type Permissions struct {
	mu            sync.Mutex
	mode          Mode
	policies      map[tools.Access]settings.Policy
	alwaysAllowed map[string]bool
}

const (
	// ModeAsk follows the per-access policies from the settings.
	ModeAsk Mode = "ask"
	// ModeAutoEdit also allows file edits in the project folder without
	// asking.
	ModeAutoEdit Mode = "auto-edit"
	// ModeFullAccess allows everything without asking: changes in the
	// project folder, and looking anywhere outside it.
	ModeFullAccess Mode = "full"
	// ModeReadOnly denies edits and commands: for exploring and planning.
	ModeReadOnly Mode = "read-only"
	// ModeChat disables tools even if the mode changes during a run.
	ModeChat Mode = "chat"
)

// Verdict is what to do about one tool call, and why.
type Verdict struct {
	Policy settings.Policy
	// Reason explains a denial.
	Reason string
	// Outside are the paths the call reaches outside the project folder.
	Outside []string
}

// NewPermissions returns permissions using the policies from the settings.
func NewPermissions(mode Mode, cfg settings.Agent) *Permissions {
	p := &Permissions{mode: mode, alwaysAllowed: map[string]bool{}}
	p.SetPolicies(cfg)
	return p
}

// SetPolicies replaces the per-access policies.
func (p *Permissions) SetPolicies(cfg settings.Agent) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.policies = map[tools.Access]settings.Policy{
		tools.AccessRead: cfg.ReadPolicy, tools.AccessWrite: cfg.WritePolicy,
		tools.AccessExecute: cfg.ExecutePolicy, tools.AccessNetwork: cfg.NetworkPolicy,
	}
}

// Mode returns the current mode.
func (p *Permissions) Mode() Mode {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mode
}

// SetMode changes the mode; it applies to the next tool call.
func (p *Permissions) SetMode(mode Mode) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = mode
}

// AllowAlways stops asking about the tool for the rest of the session.
func (p *Permissions) AllowAlways(toolName string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.alwaysAllowed[toolName] = true
}

// Check decides what to do about a call. In every mode, protected paths
// are denied, except the allowed paths inside them and, for looking and
// running, the tool folders; and changing anything outside the project
// folder is denied. Looking outside it follows the mode.
func (p *Permissions) Check(tool tools.Tool, env tools.Env, args json.RawMessage) Verdict {
	paths := tools.CallPaths(tool, env, args)
	readOnly := shelltools.ReadOnlyCall(tool, args)
	writePaths := tools.WritePaths(tool, env, args)
	writeSet := make(map[string]bool, len(writePaths))
	for _, path := range writePaths {
		writeSet[path] = true
	}
	for _, path := range paths {
		protected := tools.ProtectedPath(env, path)
		if readOnly || !writeSet[path] {
			// The command may name a tool folder or an allowed folder to
			// read or execute; those stay usable even inside a protected
			// one. Only an actual write target is checked strictly.
			protected = tools.ProtectedForReading(env, path)
		}
		if protected != "" {
			return Verdict{Policy: settings.PolicyDeny, Reason: fmt.Sprintf(
				"%s is protected in Settings → Permissions: the agent may not touch it in any mode. Do not try to reach it another way.", protected)}
		}
	}
	var outside []string
	if readOnly {
		for _, path := range paths {
			if tools.InProject(env, path) || tools.AllowedPath(env, path) || tools.ToolPath(env, path) {
				continue
			}
			outside = append(outside, path)
		}
	} else {
		// Only explicit write targets are checked. A command that merely
		// mentions /usr/bin or the Go toolchain is not changing it.
		for _, path := range writePaths {
			if tools.InProject(env, path) || tools.ScratchPath(env, path) {
				continue
			}
			outside = append(outside, path)
		}
	}
	if len(outside) > 0 && !readOnly {
		return Verdict{Policy: settings.PolicyDeny, Outside: outside, Reason: fmt.Sprintf(
			"Changing files outside the project folder is not allowed (%s). You may read them and write to temporary scratch space; make changes only inside the project folder, and tell the user what to change elsewhere.",
			strings.Join(outside, ", "))}
	}
	if p == nil {
		return Verdict{Policy: settings.PolicyDeny, Reason: "No tool permission policy is configured."}
	}
	scratchOnly := !readOnly && len(writePaths) > 0
	for _, path := range writePaths {
		if !tools.ScratchPath(env, path) {
			scratchOnly = false
			break
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	access := tool.Access()
	if readOnly {
		access = tools.AccessRead
	}
	verdict := Verdict{Policy: settings.PolicyAsk, Outside: outside}
	switch {
	case p.mode == ModeChat:
		verdict.Policy, verdict.Reason = settings.PolicyDeny, "Tools are disabled in Chat only mode."
	case p.mode == ModeReadOnly && (access == tools.AccessWrite || access == tools.AccessExecute || writesFiles(tool)):
		verdict.Policy = settings.PolicyDeny
		verdict.Reason = fmt.Sprintf("This action is not allowed in the current permission mode (%s). Do not try to achieve it another way.", p.mode)
	case scratchOnly:
		verdict.Policy = settings.PolicyAllow
	case p.mode == ModeFullAccess:
		verdict.Policy = settings.PolicyAllow
	case p.mode == ModeAutoEdit && access == tools.AccessWrite:
		verdict.Policy = settings.PolicyAllow
	case p.alwaysAllowed[tool.Spec().Name]:
		verdict.Policy = settings.PolicyAllow
	default:
		if policy, ok := p.policies[access]; ok {
			verdict.Policy = policy
		}
		if verdict.Policy == settings.PolicyDeny {
			verdict.Reason = fmt.Sprintf("This kind of action (%s) is turned off in Settings → Permissions. Do not try to achieve it another way.", access)
		}
	}
	return verdict
}

// writesFiles reports whether a tool that isn't a write tool writes files
// all the same, like a download.
func writesFiles(tool tools.Tool) bool {
	_, ok := tool.(filetools.DownloadFile)
	return ok
}

// Offers reports whether some call to this tool can be authorized in the
// current mode. Path and argument restrictions still apply at execution.
func (p *Permissions) Offers(tool tools.Tool) bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	access := tool.Access()
	switch {
	case p.mode == ModeChat:
		return false
	case p.mode == ModeReadOnly && (access == tools.AccessWrite || access == tools.AccessExecute || writesFiles(tool)):
		return false
	case p.mode == ModeFullAccess || (p.mode == ModeAutoEdit && access == tools.AccessWrite):
		return true
	case p.alwaysAllowed[tool.Spec().Name]:
		return true
	default:
		return p.policies[access] != settings.PolicyDeny
	}
}

// OffersHostedSearch respects a network denial. Hosted search is a separate
// opt-in setting because these providers do not offer a local approval step.
func (p *Permissions) OffersHostedSearch() bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mode != ModeChat && (p.mode == ModeFullAccess || p.policies[tools.AccessNetwork] != settings.PolicyDeny)
}
