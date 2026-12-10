package chat

import (
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"gocode/assets"
	"gocode/internal/agent"
	"gocode/internal/catalog"
	"gocode/internal/llm"
	"gocode/internal/settings"
	"gocode/internal/tools"
	"gocode/ui/core"
)

func TestPermissionControlsStayVisibleAndClickable(t *testing.T) {
	if err := assets.Load(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		size     image.Point
		preview  string
		scrolled bool
		oneShot  bool
		outside  []string
		decision agent.Decision
	}{
		{name: "first request", size: image.Pt(1240, 760), preview: "go test ./...", decision: agent.DecisionAllow},
		{name: "long request while scrolled up", size: image.Pt(560, 380), scrolled: true, oneShot: true,
			preview: strings.Repeat("echo "+strings.Repeat("x", 200)+"\n", 80),
			outside: []string{"/example/path"}, decision: agent.DecisionDeny},
		{name: "remember exact call", size: image.Pt(560, 380), preview: "git status", decision: agent.DecisionAllowAlways},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := settings.Default()
			tab := New(&core.Services{Settings: &cfg, Models: catalog.NewModelStore(nil, nil, nil)}, t.TempDir(), "")
			tab.session.Messages = []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("Run the checks")}}}
			if tt.scrolled {
				for range 30 {
					tab.session.Messages = append(tab.session.Messages, llm.Message{Role: llm.RoleAssistant,
						Parts: []llm.Part{llm.TextPart("Investigation progress")}})
				}
			}
			tab.run = newActiveRun(func() {})
			var router input.Router
			frame := func() map[string]image.Rectangle {
				var ops op.Ops
				elements.SetWindowSize(tt.size)
				elements.BeginFrame()
				elements.BeginSemantics()
				gtx := layout.Context{Ops: &ops, Source: router.Source(), Constraints: layout.Exact(tt.size),
					Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
				tab.View().Layout(gtx)
				bounds := map[string]image.Rectangle{}
				for _, node := range elements.EndSemantics() {
					if !node.Bounds.Empty() {
						bounds[node.Label] = node.Bounds
					}
				}
				elements.EndFrame()
				router.Frame(&ops)
				return bounds
			}
			defer elements.SetWindowSize(image.Point{})
			frame()
			if tt.scrolled {
				tab.transcript.list.ScrollBy(0, -200)
				frame()
			}
			ask := &pendingPermission{
				request: agent.PermissionRequest{Access: tools.AccessExecute, Summary: "Run project checks", Preview: tt.preview,
					Review:  "This shell command has your account's permissions. GoCode does not sandbox its subprocesses.",
					Outside: tt.outside, OneShot: tt.oneShot},
				answer: make(chan agent.PermissionAnswer, 1),
			}
			tab.run.ask = ask
			tab.changed()
			bounds := frame()
			frameRect := image.Rectangle{Max: tt.size}
			labels := []string{"Allow this command?", "Allow", "Deny", "Message box"}
			if !tt.oneShot {
				labels = append(labels, "Allow this exact call again")
			} else if !bounds["Allow this exact call again"].Empty() {
				t.Error("a one-shot approval offered to remember the decision")
			}
			if len(tt.outside) != 0 {
				labels = append(labels, "Outside the project folder")
			}
			for _, label := range labels {
				box := bounds[label]
				if box.Empty() || !box.In(frameRect) {
					t.Errorf("%q is not fully within the window: %v (window %v)", label, box, frameRect)
				}
			}
			preview := tab.approval.preview
			if preview.ViewportHeight() <= 0 || preview.ViewportHeight() > tt.size.Y/3 {
				t.Errorf("invalid review viewport height: %d", preview.ViewportHeight())
			}
			if tt.scrolled && (preview.ContentHeight() <= preview.ViewportHeight() || preview.MaxOffsetX() <= 0 || tab.transcript.list.Following()) {
				t.Error("long preview should scroll in both directions without moving the transcript")
			}
			choice := map[agent.Decision]string{agent.DecisionAllow: "Allow", agent.DecisionAllowAlways: "Allow this exact call again", agent.DecisionDeny: "Deny"}[tt.decision]
			button := bounds[choice]
			if t.Failed() {
				return
			}
			if button.Max.Y > bounds["Message box"].Min.Y {
				t.Fatalf("approval button overlaps the composer: %v", button)
			}
			center := button.Min.Add(button.Size().Div(2))
			p := f32.Pt(float32(center.X), float32(center.Y))
			router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p})
			frame()
			router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p})
			frame()
			select {
			case answer := <-ask.answer:
				if answer.Decision != tt.decision {
					t.Fatalf("clicked %s, got %v", choice, answer.Decision)
				}
			default:
				t.Fatalf("visible %s button did not submit a decision", choice)
			}
			if tab.pendingRequest() != nil || !frame()["Allow"].Empty() {
				t.Fatal("closed approval still present")
			}
		})
	}
}
