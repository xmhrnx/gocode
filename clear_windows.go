//go:build windows && giode_gio2 && !android && !ios

package main

import (
	"syscall"
	"unsafe"

	"github.com/xmhrnx/giode"
)

// Method slots of the Direct3D 11 interfaces used here.
const (
	viewGetDevice             = 3  // ID3D11DeviceChild::GetDevice
	deviceGetImmediateContext = 40 // ID3D11Device::GetImmediateContext
	contextClearTarget        = 50 // ID3D11DeviceContext::ClearRenderTargetView
	comRelease                = 2  // IUnknown::Release
)

// clearUnderlay clears each frame to transparent before the UI is drawn.
// Gio clears to opaque white, which covers the place Windows 11 draws the
// window buttons in when the content runs under the title bar: the
// system shows them only where the window is transparent.
func clearUnderlay() func(giode.GPUTarget) {
	return func(t giode.GPUTarget) {
		if t.API != giode.GPUDirect3D11 || t.Texture == 0 {
			return
		}
		var device, context uintptr
		syscall.SyscallN(method(t.Texture, viewGetDevice), t.Texture, uintptr(unsafe.Pointer(&device)))
		if device == 0 {
			return
		}
		defer syscall.SyscallN(method(device, comRelease), device)
		syscall.SyscallN(method(device, deviceGetImmediateContext), device, uintptr(unsafe.Pointer(&context)))
		if context == 0 {
			return
		}
		defer syscall.SyscallN(method(context, comRelease), context)
		var transparent [4]float32
		syscall.SyscallN(method(context, contextClearTarget), context, t.Texture, uintptr(unsafe.Pointer(&transparent)))
	}
}

// method returns the address of a COM object's method in slot i.
func method(object uintptr, i int) uintptr {
	vtable := *(*uintptr)(unsafe.Pointer(object))
	return *(*uintptr)(unsafe.Pointer(vtable + uintptr(i)*unsafe.Sizeof(uintptr(0))))
}
