//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"gioui.org/app"
	"gioui.org/op"
)

const windowCornerRadiusDp = 12

var (
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttr    = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	dwmwaWindowCornerPreference = 33
	dwmwcpRound                 = 2
)

type platformSurface struct{}

func platformWindowOptions() []app.Option { return nil }

func newPlatformSurface(_ *app.Window) *platformSurface {
	return &platformSurface{}
}

func (p *platformSurface) handleClosing() {}

func (p *platformSurface) release() {}

func (p *platformSurface) handleViewEvent(ev app.ViewEvent) {
	wEv, ok := ev.(app.Win32ViewEvent)
	if !ok || !wEv.Valid() {
		return
	}
	pref := uint32(dwmwcpRound)
	_, _, _ = procDwmSetWindowAttr.Call(
		wEv.HWND,
		dwmwaWindowCornerPreference,
		uintptr(unsafe.Pointer(&pref)),
		unsafe.Sizeof(pref),
	)
}

func (p *platformSurface) render(e app.FrameEvent, ops *op.Ops) {
	e.Frame(ops)
}
