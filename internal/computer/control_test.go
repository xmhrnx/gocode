package computer

import (
	"encoding/json"
	"image"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestDesktopGrantIsExclusiveAndRevocable(t *testing.T) {
	var desktop Controller
	first, second := desktop.Session(), desktop.Session()
	if first.Enabled() || desktop.Enabled() {
		t.Fatal("new chats start with desktop control enabled")
	}
	first.Enable()
	stale, ok := first.Tool()
	if !ok {
		t.Fatal("enabled chat did not receive the desktop tool")
	}
	second.Enable()
	if first.Enabled() || !second.Enabled() || stale.grant.ctx.Err() == nil {
		t.Fatal("transferring the grant did not revoke the first chat")
	}
	second.Disable()
	first.Enable()
	result := stale.Run(t.Context(), tools.Env{}, json.RawMessage(`{"action":"screenshot"}`))
	if !result.IsError || !strings.Contains(result.Output, "off") {
		t.Fatalf("an old tool regained access after enabling its chat again: %+v", result)
	}
	desktop.Disable()
	if desktop.Enabled() || first.Enabled() {
		t.Fatal("the global stop did not revoke desktop control")
	}
}

func TestFrameMapsScaledCoordinatesToDisplay(t *testing.T) {
	f := frame{
		bounds: image.Rect(-1920, 120, 0, 1200),
		size:   image.Pt(1280, 720),
	}
	x, y := 640, 360
	p, err := f.point(&x, &y)
	if err != nil || p != image.Pt(-960, 660) {
		t.Fatalf("mapped (%d,%d) to %v, %v", x, y, p, err)
	}
	x = f.size.X
	if _, err := f.point(&x, &y); err == nil {
		t.Fatal("an out-of-frame point was accepted")
	}
}
