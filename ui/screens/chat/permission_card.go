package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"gocode/internal/agent"
	"gocode/internal/tools"
	"gocode/ui/theme"
)

// permissionCard keeps approvals above the composer, independent of the
// transcript's virtual rows and where the user has scrolled.
type permissionCard struct {
	tab      *ChatTab
	shown    *pendingPermission
	feedback *input.Input
	allow    *giode.ButtonElement
	always   *giode.ButtonElement
	deny     *giode.ButtonElement
	preview  *scroll.Scroll
	detail   string
}

func newPermissionCard(tab *ChatTab) *permissionCard {
	r := &permissionCard{tab: tab}
	r.feedback = giode.Input.Text("Optional: tell the agent what to do instead", giode.Styles{
		Background: theme.Canvas, BorderColor: theme.Border, BorderRadius: 8, Color: theme.Text, FontSize: theme.Sizes.Small,
	}).Submit(func(string) { r.answer(agent.DecisionDeny) })
	r.allow = giode.Button("Allow", giode.Styles{Background: theme.Primary, Color: theme.OnPrimary, BorderRadius: 8,
		FontSize: theme.Sizes.Small, Padding: giode.SymmetricInset(14, 7)}).OnClick(func() { r.answer(agent.DecisionAllow) })
	r.always = giode.Button("Always allow", giode.Styles{BorderColor: theme.Border, Color: theme.Text, BorderRadius: 8,
		FontSize: theme.Sizes.Small, Padding: giode.SymmetricInset(14, 7)}).Variant(giode.VariantOutlined).
		OnClick(func() { r.answer(agent.DecisionAllowAlways) })
	r.deny = giode.Button("Deny", giode.Styles{Background: theme.Danger, Color: theme.Danger, BorderRadius: 8,
		FontSize: theme.Sizes.Small, Padding: giode.SymmetricInset(14, 7)}).Variant(giode.VariantGhost).
		OnClick(func() { r.answer(agent.DecisionDeny) })
	r.preview = giode.Scroll(func() giode.Element {
		return giode.Text(r.detail, theme.Mono()).Selectable(r)
	}).Axis(scroll.Vertical | scroll.Horizontal).FitContent(true)
	return r
}

func (r *permissionCard) answer(decision agent.Decision) {
	if r.shown != nil && r.tab.pendingRequest() == r.shown {
		r.tab.answerPermission(decision, r.feedback.Text())
		r.feedback.SetText("")
	}
}

func permissionPreview(req agent.PermissionRequest) string {
	if len(req.Outside) == 0 {
		return req.Preview
	}
	paths := "Outside paths:\n" + strings.Join(req.Outside, "\n")
	if req.Preview == "" {
		return paths
	}
	return req.Preview + "\n\n" + paths
}

func accessQuestion(access tools.Access) string {
	switch access {
	case tools.AccessWrite:
		return "Allow this file change?"
	case tools.AccessExecute:
		return "Allow this command?"
	case tools.AccessNetwork:
		return "Allow this network request?"
	}
	return "Allow this action?"
}
