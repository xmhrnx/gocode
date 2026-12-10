package agent

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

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
	alwaysAllowed map[[32]byte]bool
}

const (
	// ModeAsk follows the per-access policies from the settings.
	ModeAsk Mode = "ask"
	// ModeAutoEdit also allows file edits in the project folder without
	// asking.
	ModeAutoEdit Mode = "auto-edit"
	// ModeFullAccess is the Project mode (the legacy wire value is "full").
	// It allows bounded workspace actions, not arbitrary host subprocesses.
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
	Outside         []string
	Review          string
	OneShot         bool
	NativeDownloads bool
}

// NewPermissions returns permissions using the policies from the settings.
func NewPermissions(mode Mode, cfg settings.Agent) *Permissions {
	p := &Permissions{mode: mode, alwaysAllowed: map[[32]byte]bool{}}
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

// AllowAgain remembers only this tool, argument payload, project and shell.
func (p *Permissions) AllowAgain(tool tools.Tool, env tools.Env, args json.RawMessage) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.alwaysAllowed[approvalKey(tool, env, args)] = true
}

func approvalKey(tool tools.Tool, env tools.Env, args json.RawMessage) [32]byte {
	var shellScope string
	if bash, ok := tool.(tools.Bash); ok {
		args = tools.BashApprovalArgs(args)
		shellScope, _ = bash.Preview(env, args)
	}
	var compact bytes.Buffer
	if json.Compact(&compact, args) != nil {
		compact.Write(args)
	}
	key, _ := json.Marshal([]string{tool.Spec().Name, env.WorkDir, env.Shell, shellScope, compact.String()})
	return sha256.Sum256(key)
}

// Check decides what to do about a call. In every mode, protected paths
// are denied, except the allowed paths inside them and, for looking and
// running, the tool folders; and changing anything outside the project
// folder is denied. Looking outside it follows the mode.
func (p *Permissions) Check(tool tools.Tool, env tools.Env, args json.RawMessage) Verdict {
	tool = tools.BashInspection(tool, args)
	paths := tools.CallPaths(tool, env, args)
	readOnly := tools.ReadOnlyCall(tool, args)
	for _, path := range paths {
		protected := tools.ProtectedPath(env, path)
		if readOnly {
			protected = tools.ProtectedForReading(env, path)
		}
		if protected != "" {
			return Verdict{Policy: settings.PolicyDeny, Reason: fmt.Sprintf(
				"%s is protected in Settings → Permissions: the agent may not touch it in any mode. Do not try to reach it another way.", protected)}
		}
	}
	var outside []string
	for _, path := range paths {
		if tools.InProject(env, path) || (readOnly && (tools.AllowedPath(env, path) || tools.ToolPath(env, path))) {
			continue
		}
		outside = append(outside, path)
	}
	if len(outside) > 0 && !readOnly {
		return Verdict{Policy: settings.PolicyDeny, Outside: outside, Reason: fmt.Sprintf(
			"Changing files outside the project folder is not allowed (%s). You may read them; make changes only inside the project folder, and tell the user what to change elsewhere.",
			strings.Join(outside, ", "))}
	}
	if reason := tools.BlockedCommand(tool, args); reason != "" {
		return Verdict{Policy: settings.PolicyDeny, Reason: reason, Outside: outside}
	}
	if p == nil {
		return Verdict{Policy: settings.PolicyDeny, Reason: "No tool permission policy is configured."}
	}
	p.mu.Lock()
	mode, reason := p.mode, p.denied(tool)
	p.mu.Unlock()
	if reason != "" {
		return Verdict{Policy: settings.PolicyDeny, Reason: reason, Outside: outside}
	}
	// In Project mode, native file tools already enforce the workspace
	// boundary at execution. Replacing a file doesn't widen that boundary.
	review := tools.ReviewHostAction(tool, args)
	if review == "" && mode != ModeFullAccess {
		review = tools.ReviewFileChange(tool, env, args)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.mode != mode {
		return Verdict{Policy: settings.PolicyDeny, Reason: "The permission mode changed. Reissue the call under the current mode."}
	}
	if reason := p.denied(tool); reason != "" {
		return Verdict{Policy: settings.PolicyDeny, Reason: reason, Outside: outside}
	}
	_, download := tool.(tools.DownloadFile)
	v := Verdict{Policy: settings.PolicyAsk, Outside: outside, NativeDownloads: download && mode == ModeFullAccess}
	if review != "" {
		v.Review, v.OneShot = review, true
		return v
	}
	if _, shell := tool.(tools.Bash); shell {
		if env.ProjectShell != nil {
			v.Review = "This shell command runs with filesystem writes confined to the project and private tool scratch."
			if p.mode == ModeFullAccess || p.policies[tools.AccessExecute] == settings.PolicyAllow || p.alwaysAllowed[approvalKey(tool, env, args)] {
				v.Policy = settings.PolicyAllow
			}
			return v
		}
		if p.policies[tools.AccessNetwork] == settings.PolicyDeny {
			return Verdict{Policy: settings.PolicyDeny, Reason: "A host shell cannot enforce the Network denial. Use dedicated tools instead."}
		}
		v.Review = "A project write sandbox isn't available for this call. It runs with your account's permissions."
		if p.alwaysAllowed[approvalKey(tool, env, args)] {
			v.Policy = settings.PolicyAllow
		}
		return v
	}
	if p.alwaysAllowed[approvalKey(tool, env, args)] {
		v.Policy = settings.PolicyAllow
		return v
	}
	if len(outside) != 0 && !(p.mode == ModeFullAccess && tool.Access() == tools.AccessRead) {
		v.Review = "This reads outside the project. Review the listed paths before proceeding."
		return v
	}
	if p.mode == ModeFullAccess {
		v.Policy = settings.PolicyAllow
		return v
	}
	v.Policy = settings.PolicyAllow
	for _, access := range tools.Accesses(tool) {
		if p.mode == ModeAutoEdit && access == tools.AccessWrite {
			continue
		}
		if p.policies[access] != settings.PolicyAllow {
			v.Policy = settings.PolicyAsk
			break
		}
	}
	return v
}

// denied is shared by discovery and execution. Call with p.mu held.
func (p *Permissions) denied(tool tools.Tool) string {
	if p.mode == ModeChat {
		return "Tools are disabled in Chat only mode."
	}
	if p.mode == ModeReadOnly {
		if _, host := tool.(tools.HostAction); host {
			return "This action may change state and is disabled in Read only mode."
		}
	}
	if _, shell := tool.(tools.Bash); shell {
		if p.policies[tools.AccessWrite] == settings.PolicyDeny {
			return "Shell commands can write files and are disabled while Write is set to Never allow."
		}
		if p.policies[tools.AccessRead] == settings.PolicyDeny {
			return "Shell commands can read files and are disabled while Read is set to Never allow."
		}
	}
	for _, access := range tools.Accesses(tool) {
		if p.mode == ModeReadOnly && (access == tools.AccessWrite || access == tools.AccessExecute) {
			return "This action is disabled in Read only mode."
		}
		if p.policies[access] == settings.PolicyDeny {
			return fmt.Sprintf("This kind of action (%s) is turned off in Settings → Permissions.", access)
		}
	}
	return ""
}

// Offers reports whether some call to this tool can be authorized in the
// current mode. Path and argument restrictions still apply at execution.
func (p *Permissions) Offers(tool tools.Tool) bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.denied(tool) == ""
}

// OffersHostedSearch respects a network denial. Hosted search is a separate
// opt-in setting because these providers do not offer a local approval step.
func (p *Permissions) OffersHostedSearch() bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mode != ModeChat && p.policies[tools.AccessNetwork] != settings.PolicyDeny
}
