package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"gocode/internal/agent"
	"gocode/internal/tools"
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
