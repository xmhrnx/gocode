package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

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
	r.always = giode.Button("Allow this exact call again", giode.Styles{BorderColor: theme.Border, Color: theme.Text, BorderRadius: 8,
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

func (r *permissionCard) Layout(gtx giode.Context) giode.Dimensions {
	pending := r.tab.pendingRequest()
	if pending == nil {
		r.shown, r.detail = nil, ""
		return giode.Dimensions{}
	}
	req := pending.request
	if r.shown != pending {
		r.shown = pending
		r.detail = permissionPreview(req)
		r.preview.ScrollTo(0)
		r.preview.ScrollToX(0)
		r.feedback.SetText("")
	}
	children := []giode.Element{
		giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter},
			theme.Icon("shield-alert", 17, theme.Warning),
			giode.Text(accessQuestion(req.Access), giode.Styles{Color: theme.Text, FontWeight: giode.FontWeightSemiBold})),
		giode.Text(req.Summary, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
	}
	if req.Review != "" {
		children = append(children, giode.Text(req.Review, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small}))
	}
	if len(req.Outside) != 0 {
		children = append(children, giode.Text("Outside the project folder", giode.Styles{Color: theme.Danger,
			FontSize: theme.Sizes.Small, FontWeight: giode.FontWeightSemiBold}))
	}
	if r.detail != "" {
		// Scroll takes its viewport from the parent's constraints, not from
		// size styles on the Scroll itself. Leave room for the controls on
		// short windows, and grow the preview when there's room to read it.
		limit := min(230, max(60, gtx.Constraints.Max.Y/(4*max(1, gtx.Dp(1)))))
		children = append(children, giode.Box(giode.Styles{Width: -1, MaxHeight: properties.MaxHeight(limit),
			BorderRadius: 8, Background: theme.CodeBack, Padding: giode.SymmetricInset(12, 6)}, r.preview))
	}
	buttons := []giode.Element{r.allow}
	if !req.OneShot {
		buttons = append(buttons, r.always)
	}
	buttons = append(buttons, r.deny)
	children = append(children, r.feedback,
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, buttons...))
	return giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyCenter, Padding: giode.Inset{Left: 20, Right: 20, Bottom: 8}},
		giode.Stack(giode.Styles{Width: -1, MaxWidth: chatWidth(r.tab), Gap: 7, Padding: giode.UniformInset(12), BorderRadius: 12,
			Background: theme.WarningSoft, BorderWidth: 1, BorderColor: giode.Mix("theme.warning", "theme.surface", 0.45)},
			children...),
	).Layout(gtx)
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
