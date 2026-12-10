package remoteui

import (
	"image"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"

	"gocode/internal/remote/wire"
)

func TestPermissionPreviewLeavesRoomForPhoneActions(t *testing.T) {
	fonts.UseGofont()
	w := &wire.Permission{Summary: "Check the project", Detail: strings.Repeat("go test ./...\n", 150)}
	a := &App{link: &link{view: wire.ChatView{Permission: w}}}
	card := newPermissionCard(a)
	area := image.Pt(360, 350) // space below the history and above the composer
	defer elements.SetWindowSize(image.Point{})
	frame := func() map[string]image.Rectangle {
		var ops op.Ops
		elements.SetWindowSize(area)
		elements.BeginFrame()
		elements.BeginSemantics()
		card.Layout(layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: area}})
		byLabel := map[string]image.Rectangle{}
		for _, n := range elements.EndSemantics() {
			if !n.Bounds.Empty() {
				byLabel[n.Label] = n.Bounds
			}
		}
		elements.EndFrame()
		return byLabel
	}
	bounds := frame()
	if view, content := card.preview.ViewportHeight(), card.preview.ContentHeight(); view <= 0 || view > 180 || content <= view {
		t.Errorf("preview does not scroll within its cap: view %d, content %d", view, content)
	}
	for _, label := range []string{"Allow", "Allow this exact call again", "Deny"} {
		if r := bounds[label]; r.Empty() || !r.In(image.Rectangle{Max: area}) {
			t.Errorf("phone action %q is not fully visible: %v", label, r)
		}
	}
	w.DesktopOnly = true
	bounds = frame()
	if !bounds["Allow"].Empty() || !bounds["Allow this exact call again"].Empty() || bounds["Deny"].Empty() {
		t.Error("a desktop-only request must offer only Deny on the phone")
	}
}
