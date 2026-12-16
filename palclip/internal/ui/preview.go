package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"time"
	"unicode/utf8"

	"palclip/pkg/clipm"
	"palclip/pkg/util"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type previewModalState struct {
	open         bool
	hash         string
	revealed     bool
	loadedHash   string
	loadedReveal bool
	textEditor   widget.Editor
	imgOp        paint.ImageOp
	hasImg       bool

	scrimClick  widget.Clickable
	closeBtn    widget.Clickable
	copyBtn     widget.Clickable
	pinBtn      widget.Clickable
	revealBtn   widget.Clickable
	secretBtn   widget.Clickable
	deleteBtn   widget.Clickable
	contentList widget.List
}

func (p *previewModalState) show(clip clipm.ClipInfo) {
	p.open = true
	p.hash = clip.Hash
	p.revealed = false
	p.loadedHash = ""
	p.hasImg = false
	p.contentList.Axis = layout.Vertical
	p.textEditor.ReadOnly = true
	p.textEditor.SingleLine = false
}

func (p *previewModalState) close() {
	p.open = false
	p.hash = ""
	p.revealed = false
	p.loadedHash = ""
	p.hasImg = false
}

func (p *previewModalState) syncClip(clip clipm.ClipInfo) {
	if p.loadedHash == clip.Hash && p.loadedReveal == p.revealed {
		return
	}
	p.loadedHash = clip.Hash
	p.loadedReveal = p.revealed

	if clip.IsSecret && !p.revealed {
		p.textEditor.SetText("••••••••  (Secret item hidden — click Reveal to inspect)")
		p.hasImg = false
		return
	}

	if clip.EffectiveKind() == clipm.KindImage && len(clip.ImagePNG) > 0 {
		if img, err := png.Decode(bytes.NewReader(clip.ImagePNG)); err == nil {
			p.imgOp = paint.NewImageOp(img)
			p.imgOp.Filter = paint.FilterLinear
			p.hasImg = true
			return
		}
	}
	p.hasImg = false
	p.textEditor.SetText(clip.Content)
}

func (v *windowView) layoutPreviewModal(gtx layout.Context, th *material.Theme, pal Palette) layout.Dimensions {
	if !v.preview.open {
		return layout.Dimensions{}
	}

	clip, err := v.app.clipMgr.Read(v.preview.hash)
	if err != nil || clip == nil {
		v.preview.close()
		return layout.Dimensions{}
	}
	v.preview.syncClip(*clip)

	if v.preview.closeBtn.Clicked(gtx) || v.preview.scrimClick.Clicked(gtx) {
		v.preview.close()
		v.needFocusSearch = true
		return layout.Dimensions{}
	}
	if v.preview.copyBtn.Clicked(gtx) {
		allowSecret := !clip.IsSecret || v.preview.revealed
		if v.app.CopyClip(*clip, allowSecret) {
			v.preview.close()
			v.needFocusSearch = true
		}
	}
	if v.preview.pinBtn.Clicked(gtx) {
		v.app.TogglePin(clip.Hash)
	}
	if v.preview.revealBtn.Clicked(gtx) {
		v.preview.revealed = !v.preview.revealed
	}
	if v.preview.secretBtn.Clicked(gtx) {
		v.app.ToggleSecret(clip.Hash)
		v.preview.revealed = false
	}
	if v.preview.deleteBtn.Clicked(gtx) {
		v.app.DeleteClip(clip.Hash)
		v.preview.close()
		v.needFocusSearch = true
		return layout.Dimensions{}
	}

	// Backdrop scrim.
	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return v.preview.scrimClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fillRect(gtx, gtx.Constraints.Max, pal.Scrim)
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			maxW := gtx.Constraints.Max.X - gtx.Dp(32)
			maxH := gtx.Constraints.Max.Y - gtx.Dp(48)
			if maxW < gtx.Dp(260) {
				maxW = gtx.Constraints.Max.X
			}
			if maxH < gtx.Dp(240) {
				maxH = gtx.Constraints.Max.Y
			}
			cardGtx := gtx
			cardGtx.Constraints = layout.Exact(image.Pt(maxW, maxH))

			return layout.Stack{}.Layout(cardGtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					fillRoundedRect(gtx, gtx.Constraints.Max, unit.Dp(10), pal.SurfaceBg)
					strokeRoundedRect(gtx, gtx.Constraints.Max, unit.Dp(10), 1, pal.Border)
					return layout.Dimensions{Size: gtx.Constraints.Max}
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return v.layoutPreviewHeader(gtx, th, pal, *clip)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return horizontalDivider(gtx, pal.Divider)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return v.layoutPreviewBody(gtx, th, pal, *clip)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return horizontalDivider(gtx, pal.Divider)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return v.layoutPreviewFooter(gtx, th, pal, *clip)
							}),
						)
					})
				}),
			)
		}),
	)
}

func (v *windowView) layoutPreviewHeader(gtx layout.Context, th *material.Theme, pal Palette, clip clipm.ClipInfo) layout.Dimensions {
	meta := buildClipMeta(clip)
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, unit.Sp(14), "Clipboard Preview")
					lbl.Font.Weight = font.SemiBold
					lbl.Color = pal.TextPrimary
					return lbl.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, unit.Sp(11), meta)
					lbl.Color = pal.TextSecondary
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutIconPillButton(gtx, &v.preview.closeBtn, v.app.icons.Clear, pal.TextSecondary, pal.SurfaceAltBg, unit.Dp(28))
		}),
	)
}

func (v *windowView) layoutPreviewBody(gtx layout.Context, th *material.Theme, pal Palette, clip clipm.ClipInfo) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(8), pal.WindowBg)
			strokeRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(8), 1, pal.Divider)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if v.preview.hasImg {
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return widget.Image{
							Src:      v.preview.imgOp,
							Fit:      widget.Contain,
							Position: layout.Center,
						}.Layout(gtx)
					})
				}
				return material.List(th, &v.preview.contentList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
					ed := material.Editor(th, &v.preview.textEditor, "")
					ed.TextSize = unit.Sp(12.5)
					ed.Color = pal.TextPrimary
					ed.SelectionColor = pal.RowSelectedBg
					if clip.IsSecret && !v.preview.revealed {
						ed.Color = pal.SecretColor
					} else if util.ClassifyContent(clip.Content) == util.CategoryCode {
						ed.Font.Typeface = "Go Mono"
					}
					return ed.Layout(gtx)
				})
			})
		}),
	)
}

func (v *windowView) layoutPreviewFooter(gtx layout.Context, th *material.Theme, pal Palette, clip clipm.ClipInfo) layout.Dimensions {
	pinLabel := "Pin"
	pinColor := pal.TextPrimary
	if clip.IsPinned {
		pinLabel = "Unpin"
		pinColor = pal.PinColor
	}
	secretLabel := "Mark Secret"
	if clip.IsSecret {
		secretLabel = "Unmask"
	}

	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutTextButton(gtx, th, &v.preview.copyBtn, "Copy", pal.RowSelectedFg, pal.Accent)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutTextButton(gtx, th, &v.preview.pinBtn, pinLabel, pinColor, pal.SurfaceAltBg)
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !clip.IsSecret {
				return layout.Dimensions{}
			}
			lbl := "Reveal"
			if v.preview.revealed {
				lbl = "Hide"
			}
			return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layoutTextButton(gtx, th, &v.preview.revealBtn, lbl, pal.SecretColor, pal.SurfaceAltBg)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutTextButton(gtx, th, &v.preview.secretBtn, secretLabel, pal.TextSecondary, pal.SurfaceAltBg)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layoutTextButton(gtx, th, &v.preview.deleteBtn, "Delete", pal.DangerColor, pal.SurfaceAltBg)
		}),
	)
}

func buildClipMeta(clip clipm.ClipInfo) string {
	ts := time.UnixMilli(clip.Timestamp).Format("Jan 2, 15:04:05")
	if clip.EffectiveKind() == clipm.KindImage {
		return fmt.Sprintf("Image • %s • %s", util.FormatBytes(len(clip.ImagePNG)), ts)
	}
	if clip.IsSecret {
		return fmt.Sprintf("Secret item • %s", ts)
	}
	chars := utf8.RuneCountInString(clip.Content)
	return fmt.Sprintf("%d chars • %s • %s", chars, util.FormatBytes(len(clip.Content)), ts)
}
