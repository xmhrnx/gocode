package remoteui

import (
	"context"
	"errors"
	"time"

	"github.com/xmhrnx/giode/v2"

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
