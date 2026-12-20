package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func TestBrowserSlideKeepsChatLayoutWidthSteady(t *testing.T) {
	const windowWidth, browserWidth = 1200, 480
	for _, tab := range []struct {
		name   string
		isChat bool
	}{
		{name: "chat", isChat: true},
		{name: "remote"},
	} {
		t.Run(tab.name, func(t *testing.T) {
			browser := giode.Raw(func(gtx giode.Context) giode.Dimensions {
				return giode.Dimensions{Size: image.Pt(browserWidth, gtx.Constraints.Max.Y)}
			})
			slide := giode.Transition(browser, giode.CollapseWidth, giode.TransitionNormal, giode.EaseOut).Hidden()
			root := &Root{browser: &browserPanel{slide: slide}}
			var layoutWidth, visibleWidth int
			content := giode.Raw(func(gtx giode.Context) giode.Dimensions {
				layoutWidth = gtx.Constraints.Max.X
				visibleWidth = layoutWidth
				if clip := elements.CurrentVisibleClip(); clip != nil {
					visibleWidth = clip.Size.X
				}
				return giode.Dimensions{Size: gtx.Constraints.Max}
			})
			var ops op.Ops
			gtx := layout.Context{
				Ops: &ops, Now: time.Unix(1, 0),
				Constraints: layout.Exact(image.Pt(windowWidth, 760)),
				Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			}
			frame := func() {
				ops.Reset()
				gtx.Now = gtx.Now.Add(16 * time.Millisecond)
				elements.BeginFrame()
				root.workspacePane(content, tab.isChat).Layout(gtx)
				elements.EndFrame()
			}
			frame()
			if layoutWidth != windowWidth {
				t.Fatalf("closed browser: got layout width %d, want %d", layoutWidth, windowWidth)
			}
			for _, open := range []bool{true, false} {
				slide.SetVisible(open)
				widths := map[int]bool{}
				for i := 0; i < 60 && slide.Animating(); i++ {
					frame()
					if slide.Animating() {
						wantWidth := visibleWidth
						if tab.isChat {
							wantWidth = windowWidth
						}
						if layoutWidth != wantWidth {
							t.Fatalf("sliding (opening=%v): got layout width %d, want %d", open, layoutWidth, wantWidth)
						}
						widths[visibleWidth] = true
					}
				}
				if slide.Animating() || len(widths) < 2 {
					t.Fatalf("expected multiple visible widths and a completed slide (opening=%v), got %v", open, widths)
				}
				wantWidth := windowWidth
				if open {
					wantWidth -= browserWidth
				}
				if layoutWidth != wantWidth || visibleWidth != wantWidth {
					t.Fatalf("settled (open=%v): got layout %d and visible %d, want %d", open, layoutWidth, visibleWidth, wantWidth)
				}
			}
		})
	}
}
