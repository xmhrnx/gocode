package settingsview

import (
	"context"
	"errors"

	"time"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/remote/host"
	"gocode/ui/core"
)

// pairingControl starts pairing and shows the code while a phone may
// use it.
type pairingControl struct {
	services *core.Services
	start    *giode.ButtonElement
	cancel   *giode.ButtonElement
	copy     giode.Element
	// code is shown while pairing; busy while the code is being made.
	code    string
	expires time.Time
	busy    bool
	stop    context.CancelFunc
}

// pairingWindow mirrors how long the host accepts a code.
const pairingWindow = 10 * time.Minute

func (p *pairingControl) begin() {
	h := p.services.Phone
	if h == nil || p.busy {
		return
	}
	if !p.services.Settings.Phone.Enabled {
		p.services.Error("Turn on “Let other devices connect” first.")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.busy, p.stop = true, cancel
	app := p.services.App
	go func() {
		code, result, err := h.Pair(ctx, "")
		app.Post(func() {
			p.busy = false
			if err != nil {
				p.services.Error("Couldn't start pairing: " + err.Error())
				return
			}
			p.code, p.expires = code, time.Now().Add(pairingWindow)
		})
		if err != nil {
			return
		}
		r := <-result
		app.Post(func() { p.finish(r) })
	}()
}

func (p *pairingControl) finish(r host.PairResult) {
	p.code = ""
	switch {
	case r.Err == nil:
		p.services.Info("Paired " + r.Device + ".")
	case errors.Is(r.Err, context.Canceled):
	default:
		p.services.Error("Pairing didn't finish: " + r.Err.Error())
	}
}

func (p *pairingControl) end() {
	if p.services.Phone != nil {
		p.services.Phone.CancelPairing()
	}
	if p.stop != nil {
		p.stop()
	}
	p.code = ""
}
