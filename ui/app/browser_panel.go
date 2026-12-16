package app

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/ui/components/webview"

	"gocode/internal/browser"
	"gocode/ui/components"
	"gocode/ui/core"
)

// browserPanel is UI-thread state. The engine is mounted while the panel is open.
type browserPanel struct {
	services *core.Services
	slide    *giode.TransitionElement
	engine   webview.Controller
	address  *giode.InputElement
	back     *components.IconButton
	forward  *components.IconButton
	external *components.IconButton
	close    *components.IconButton

	source, current string
	browserID       int
	waiting         bool
	loadError       string
}

// showFromTool dispatches a navigation from the agent's goroutine.
func (p *browserPanel) showFromTool(ctx context.Context, address string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return p.services.App.RunOnUI(ctx, func() {
		if ctx.Err() == nil {
			p.visit(address)
		}
	})
}

// evaluate waits for the visible page to mount and finish navigation, then
// hands the command to the native browser without blocking the UI goroutine.
func (p *browserPanel) evaluate(ctx context.Context, script string) (string, error) {
	type reply struct {
		text string
		err  error
	}
	result := make(chan reply, 1)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		var pending bool
		err := p.services.App.RunOnUI(ctx, func() {
			if ctx.Err() != nil {
				return
			}
			switch {
			case !p.slide.Visible() || p.source == "":
				result <- reply{err: errors.New("open a page in the browser panel first")}
			case p.loadError != "":
				result <- reply{err: errors.New(p.loadError)}
			case p.waiting || p.slide.Animating():
				pending = true
			default:
				err := p.engine.Evaluate(script, func(text string, err error) { result <- reply{text, err} })
				if err != nil {
					result <- reply{err: err}
				}
			}
		})
		if err != nil {
			return "", err
		}
		if !pending {
			select {
			case response := <-result:
				return response.text, response.err
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return "", errors.New("the browser page did not finish loading before the timeout")
		}
	}
}

func (p *browserPanel) visit(address string) {
	if p.slide.Visible() && p.source == address && p.current == address && p.loadError == "" {
		return
	}
	if p.source == address && (p.current != address || p.loadError != "") {
		// Giode preserves the native page when the source is unchanged.
		// Recreate it to navigate back to that source explicitly.
		p.browserID++
	}
	p.source = address
	p.navigated(address)
	p.slide.Show()
}

func (p *browserPanel) navigated(address string) {
	if !browser.PageURL(address) {
		return
	}
	p.current = address
	p.address.SetText(address)
	p.waiting, p.loadError = true, ""
}

func (p *browserPanel) loaded(address string) {
	p.navigated(address)
	p.waiting = false
}

func (p *browserPanel) failed(err error) {
	p.waiting, p.loadError = false, err.Error()
}

func (p *browserPanel) toggle() {
	if p.slide.Visible() {
		p.hide()
		return
	}
	p.slide.Show()
	if p.source == "" {
		p.address.Focus()
	}
}

func (p *browserPanel) hide() {
	p.slide.Hide()
	p.source = p.current
	p.waiting, p.loadError = p.current != "", ""
}

func (p *browserPanel) submit(value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	if !browser.PageURL(value) {
		if strings.Contains(value, "://") {
			p.services.Error("Enter an HTTP or HTTPS address without credentials.")
			return
		}
		value = browser.SearchURL(value)
	}
	p.visit(value)
}

func (p *browserPanel) browserKey() string { return "research-browser-" + strconv.Itoa(p.browserID) }

func (p *browserPanel) openExternal() {
	address := p.current
	if !browser.PageURL(address) {
		return
	}
	go func() {
		if err := open.URL(context.Background(), p.services.App, address); err != nil {
			p.services.Error("Couldn't open the default browser: " + err.Error())
		}
	}()
}

func (p *browserPanel) history(step func() error) {
	if err := step(); err != nil {
		p.services.Error("Couldn't navigate the browser: " + err.Error())
	}
}
