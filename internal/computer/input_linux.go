//go:build linux && !android

package computer

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
	"github.com/xmhrnx/giode/v2"
)

type xInput struct {
	conn *xgb.Conn
	root xproto.Window
	app  *giode.App
}

func supported() bool { return os.Getenv("DISPLAY") != "" }

func openInput(app *giode.App) (inputDevice, error) {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	if err := xtest.Init(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("X11 input requires XTEST: %w", err)
	}
	return &xInput{conn: conn, root: xproto.Setup(conn).DefaultScreen(conn).Root, app: app}, nil
}

func (x *xInput) close() { x.conn.Close() }

func (x *xInput) event(kind, detail byte, p image.Point) error {
	return xtest.FakeInputChecked(x.conn, kind, detail, xproto.TimeCurrentTime, x.root, int16(p.X), int16(p.Y), 0).Check()
}

func (x *xInput) move(p image.Point) error { return x.event(xproto.MotionNotify, 0, p) }

func (x *xInput) button(number int, down bool, _ int) error {
	kind := byte(xproto.ButtonRelease)
	if down {
		kind = xproto.ButtonPress
	}
	return x.event(kind, byte(number), image.Point{})
}

func (x *xInput) scroll(dx, dy int) error {
	for _, wheel := range []struct{ steps, negative, positive int }{{dy, 4, 5}, {dx, 6, 7}} {
		number, steps := wheel.positive, wheel.steps
		if steps < 0 {
			number, steps = wheel.negative, -steps
		}
		for range steps {
			if err := x.button(number, true, 1); err != nil {
				return err
			}
			if err := x.button(number, false, 1); err != nil {
				return err
			}
		}
	}
	return nil
}

var xSymbols = map[string]xproto.Keysym{
	"ctrl": 0xffe3, "shift": 0xffe1, "alt": 0xffe9, "meta": 0xffeb, "enter": 0xff0d,
	"escape": 0xff1b, "tab": 0xff09, "space": ' ', "backspace": 0xff08, "delete": 0xffff,
	"home": 0xff50, "end": 0xff57, "pageup": 0xff55, "pagedown": 0xff56,
	"arrowleft": 0xff51, "arrowup": 0xff52, "arrowright": 0xff53, "arrowdown": 0xff54,
}

func (x *xInput) key(keys []string) (err error) {
	setup := xproto.Setup(x.conn)
	first := setup.MinKeycode
	count := int(setup.MaxKeycode-first) + 1
	mapping, err := xproto.GetKeyboardMapping(x.conn, first, byte(count)).Reply()
	if err != nil {
		return err
	}
	var codes []byte
	width := int(mapping.KeysymsPerKeycode)
	for _, key := range keys {
		symbol := xSymbols[key]
		switch {
		case symbol != 0:
		case len(key) == 1:
			symbol = xproto.Keysym(key[0])
		default:
			n, _ := strconv.Atoi(key[1:])
			symbol = xproto.Keysym(0xffbd + n)
		}
		found := false
		for i := range count {
			if slices.Contains(mapping.Keysyms[i*width:(i+1)*width], symbol) {
				codes = append(codes, byte(first)+byte(i))
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("key %q is missing from the X11 keyboard layout", key)
		}
	}
	var pressed []byte
	defer func() {
		for i := len(pressed) - 1; i >= 0; i-- {
			err = errors.Join(err, x.event(xproto.KeyRelease, pressed[i], image.Point{}))
		}
	}()
	for _, code := range codes {
		if err := x.event(xproto.KeyPress, code, image.Point{}); err != nil {
			return err
		}
		pressed = append(pressed, code)
	}
	return nil
}

func (x *xInput) text(ctx context.Context, text string) error {
	// The application owns the X11 selection. Wait for the clipboard
	// round trip so the paste cannot pick up the previous contents.
	ready := make(chan string, 1)
	x.app.SetClipboard(text)
	x.app.ReadClipboard(func(value string) { ready <- value })
	select {
	case value := <-ready:
		if value != text {
			return errors.New("X11 clipboard did not accept the text")
		}
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := x.key([]string{"ctrl", "v"}); err != nil {
		return err
	}
	// The target requests the clipboard asynchronously. Give it a chance
	// to receive the text before a subsequent tool call changes focus.
	settle := time.NewTimer(120 * time.Millisecond)
	defer settle.Stop()
	select {
	case <-settle.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
