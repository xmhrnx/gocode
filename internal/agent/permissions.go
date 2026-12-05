package agent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"gocode/internal/settings"
	"gocode/internal/tools"
)

// Mode is a chat's overall stance on tool use, picked in the composer.
type Mode string

// Permissions decides whether a tool call needs the user's approval.
type Permissions struct {
	mu            sync.Mutex
	mode          Mode
	policies      map[tools.Access]settings.Policy
	alwaysAllowed map[string]bool
	// outsideUntil ends ModeUnrestricted; zero means it has no end.
	outsideUntil time.Time
	now          func() time.Time
}

const (
	// ModeAsk follows the per-access policies from the settings.
	ModeAsk Mode = "ask"
	// ModeAutoEdit also allows file edits in the project folder without
	// asking.
	ModeAutoEdit Mode = "auto-edit"
	// ModeFullAccess allows everything in the project folder without
	// asking; anything that reaches outside it is still asked about.
	ModeFullAccess Mode = "full"
	// ModeUnrestricted is ModeFullAccess outside the project folder too,
	// for a limited time, after which it falls back to ModeFullAccess.
	ModeUnrestricted Mode = "unrestricted"
	// ModeReadOnly denies edits and commands: for exploring and planning.
	ModeReadOnly Mode = "read-only"
)

// Verdict is what to do about one tool call, and why.
type Verdict struct {
	Policy settings.Policy
	// Reason explains a denial, or why a call is asked about although the
	// mode would allow it.
	Reason string
	// Outside are the paths the call reaches outside the project folder.
	Outside []string
}

// NewPermissions returns permissions using the policies from the settings.
func NewPermissions(mode Mode, cfg settings.Agent) *Permissions {
	p := &Permissions{mode: mode, alwaysAllowed: map[string]bool{}, now: time.Now}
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

// Mode returns the current mode. ModeUnrestricted whose time is up reads
// as ModeFullAccess.
func (p *Permissions) Mode() Mode {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.currentMode()
}

func (p *Permissions) currentMode() Mode {
	if p.mode == ModeUnrestricted && !p.outsideUntil.IsZero() && !p.now().Before(p.outsideUntil) {
		p.mode, p.outsideUntil = ModeFullAccess, time.Time{}
	}
	return p.mode
}

// SetMode changes the mode; it applies to the next tool call. For
// ModeUnrestricted, limit is how long it lasts; 0 or less means until
// the mode is changed.
func (p *Permissions) SetMode(mode Mode, limit time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode, p.outsideUntil = mode, time.Time{}
	if mode == ModeUnrestricted && limit > 0 {
		p.outsideUntil = p.now().Add(limit)
	}
}

// OutsideUntil returns when access outside the project folder ends: zero
// when it isn't granted or has no end.
func (p *Permissions) OutsideUntil() time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.currentMode() != ModeUnrestricted {
		return time.Time{}
	}
	return p.outsideUntil
}

// AllowAlways stops asking about the tool for the rest of the session, as
// long as its calls stay in the project folder.
func (p *Permissions) AllowAlways(toolName string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.alwaysAllowed[toolName] = true
}

// Check decides what to do about a call. Protected paths are denied in
// every mode, except the allowed paths inside them, which reads treat as
// part of the project folder, and reading and running from the tool
// folders; in the modes that allow without asking, a call reaching
// outside the project folder is asked about unless access outside it has
// been granted.
func (p *Permissions) Check(tool tools.Tool, env tools.Env, args json.RawMessage) Verdict {
	paths := tools.CallPaths(tool, env, args)
	// Looking in the tool folders and running what they hold is like
	// working in the project folder: it's how the agent finds the
	// compilers and SDKs a task needs.
	if tools.ReadOnlyCall(tool, args) {
		paths = slices.DeleteFunc(paths, func(path string) bool { return tools.ToolPath(env, path) })
	}
	for _, path := range paths {
		if protected := tools.ProtectedPath(env, path); protected != "" {
			return Verdict{Policy: settings.PolicyDeny, Reason: fmt.Sprintf(
				"%s is protected in Settings → Permissions: the agent may not touch it in any mode. Do not try to reach it another way.", protected)}
		}
	}
	var outside []string
	for _, path := range paths {
		if !tools.Within(path, env.WorkDir) && !(tool.Access() == tools.AccessRead && tools.AllowedPath(env, path)) {
			outside = append(outside, path)
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	mode := p.currentMode()
	access := tool.Access()
	inside := len(outside) == 0
	verdict := Verdict{Policy: settings.PolicyAsk, Outside: outside}
	switch {
	case mode == ModeReadOnly && (access == tools.AccessWrite || access == tools.AccessExecute):
		verdict.Policy = settings.PolicyDeny
		verdict.Reason = fmt.Sprintf("This action is not allowed in the current permission mode (%s). Do not try to achieve it another way.", mode)
	case mode == ModeUnrestricted:
		verdict.Policy = settings.PolicyAllow
	case mode == ModeFullAccess && inside:
		verdict.Policy = settings.PolicyAllow
	case mode == ModeAutoEdit && access == tools.AccessWrite && inside:
		verdict.Policy = settings.PolicyAllow
	case p.alwaysAllowed[tool.Spec().Name] && inside:
		verdict.Policy = settings.PolicyAllow
	case !inside && (mode == ModeFullAccess || mode == ModeAutoEdit):
		verdict.Reason = "Outside the project folder: " + strings.Join(outside, ", ")
	default:
		if policy, ok := p.policies[access]; ok {
			verdict.Policy = policy
		}
		if verdict.Policy == settings.PolicyDeny {
			verdict.Reason = fmt.Sprintf("This kind of action (%s) is turned off in Settings → Permissions. Do not try to achieve it another way.", access)
		}
	}
	if verdict.Policy == settings.PolicyAsk && verdict.Reason == "" && !inside {
		verdict.Reason = "Outside the project folder: " + strings.Join(outside, ", ")
	}
	return verdict
}
