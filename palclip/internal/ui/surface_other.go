//go:build !windows && (!linux || android)

package ui

import (
	"gioui.org/app"
	"gioui.org/op"
)

const windowCornerRadiusDp = 12

type platformSurface struct{}

func platformWindowOptions() []app.Option { return nil }

func newPlatformSurface(_ *app.Window) *platformSurface {
	return &platformSurface{}
}

func (p *platformSurface) handleClosing() {}

func (p *platformSurface) release() {}

func (p *platformSurface) handleViewEvent(_ app.ViewEvent) {}

func (p *platformSurface) render(e app.FrameEvent, ops *op.Ops) {
	e.Frame(ops)
}
