//go:build darwin && !ios && cgo

package computer

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>

static int desktopTrusted(void) {
    const void *keys[] = { kAXTrustedCheckOptionPrompt };
    const void *values[] = { kCFBooleanTrue };
    CFDictionaryRef options = CFDictionaryCreate(NULL, keys, values, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    int trusted = AXIsProcessTrustedWithOptions(options);
    CFRelease(options);
    return trusted;
}

static int postEvent(CGEventRef event) {
    if (!event) return 0;
    CGEventPost(kCGHIDEventTap, event);
    CFRelease(event);
    return 1;
}

static CGPoint mousePosition(void) {
    CGEventRef cursor = CGEventCreate(NULL);
    if (!cursor) return CGPointZero;
    CGPoint p = CGEventGetLocation(cursor);
    CFRelease(cursor);
    return p;
}

static int desktopMove(int x, int y, int dragging) {
    return postEvent(CGEventCreateMouseEvent(NULL,
        dragging ? kCGEventLeftMouseDragged : kCGEventMouseMoved,
        CGPointMake(x, y), kCGMouseButtonLeft));
}

static int desktopButton(int button, int down, int count) {
    CGEventType kind = button == 1 ? (down ? kCGEventLeftMouseDown : kCGEventLeftMouseUp) :
                       button == 3 ? (down ? kCGEventRightMouseDown : kCGEventRightMouseUp) :
                       (down ? kCGEventOtherMouseDown : kCGEventOtherMouseUp);
    CGMouseButton b = button == 1 ? kCGMouseButtonLeft : button == 3 ? kCGMouseButtonRight : kCGMouseButtonCenter;
    CGEventRef event = CGEventCreateMouseEvent(NULL, kind, mousePosition(), b);
    if (event) CGEventSetIntegerValueField(event, kCGMouseEventClickState, count);
    return postEvent(event);
}

static int desktopScroll(int dx, int dy) {
    return postEvent(CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitLine, 2, -dy, -dx));
}

static int desktopKey(unsigned short code, unsigned long long flags) {
    CGEventRef down = CGEventCreateKeyboardEvent(NULL, code, true);
    if (down) CGEventSetFlags(down, flags);
    if (!postEvent(down)) return 0;
    CGEventRef up = CGEventCreateKeyboardEvent(NULL, code, false);
    if (up) CGEventSetFlags(up, flags);
    return postEvent(up);
}

static int desktopText(const UniChar *text, unsigned long len) {
    CGEventRef down = CGEventCreateKeyboardEvent(NULL, 0, true);
    if (down) CGEventKeyboardSetUnicodeString(down, len, text);
    if (!postEvent(down)) return 0;
    return postEvent(CGEventCreateKeyboardEvent(NULL, 0, false));
}
*/
import "C"

import (
	"context"
	"errors"
	"image"
	"unicode/utf16"
	"unsafe"

	"github.com/xmhrnx/giode/v2"
)

type macDevice struct{ dragging C.int }

func supported() bool { return true }

func openInput(*giode.App) (inputDevice, error) {
	if C.desktopTrusted() == 0 {
		return nil, errors.New("allow GoCode in System Settings → Privacy & Security → Accessibility")
	}
	return &macDevice{}, nil
}

func (*macDevice) close() {}

func macEvent(ok C.int) error {
	if ok == 0 {
		return errors.New("macOS could not create an input event")
	}
	return nil
}

func (d *macDevice) move(p image.Point) error {
	return macEvent(C.desktopMove(C.int(p.X), C.int(p.Y), d.dragging))
}

func (d *macDevice) button(number int, down bool, count int) error {
	var pressed C.int
	if down {
		pressed = 1
	}
	if number == 1 {
		d.dragging = pressed
	}
	return macEvent(C.desktopButton(C.int(number), pressed, C.int(count)))
}

func (*macDevice) scroll(dx, dy int) error { return macEvent(C.desktopScroll(C.int(dx), C.int(dy))) }

var macKeys = map[string]uint16{
	"a": 0, "b": 11, "c": 8, "d": 2, "e": 14, "f": 3, "g": 5, "h": 4,
	"i": 34, "j": 38, "k": 40, "l": 37, "m": 46, "n": 45, "o": 31, "p": 35,
	"q": 12, "r": 15, "s": 1, "t": 17, "u": 32, "v": 9, "w": 13, "x": 7, "y": 16, "z": 6,
	"0": 29, "1": 18, "2": 19, "3": 20, "4": 21, "5": 23, "6": 22, "7": 26, "8": 28, "9": 25,
	"f1": 122, "f2": 120, "f3": 99, "f4": 118, "f5": 96, "f6": 97,
	"f7": 98, "f8": 100, "f9": 101, "f10": 109, "f11": 103, "f12": 111,
	"ctrl": 59, "shift": 56, "alt": 58, "meta": 55, "enter": 36,
	"escape": 53, "tab": 48, "space": 49, "backspace": 51, "delete": 117,
	"home": 115, "end": 119, "pageup": 116, "pagedown": 121,
	"arrowleft": 123, "arrowright": 124, "arrowup": 126, "arrowdown": 125,
}

var macModifiers = map[string]C.ulonglong{
	"ctrl": C.kCGEventFlagMaskControl, "shift": C.kCGEventFlagMaskShift,
	"alt": C.kCGEventFlagMaskAlternate, "meta": C.kCGEventFlagMaskCommand,
}

func (*macDevice) key(keys []string) error {
	var flags C.ulonglong
	for _, key := range keys[:len(keys)-1] {
		flags |= macModifiers[key]
	}
	return macEvent(C.desktopKey(C.ushort(macKeys[keys[len(keys)-1]]), flags))
}

func (*macDevice) text(ctx context.Context, text string) error {
	for _, r := range text {
		if err := ctx.Err(); err != nil {
			return err
		}
		units := utf16.Encode([]rune{r})
		if err := macEvent(C.desktopText((*C.UniChar)(unsafe.Pointer(&units[0])), C.ulong(len(units)))); err != nil {
			return err
		}
	}
	return nil
}
