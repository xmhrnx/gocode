package remoteui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/kit"

	"gocode/internal/remote/host"
	"gocode/ui/components"
	"gocode/ui/theme"
)

// hostPairScreen shows a code that lets another device control this
// computer, turning remote access on if it was off.
type hostPairScreen struct {
	app     *App
	back    *components.IconButton
	again   *giode.ButtonElement
	copy    giode.Element
	code    string
	expires time.Time
	busy    bool
	done    string
	err     string
	stop    context.CancelFunc
}

// hostPairWindow mirrors how long the host accepts a code.
const hostPairWindow = 10 * time.Minute

func newHostPairScreen(a *App) *hostPairScreen {
	h := &hostPairScreen{app: a}
	h.back = components.NewIconButton("chevron-left", "Back", func() { h.cancel(); a.router.Back() }).SetSize(20)
	h.again = outlineButton("Show a new code", h.start)
	h.copy = giode.CopyButton(func() string { return h.code }, giode.Styles{Color: theme.Muted})
	return h
}

// start turns remote access on and asks for a code.
func (h *hostPairScreen) start() {
	access := h.app.host
	if access == nil || h.busy {
		return
	}
	h.cancel()
	access.Enable()
	ctx, cancel := context.WithCancel(context.Background())
	h.busy, h.stop, h.code, h.done, h.err = true, cancel, "", "", ""
	go func() {
		code, result, err := access.Pair(ctx)
		h.app.post(func() {
			h.busy = false
			if err != nil {
				h.err = err.Error()
				return
			}
			h.code, h.expires = code, time.Now().Add(hostPairWindow)
		})
		if err == nil {
			r := <-result
			h.app.post(func() { h.finish(r) })
		}
	}()
}

func (h *hostPairScreen) finish(r host.PairResult) {
	h.code = ""
	switch {
	case r.Err == nil:
		h.done = r.Device
	case errors.Is(r.Err, context.Canceled):
	default:
		h.err = r.Err.Error()
	}
}

func (h *hostPairScreen) cancel() {
	if h.app.host != nil && h.code != "" {
		h.app.host.CancelPairing()
	}
	if h.stop != nil {
		h.stop()
	}
	h.code = ""
}

func (h *hostPairScreen) Layout(gtx giode.Context) giode.Dimensions {
	var body []giode.Element
	switch {
	case h.busy:
		body = append(body, giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 14, Height: 14, Color: theme.Primary}), giode.Text("Making a code…", theme.Caption())))
	case h.done != "":
		body = append(body, giode.Text(h.done+" can now control this computer.", giode.Styles{Color: theme.Success}),
			giode.Text("Who sees which chats is under Settings → Remote access, and in each chat's share button.", theme.Caption()),
			giode.Box(giode.Styles{Width: -1}, h.again))
	case h.err != "":
		body = append(body, giode.Text(h.err, giode.Styles{Color: theme.Danger, FontSize: theme.Sizes.Small}),
			giode.Box(giode.Styles{Width: -1}, h.again))
	case h.code != "":
		left := time.Until(h.expires).Round(time.Second)
		kit.RequestFrameAt(gtx, time.Now().Add(time.Second))
		body = append(body,
			giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter},
				giode.Text(h.code, giode.Styles{Color: theme.Text, FontSize: theme.Sizes.Heading + 4,
					FontWeight: giode.FontWeightSemiBold, FontFamily: theme.CodeFont}),
				h.copy),
			giode.Text(fmt.Sprintf("On the other device, open GoCode's Remote page, choose “Pair with a computer” and type this code. "+
				"It works once, for %d:%02d more, on the same network.", int(left.Minutes()), int(left.Seconds())%60), theme.Caption()))
	}
	return screen(h.back, "Let a device control this computer", "", nil,
		giode.Stack(giode.Styles{Width: -1, Gap: 14, Padding: giode.SymmetricInset(16, 16)}, body...)).Layout(gtx)
}
