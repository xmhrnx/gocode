package computer

import (
	"context"
	"fmt"
	"image"
	"strconv"
	"unicode/utf16"
	"unsafe"

	"github.com/xmhrnx/giode/v2"
	"golang.org/x/sys/windows"
)

var (
	user32    = windows.NewLazySystemDLL("user32.dll")
	setCursor = user32.NewProc("SetCursorPos")
	sendInput = user32.NewProc("SendInput")
)

type winMouseInput struct {
	x, y              int32
	data, flags, time uint32
	extra             uintptr
}
type winInput struct {
	kind  uint32
	mouse winMouseInput
}
type winKeyInput struct {
	key, scan   uint16
	flags, time uint32
	extra       uintptr
}

type winDevice struct{}

func supported() bool                           { return true }
func openInput(*giode.App) (inputDevice, error) { return winDevice{}, nil }
func (winDevice) close()                        {}

func sendWindows(events []winInput) error {
	n, _, err := sendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(events[0]))
	if int(n) != len(events) {
		return fmt.Errorf("Windows accepted %d of %d input events: %v", n, len(events), err)
	}
	return nil
}

func (winDevice) move(p image.Point) error {
	ok, _, err := setCursor.Call(uintptr(p.X), uintptr(p.Y))
	if ok == 0 {
		return fmt.Errorf("Windows could not move the cursor: %v", err)
	}
	return nil
}

func (winDevice) button(number int, down bool, _ int) error {
	flags := [4]uint32{0, 0x0002, 0x0020, 0x0008}[number]
	if !down {
		flags <<= 1
	}
	return sendWindows([]winInput{{mouse: winMouseInput{flags: flags}}})
}

func (winDevice) scroll(dx, dy int) error {
	var events []winInput
	if dy != 0 {
		events = append(events, winInput{mouse: winMouseInput{flags: 0x0800, data: uint32(int32(-120 * dy))}})
	}
	if dx != 0 {
		events = append(events, winInput{mouse: winMouseInput{flags: 0x1000, data: uint32(int32(120 * dx))}})
	}
	if len(events) == 0 {
		return nil
	}
	return sendWindows(events)
}

var winKeys = map[string]uint16{
	"ctrl": 0x11, "shift": 0x10, "alt": 0x12, "meta": 0x5b, "enter": 0x0d,
	"escape": 0x1b, "tab": 0x09, "space": 0x20, "backspace": 0x08, "delete": 0x2e,
	"home": 0x24, "end": 0x23, "pageup": 0x21, "pagedown": 0x22,
	"arrowleft": 0x25, "arrowup": 0x26, "arrowright": 0x27, "arrowdown": 0x28,
}

func windowsKey(key, scan uint16, flags uint32) winInput {
	event := winInput{kind: 1}
	*(*winKeyInput)(unsafe.Pointer(&event.mouse)) = winKeyInput{key: key, scan: scan, flags: flags}
	return event
}

func (winDevice) key(keys []string) error {
	var events, release []winInput
	for _, key := range keys {
		code := winKeys[key]
		switch {
		case code != 0:
		case len(key) == 1:
			code = uint16(key[0])
			if code >= 'a' && code <= 'z' {
				code -= 'a' - 'A'
			}
		default:
			n, _ := strconv.Atoi(key[1:])
			code = uint16(0x6f + n)
		}
		var flags uint32
		if code >= 0x21 && code <= 0x28 || code == 0x2e || code == 0x5b {
			flags = 1 // KEYEVENTF_EXTENDEDKEY
		}
		events = append(events, windowsKey(code, 0, flags))
		release = append(release, windowsKey(code, 0, flags|2))
	}
	for i := len(release) - 1; i >= 0; i-- {
		events = append(events, release[i])
	}
	return sendWindows(events)
}

func (winDevice) text(ctx context.Context, text string) error {
	var events []winInput
	for _, unit := range utf16.Encode([]rune(text)) {
		events = append(events, windowsKey(0, unit, 4), windowsKey(0, unit, 6))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendWindows(events)
}
