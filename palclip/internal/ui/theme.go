package ui

import (
	"image"
	"image/color"

	"palclip/pkg/config"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// Palette holds all colors for the Maccy-inspired dark and light themes.
type Palette struct {
	WindowBg      color.NRGBA
	SurfaceBg     color.NRGBA
	SurfaceAltBg  color.NRGBA
	RowHoverBg    color.NRGBA
	RowSelectedBg color.NRGBA
	RowSelectedFg color.NRGBA
	Border        color.NRGBA
	Divider       color.NRGBA
	TextPrimary   color.NRGBA
	TextSecondary color.NRGBA
	TextMuted     color.NRGBA
	Accent        color.NRGBA
	PinColor      color.NRGBA
	SecretColor   color.NRGBA
	DangerColor   color.NRGBA
	BadgeBg       color.NRGBA
	BadgeSelected color.NRGBA
	ToastBg       color.NRGBA
	ToastFg       color.NRGBA
	Scrim         color.NRGBA
}

var DarkPalette = Palette{
	WindowBg:      color.NRGBA{R: 28, G: 29, B: 33, A: 255},
	SurfaceBg:     color.NRGBA{R: 38, G: 40, B: 46, A: 255},
	SurfaceAltBg:  color.NRGBA{R: 33, G: 35, B: 40, A: 255},
	RowHoverBg:    color.NRGBA{R: 48, G: 51, B: 59, A: 255},
	RowSelectedBg: color.NRGBA{R: 42, G: 108, B: 226, A: 255},
	RowSelectedFg: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	Border:        color.NRGBA{R: 62, G: 65, B: 74, A: 255},
	Divider:       color.NRGBA{R: 49, G: 52, B: 60, A: 255},
	TextPrimary:   color.NRGBA{R: 240, G: 242, B: 247, A: 255},
	TextSecondary: color.NRGBA{R: 170, G: 176, B: 190, A: 255},
	TextMuted:     color.NRGBA{R: 118, G: 124, B: 138, A: 255},
	Accent:        color.NRGBA{R: 76, G: 141, B: 255, A: 255},
	PinColor:      color.NRGBA{R: 245, G: 185, B: 66, A: 255},
	SecretColor:   color.NRGBA{R: 192, G: 132, B: 252, A: 255},
	DangerColor:   color.NRGBA{R: 248, G: 113, B: 113, A: 255},
	BadgeBg:       color.NRGBA{R: 50, G: 53, B: 62, A: 255},
	BadgeSelected: color.NRGBA{R: 255, G: 255, B: 255, A: 50},
	ToastBg:       color.NRGBA{R: 18, G: 20, B: 24, A: 242},
	ToastFg:       color.NRGBA{R: 245, G: 247, B: 250, A: 255},
	Scrim:         color.NRGBA{R: 0, G: 0, B: 0, A: 140},
}

var LightPalette = Palette{
	WindowBg:      color.NRGBA{R: 246, G: 247, B: 249, A: 255},
	SurfaceBg:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	SurfaceAltBg:  color.NRGBA{R: 239, G: 241, B: 245, A: 255},
	RowHoverBg:    color.NRGBA{R: 230, G: 234, B: 242, A: 255},
	RowSelectedBg: color.NRGBA{R: 37, G: 99, B: 235, A: 255},
	RowSelectedFg: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	Border:        color.NRGBA{R: 214, G: 218, B: 226, A: 255},
	Divider:       color.NRGBA{R: 226, G: 229, B: 236, A: 255},
	TextPrimary:   color.NRGBA{R: 24, G: 26, B: 32, A: 255},
	TextSecondary: color.NRGBA{R: 88, G: 95, B: 110, A: 255},
	TextMuted:     color.NRGBA{R: 138, G: 145, B: 160, A: 255},
	Accent:        color.NRGBA{R: 37, G: 99, B: 235, A: 255},
	PinColor:      color.NRGBA{R: 217, G: 119, B: 6, A: 255},
	SecretColor:   color.NRGBA{R: 147, G: 51, B: 234, A: 255},
	DangerColor:   color.NRGBA{R: 220, G: 38, B: 38, A: 255},
	BadgeBg:       color.NRGBA{R: 228, G: 232, B: 240, A: 255},
	BadgeSelected: color.NRGBA{R: 255, G: 255, B: 255, A: 65},
	ToastBg:       color.NRGBA{R: 30, G: 34, B: 42, A: 240},
	ToastFg:       color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	Scrim:         color.NRGBA{R: 15, G: 23, B: 42, A: 110},
}

func paletteForMode(mode config.ThemeMode) Palette {
	if mode == config.ThemeLight {
		return LightPalette
	}
	return DarkPalette
}

func newAppShaper() *text.Shaper {
	return text.NewShaper(text.WithCollection(gofont.Collection()))
}

func newMaterialThemeWithShaper(p Palette, shaper *text.Shaper) *material.Theme {
	if shaper == nil {
		shaper = newAppShaper()
	}
	th := material.NewTheme()
	th.Shaper = shaper
	th.TextSize = unit.Sp(13)
	th.Palette = material.Palette{
		Bg:         p.WindowBg,
		Fg:         p.TextPrimary,
		ContrastBg: p.Accent,
		ContrastFg: p.RowSelectedFg,
	}
	return th
}

func fillRect(gtx layout.Context, size image.Point, col color.NRGBA) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func fillRoundedRect(gtx layout.Context, size image.Point, radius unit.Dp, col color.NRGBA) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	r := gtx.Dp(radius)
	defer clip.UniformRRect(image.Rectangle{Max: size}, r).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func strokeRoundedRect(gtx layout.Context, size image.Point, radius unit.Dp, width float32, col color.NRGBA) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	r := gtx.Dp(radius)
	rr := clip.UniformRRect(image.Rectangle{Max: size}, r)
	defer clip.Stroke{Path: rr.Path(gtx.Ops), Width: width}.Op().Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func horizontalDivider(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	w := gtx.Constraints.Max.X
	h := gtx.Dp(1)
	if h < 1 {
		h = 1
	}
	fillRect(gtx, image.Pt(w, h), col)
	return layout.Dimensions{Size: image.Pt(w, h)}
}
