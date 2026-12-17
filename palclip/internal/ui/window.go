package ui

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"strings"

	"palclip/pkg/clipm"
	"palclip/pkg/config"
	"palclip/pkg/util"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type rowWidget struct {
	mainBtn    widget.Clickable
	pinBtn     widget.Clickable
	previewBtn widget.Clickable
	secretBtn  widget.Clickable
	deleteBtn  widget.Clickable
}

type windowView struct {
	app *App
	win *app.Window

	shaper          *text.Shaper
	searchEditor    widget.Editor
	clearSearchBtn  widget.Clickable
	list            widget.List
	rows            []rowWidget
	needFocusSearch bool
	pendingScroll   int

	pauseBtn    widget.Clickable
	clearBtn    widget.Clickable
	settingsBtn widget.Clickable
	quitBtn     widget.Clickable

	preview  previewModalState
	settings settingsModalState
}

func (a *App) runWindow(seq uint64) {
	w := newWindowInstance()
	surf := newPlatformSurface(w)
	defer surf.release()

	a.mu.Lock()
	a.activeWin = w
	initialQuery := a.searchQuery
	a.mu.Unlock()

	w.Perform(system.ActionCenter | system.ActionRaise)

	view := &windowView{
		app:             a,
		win:             w,
		shaper:          newAppShaper(),
		needFocusSearch: true,
		pendingScroll:   -1,
	}
	view.searchEditor.SingleLine = true
	view.searchEditor.Submit = true
	view.searchEditor.SetText(initialQuery)
	view.list.Axis = layout.Vertical

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.ViewEvent:
			surf.handleViewEvent(e)
		case *app.ClosingEvent:
			surf.handleClosing()
		case app.DestroyEvent:
			a.mu.Lock()
			if a.activeWin == w && a.winSeq == seq {
				a.activeWin = nil
			}
			a.mu.Unlock()
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			view.layout(gtx)
			surf.render(e, gtx.Ops)
		}
	}
}

func (v *windowView) ensureRows(n int) {
	for len(v.rows) < n {
		v.rows = append(v.rows, rowWidget{})
	}
}

func (v *windowView) layout(gtx layout.Context) layout.Dimensions {
	cfg := v.app.getSettings()
	pal := paletteForMode(cfg.Theme)
	th := newMaterialThemeWithShaper(pal, v.shaper)

	// Handle global keyboard shortcuts BEFORE child editors consume Up/Down/Return/Escape.
	v.handleKeyboard(gtx)

	if v.needFocusSearch && !v.preview.open && !v.settings.open {
		gtx.Execute(key.FocusCmd{Tag: &v.searchEditor})
		v.needFocusSearch = false
	}

	// Process search editor text changes.
	for {
		ev, ok := v.searchEditor.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			v.app.SetSearchQuery(v.searchEditor.Text())
			v.list.ScrollTo(0)
		}
	}

	if v.clearSearchBtn.Clicked(gtx) {
		v.searchEditor.SetText("")
		v.app.SetSearchQuery("")
		v.needFocusSearch = true
	}

	// Snapshot current state safely for this frame.
	v.app.mu.RLock()
	entries := make([]displayEntry, len(v.app.displayEntries))
	copy(entries, v.app.displayEntries)
	filtered := make([]clipm.ClipInfo, len(v.app.filteredData))
	copy(filtered, v.app.filteredData)
	totalCount := len(v.app.clipData)
	selectedIdx := v.app.selectedIdx
	v.app.mu.RUnlock()

	v.ensureRows(len(entries))

	// Scroll list to keep keyboard selection in view.
	if v.pendingScroll >= 0 && v.pendingScroll < len(entries) {
		pos := v.list.Position
		if v.pendingScroll <= 1 {
			v.list.ScrollTo(0)
		} else if pos.Count > 0 {
			if v.pendingScroll < pos.First {
				v.list.ScrollTo(v.pendingScroll)
			} else if v.pendingScroll >= pos.First+pos.Count-1 {
				target := v.pendingScroll - pos.Count + 2
				if target < 0 {
					target = 0
				}
				v.list.ScrollTo(target)
			}
		} else {
			v.list.ScrollTo(v.pendingScroll)
		}
		v.pendingScroll = -1
	}

	// Clip the root surface to rounded corners and frame with a subtle border.
	defer clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Max}, gtx.Dp(windowCornerRadiusDp)).Push(gtx.Ops).Pop()
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillRect(gtx, gtx.Constraints.Max, pal.WindowBg)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return v.layoutSearchHeader(gtx, th, pal, cfg, len(filtered), totalCount)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return horizontalDivider(gtx, pal.Divider)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(entries) == 0 {
						return v.layoutEmptyState(gtx, th, pal, totalCount)
					}
					return v.layoutClipList(gtx, th, pal, cfg, entries, filtered, selectedIdx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !cfg.ShowPreviewStrip || selectedIdx < 0 || selectedIdx >= len(filtered) {
						return layout.Dimensions{}
					}
					return v.layoutPreviewStrip(gtx, th, pal, filtered[selectedIdx])
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return horizontalDivider(gtx, pal.Divider)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return v.layoutFooter(gtx, th, pal, cfg)
				}),
			)
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToastOverlay(gtx, th, pal)
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if v.preview.open {
				return v.layoutPreviewModal(gtx, th, pal)
			}
			if v.settings.open {
				return v.layoutSettingsModal(gtx, th, pal)
			}
			return layout.Dimensions{}
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			strokeRoundedRect(gtx, gtx.Constraints.Max, unit.Dp(windowCornerRadiusDp), 1.5, pal.Border)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
	)
}

func (v *windowView) handleKeyboard(gtx layout.Context) {
	queryEmpty := v.searchEditor.Text() == ""
	modalOpen := v.preview.open || v.settings.open

	filters := []event.Filter{
		key.Filter{Name: key.NameEscape},
		key.Filter{Name: key.NameReturn, Optional: key.ModShift},
		key.Filter{Name: key.NameEnter, Optional: key.ModShift},
		key.Filter{Name: key.NameUpArrow},
		key.Filter{Name: key.NameDownArrow},
		key.Filter{Name: key.NamePageUp},
		key.Filter{Name: key.NamePageDown},
		key.Filter{Name: "P", Required: key.ModCtrl},
		key.Filter{Name: "P", Required: key.ModAlt},
		key.Filter{Name: "S", Required: key.ModCtrl},
		key.Filter{Name: "S", Required: key.ModAlt},
		key.Filter{Name: "O", Required: key.ModCtrl},
		key.Filter{Name: "V", Required: key.ModAlt},
		key.Filter{Name: ",", Required: key.ModCtrl},
		key.Filter{Name: ",", Required: key.ModAlt},
		key.Filter{Name: key.NameDeleteBackward, Required: key.ModCtrl},
		key.Filter{Name: key.NameDeleteBackward, Required: key.ModAlt},
		key.Filter{Name: key.NameDeleteForward},
		key.Filter{Name: "Q", Required: key.ModCtrl},
	}

	if !modalOpen && queryEmpty {
		filters = append(filters, key.Filter{Name: key.NameSpace})
	}
	for d := '1'; d <= '9'; d++ {
		name := key.Name(d)
		filters = append(filters,
			key.Filter{Name: name, Required: key.ModCtrl},
			key.Filter{Name: name, Required: key.ModAlt},
		)
		if runtime.GOOS == "darwin" {
			filters = append(filters, key.Filter{Name: name, Required: key.ModCommand})
		}
	}

	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		ke, isKey := ev.(key.Event)
		if !isKey || ke.State != key.Press {
			continue
		}

		if ke.Name == "Q" && ke.Modifiers.Contain(key.ModCtrl) {
			v.app.Quit()
			return
		}

		if ke.Name == key.NameEscape {
			if v.preview.open {
				v.preview.close()
				v.needFocusSearch = true
				continue
			}
			if v.settings.open {
				v.settings.close()
				v.needFocusSearch = true
				continue
			}
			if v.searchEditor.Text() != "" {
				v.searchEditor.SetText("")
				v.app.SetSearchQuery("")
				v.needFocusSearch = true
				continue
			}
			v.app.HideWindow()
			return
		}

		if v.settings.open {
			continue
		}

		if v.preview.open {
			if ke.Name == key.NameSpace || (ke.Name == "O" && ke.Modifiers.Contain(key.ModCtrl)) {
				v.preview.close()
				v.needFocusSearch = true
			} else if ke.Name == key.NameReturn || ke.Name == key.NameEnter {
				if clip, ok := v.app.clipAt(v.app.selectedIdx); ok {
					allowSecret := !clip.IsSecret || v.preview.revealed
					if v.app.CopyClip(clip, allowSecret) {
						v.preview.close()
					}
				}
			}
			continue
		}

		switch ke.Name {
		case key.NameUpArrow:
			v.pendingScroll = v.app.MoveSelection(-1)
		case key.NameDownArrow:
			v.pendingScroll = v.app.MoveSelection(1)
		case key.NamePageUp:
			v.pendingScroll = v.app.MoveSelection(-6)
		case key.NamePageDown:
			v.pendingScroll = v.app.MoveSelection(6)
		case key.NameReturn, key.NameEnter:
			if clip, ok := v.app.selectedClip(); ok {
				v.app.CopyClip(clip, false)
			}
		case key.NameSpace:
			if queryEmpty {
				if clip, ok := v.app.selectedClip(); ok {
					v.preview.show(clip)
				}
			}
		case key.NameDeleteForward, key.NameDeleteBackward:
			if ke.Name == key.NameDeleteForward && !queryEmpty && !ke.Modifiers.Contain(key.ModCtrl) && !ke.Modifiers.Contain(key.ModAlt) {
				continue
			}
			if clip, ok := v.app.selectedClip(); ok {
				v.app.DeleteClip(clip.Hash)
			}
		case "P":
			if clip, ok := v.app.selectedClip(); ok {
				v.app.TogglePin(clip.Hash)
			}
		case "S":
			if clip, ok := v.app.selectedClip(); ok {
				v.app.ToggleSecret(clip.Hash)
			}
		case "O", "V":
			if clip, ok := v.app.selectedClip(); ok {
				v.preview.show(clip)
			}
		case ",":
			v.settings.openWith(v.app.getSettings())
		default:
			if len(ke.Name) == 1 && ke.Name[0] >= '1' && ke.Name[0] <= '9' {
				idx := int(ke.Name[0] - '1')
				if clip, ok := v.app.clipAt(idx); ok {
					v.app.SetSelection(idx)
					v.app.CopyClip(clip, false)
				}
			}
		}
	}
}

func (v *windowView) layoutSearchHeader(gtx layout.Context, th *material.Theme, pal Palette, cfg config.Settings, shown, total int) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(8), pal.SurfaceBg)
				strokeRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(8), 1, pal.Border)
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							sz := gtx.Dp(16)
							icGtx := gtx
							icGtx.Constraints = layout.Exact(image.Pt(sz, sz))
							return v.app.icons.Search.Layout(icGtx, pal.TextMuted)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							ed := material.Editor(th, &v.searchEditor, "Type to search clipboard…")
							ed.TextSize = unit.Sp(13.5)
							ed.Color = pal.TextPrimary
							ed.HintColor = pal.TextMuted
							ed.SelectionColor = pal.RowSelectedBg
							return ed.Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if v.searchEditor.Text() == "" {
								return layout.Dimensions{}
							}
							return layout.Inset{Left: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layoutIconPillButton(gtx, &v.clearSearchBtn, v.app.icons.Clear, pal.TextSecondary, pal.SurfaceAltBg, unit.Dp(20))
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !cfg.Paused {
								return layout.Dimensions{}
							}
							return layout.Inset{Left: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layoutBadge(gtx, th, "PAUSED", pal.PinColor, pal.BadgeBg)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							label := fmt.Sprintf("%d", total)
							if v.searchEditor.Text() != "" {
								label = fmt.Sprintf("%d/%d", shown, total)
							}
							return layout.Inset{Left: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layoutBadge(gtx, th, label, pal.TextSecondary, pal.BadgeBg)
							})
						}),
					)
				})
			}),
		)
	})
}

func (v *windowView) layoutClipList(gtx layout.Context, th *material.Theme, pal Palette, cfg config.Settings, entries []displayEntry, filtered []clipm.ClipInfo, selectedIdx int) layout.Dimensions {
	return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6), Top: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(th, &v.list).Layout(gtx, len(entries), func(gtx layout.Context, i int) layout.Dimensions {
			entry := entries[i]
			if entry.isHeader {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(3), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, unit.Sp(10), entry.headerTitle)
					lbl.Font.Weight = font.Bold
					lbl.Color = pal.TextMuted
					return lbl.Layout(gtx)
				})
			}
			if entry.clipIdx < 0 || entry.clipIdx >= len(filtered) {
				return layout.Dimensions{}
			}
			clip := filtered[entry.clipIdx]
			rw := &v.rows[i]
			isSelected := entry.clipIdx == selectedIdx

			if rw.mainBtn.Clicked(gtx) {
				v.app.SetSelection(entry.clipIdx)
				v.app.CopyClip(clip, false)
			}
			if rw.pinBtn.Clicked(gtx) {
				v.app.SetSelection(entry.clipIdx)
				v.app.TogglePin(clip.Hash)
				v.needFocusSearch = true
			}
			if rw.previewBtn.Clicked(gtx) {
				v.app.SetSelection(entry.clipIdx)
				v.preview.show(clip)
			}
			if rw.secretBtn.Clicked(gtx) {
				v.app.SetSelection(entry.clipIdx)
				v.app.ToggleSecret(clip.Hash)
				v.needFocusSearch = true
			}
			if rw.deleteBtn.Clicked(gtx) {
				v.app.DeleteClip(clip.Hash)
				v.needFocusSearch = true
			}

			return v.layoutClipRow(gtx, th, pal, cfg, rw, clip, entry.shortcutNum, isSelected)
		})
	})
}

func (v *windowView) layoutClipRow(gtx layout.Context, th *material.Theme, pal Palette, cfg config.Settings, rw *rowWidget, clip clipm.ClipInfo, shortcutNum int, isSelected bool) layout.Dimensions {
	hovered := rw.mainBtn.Hovered() || rw.pinBtn.Hovered() || rw.previewBtn.Hovered() || rw.secretBtn.Hovered() || rw.deleteBtn.Hovered()

	bg := color.NRGBA{}
	textColor := pal.TextPrimary
	subColor := pal.TextMuted
	badgeBg := pal.BadgeBg
	badgeFg := pal.TextSecondary

	if isSelected {
		bg = pal.RowSelectedBg
		textColor = pal.RowSelectedFg
		subColor = color.NRGBA{R: 255, G: 255, B: 255, A: 205}
		badgeBg = pal.BadgeSelected
		badgeFg = pal.RowSelectedFg
	} else if hovered {
		bg = pal.RowHoverBg
	}

	displayText := formatRowPreview(clip)
	showActions := hovered || isSelected

	return layout.Inset{Top: unit.Dp(1), Bottom: unit.Dp(1)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				if bg.A > 0 {
					fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(6), bg)
				}
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return rw.mainBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(8), Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return v.layoutTypeIcon(gtx, pal, clip, isSelected)
									}),
									layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Label(th, unit.Sp(13), displayText)
										lbl.Color = textColor
										lbl.MaxLines = 1
										if clip.IsSecret {
											lbl.Color = pal.SecretColor
											if isSelected {
												lbl.Color = pal.RowSelectedFg
											}
										}
										return lbl.Layout(gtx)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if !cfg.ShowTimestamps || showActions {
											return layout.Dimensions{}
										}
										age := util.FormatRelativeTime(clip.Timestamp)
										if age == "" {
											return layout.Dimensions{}
										}
										return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											lbl := material.Label(th, unit.Sp(11), age)
											lbl.Color = subColor
											lbl.MaxLines = 1
											return lbl.Layout(gtx)
										})
									}),
								)
							})
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if showActions {
							return v.layoutRowActions(gtx, pal, rw, clip, isSelected)
						}
						if cfg.ShowShortcuts && shortcutNum > 0 {
							prefix := "^"
							if runtime.GOOS == "darwin" {
								prefix = "⌥"
							}
							return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layoutBadge(gtx, th, fmt.Sprintf("%s%d", prefix, shortcutNum), badgeFg, badgeBg)
							})
						}
						return layout.Dimensions{}
					}),
				)
			}),
		)
	})
}

func (v *windowView) layoutTypeIcon(gtx layout.Context, pal Palette, clip clipm.ClipInfo, isSelected bool) layout.Dimensions {
	ic := v.app.icons.Text
	col := pal.TextMuted
	if isSelected {
		col = pal.RowSelectedFg
	}

	switch {
	case clip.IsSecret:
		ic = v.app.icons.Lock
		if !isSelected {
			col = pal.SecretColor
		}
	case clip.EffectiveKind() == clipm.KindImage:
		ic = v.app.icons.Image
		if !isSelected {
			col = pal.Accent
		}
	default:
		switch util.ClassifyContent(clip.Content) {
		case util.CategoryURL:
			ic = v.app.icons.Link
			if !isSelected {
				col = pal.Accent
			}
		case util.CategoryCode:
			ic = v.app.icons.Code
		}
	}

	sz := gtx.Dp(15)
	icGtx := gtx
	icGtx.Constraints = layout.Exact(image.Pt(sz, sz))
	return ic.Layout(icGtx, col)
}

func (v *windowView) layoutRowActions(gtx layout.Context, pal Palette, rw *rowWidget, clip clipm.ClipInfo, isSelected bool) layout.Dimensions {
	fg := pal.TextSecondary
	hoverBg := pal.SurfaceBg
	if isSelected {
		fg = pal.RowSelectedFg
		hoverBg = pal.BadgeSelected
	}

	pinIc := v.app.icons.PinOutline
	pinFg := fg
	if clip.IsPinned {
		pinIc = v.app.icons.Pin
		if !isSelected {
			pinFg = pal.PinColor
		}
	}

	secretIc := v.app.icons.LockOpen
	secretFg := fg
	if clip.IsSecret {
		secretIc = v.app.icons.Lock
		if !isSelected {
			secretFg = pal.SecretColor
		}
	}

	delFg := fg
	if !isSelected {
		delFg = pal.DangerColor
	}

	return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutRowIconButton(gtx, &rw.pinBtn, pinIc, pinFg, hoverBg)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutRowIconButton(gtx, &rw.previewBtn, v.app.icons.Eye, fg, hoverBg)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutRowIconButton(gtx, &rw.secretBtn, secretIc, secretFg, hoverBg)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutRowIconButton(gtx, &rw.deleteBtn, v.app.icons.Clear, delFg, hoverBg)
			}),
		)
	})
}

func (v *windowView) layoutPreviewStrip(gtx layout.Context, th *material.Theme, pal Palette, clip clipm.ClipInfo) layout.Dimensions {
	snippet := string(util.CleanStr(clip.Content).StandardizeSpaces().TruncateText(140))
	if clip.IsSecret {
		snippet = "Secret item hidden — press Space or click eye icon to inspect"
	}
	meta := buildClipMeta(clip)

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			// Strip background spans the full window width, keeping content height.
			sz := gtx.Constraints.Min
			sz.X = gtx.Constraints.Max.X
			fillRect(gtx, sz, pal.SurfaceAltBg)
			return layout.Dimensions{Size: sz}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(11.5), snippet)
						lbl.Color = pal.TextSecondary
						lbl.MaxLines = 2
						return lbl.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(10.5), meta)
						lbl.Color = pal.TextMuted
						lbl.MaxLines = 1
						return lbl.Layout(gtx)
					}),
				)
			})
		}),
	)
}

func (v *windowView) layoutEmptyState(gtx layout.Context, th *material.Theme, pal Palette, totalCount int) layout.Dimensions {
	title := "Clipboard history is empty"
	subtitle := "Copy text or images anywhere to capture them here."
	if totalCount > 0 && v.searchEditor.Text() != "" {
		title = "No matching items"
		subtitle = "Try a different search or press Esc to clear the filter."
	}

	// Fill the whole content area and keep the message centered in it.
	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(24), Right: unit.Dp(24)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						sz := gtx.Dp(28)
						icGtx := gtx
						icGtx.Constraints = layout.Exact(image.Pt(sz, sz))
						return v.app.icons.Copy.Layout(icGtx, pal.TextMuted)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(13.5), title)
						lbl.Font.Weight = font.Medium
						lbl.Color = pal.TextSecondary
						lbl.Alignment = text.Middle
						return lbl.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(11.5), subtitle)
						lbl.Color = pal.TextMuted
						lbl.Alignment = text.Middle
						return lbl.Layout(gtx)
					}),
				)
			})
		}),
	)
}

func (v *windowView) layoutFooter(gtx layout.Context, th *material.Theme, pal Palette, cfg config.Settings) layout.Dimensions {
	if v.pauseBtn.Clicked(gtx) {
		v.app.TogglePaused()
		v.needFocusSearch = true
	}
	if v.clearBtn.Clicked(gtx) {
		v.app.ClearUnpinned()
		v.needFocusSearch = true
	}
	if v.settingsBtn.Clicked(gtx) {
		v.settings.openWith(cfg)
	}
	if v.quitBtn.Clicked(gtx) {
		v.app.Quit()
	}

	pauseLabel := "Pause"
	pauseIc := v.app.icons.Pause
	pauseColor := pal.TextSecondary
	if cfg.Paused {
		pauseLabel = "Resume"
		pauseIc = v.app.icons.Play
		pauseColor = pal.PinColor
	}

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillRect(gtx, gtx.Constraints.Min, pal.SurfaceBg)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				// Action group spans the full footer width; buttons share it equally.
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layoutFooterButton(gtx, th, &v.pauseBtn, pauseIc, pauseLabel, pauseColor, pal.RowHoverBg)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layoutFooterButton(gtx, th, &v.clearBtn, v.app.icons.Delete, "Clear", pal.TextSecondary, pal.RowHoverBg)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layoutFooterButton(gtx, th, &v.settingsBtn, v.app.icons.Settings, "Prefs", pal.TextSecondary, pal.RowHoverBg)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layoutFooterButton(gtx, th, &v.quitBtn, v.app.icons.Quit, "Quit", pal.DangerColor, pal.RowHoverBg)
					}),
				)
			})
		}),
	)
}

func (v *windowView) layoutToastOverlay(gtx layout.Context, th *material.Theme, pal Palette) layout.Dimensions {
	msg := v.app.currentToast()
	if msg == "" {
		return layout.Dimensions{}
	}
	return layout.S.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(44)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Stack{Alignment: layout.Center}.Layout(gtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(14), pal.ToastBg)
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(11.5), msg)
						lbl.Font.Weight = font.Medium
						lbl.Color = pal.ToastFg
						return lbl.Layout(gtx)
					})
				}),
			)
		})
	})
}

func formatRowPreview(clip clipm.ClipInfo) string {
	if clip.IsSecret {
		return "••••••••  (Secret)"
	}
	if clip.EffectiveKind() == clipm.KindImage {
		return clip.Content
	}
	cleaned := strings.TrimSpace(string(util.CleanStr(clip.Content).ReplaceNewLine().StandardizeSpaces()))
	if cleaned == "" {
		return "(whitespace)"
	}
	return string(util.CleanStr(cleaned).TruncateText(120))
}

func layoutBadge(gtx layout.Context, th *material.Theme, text string, fg, bg color.NRGBA) layout.Dimensions {
	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(4), bg)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(th, unit.Sp(10.5), text)
				lbl.Font.Typeface = "Go Mono"
				lbl.Font.Weight = font.Medium
				lbl.Color = fg
				lbl.MaxLines = 1
				return lbl.Layout(gtx)
			})
		}),
	)
}

func layoutIconPillButton(gtx layout.Context, btn *widget.Clickable, ic *widget.Icon, fg, bg color.NRGBA, size unit.Dp) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(size)
		box := image.Pt(px, px)
		bGtx := gtx
		bGtx.Constraints = layout.Exact(box)
		return layout.Stack{Alignment: layout.Center}.Layout(bGtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				fillRoundedRect(gtx, box, unit.Dp(5), bg)
				return layout.Dimensions{Size: box}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				icPx := gtx.Dp(14)
				icGtx := gtx
				icGtx.Constraints = layout.Exact(image.Pt(icPx, icPx))
				return ic.Layout(icGtx, fg)
			}),
		)
	})
}

func layoutRowIconButton(gtx layout.Context, btn *widget.Clickable, ic *widget.Icon, fg, hoverBg color.NRGBA) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(24)
		box := image.Pt(px, px)
		bGtx := gtx
		bGtx.Constraints = layout.Exact(box)
		return layout.Stack{Alignment: layout.Center}.Layout(bGtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				if btn.Hovered() {
					fillRoundedRect(gtx, box, unit.Dp(4), hoverBg)
				}
				return layout.Dimensions{Size: box}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				icPx := gtx.Dp(14)
				icGtx := gtx
				icGtx.Constraints = layout.Exact(image.Pt(icPx, icPx))
				return ic.Layout(icGtx, fg)
			}),
		)
	})
}

func layoutFooterButton(gtx layout.Context, th *material.Theme, btn *widget.Clickable, ic *widget.Icon, label string, fg, hoverBg color.NRGBA) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Stack{Alignment: layout.Center}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				if btn.Hovered() {
					fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(5), hoverBg)
				}
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							icPx := gtx.Dp(13)
							icGtx := gtx
							icGtx.Constraints = layout.Exact(image.Pt(icPx, icPx))
							return ic.Layout(icGtx, fg)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(th, unit.Sp(11.5), label)
							lbl.Font.Weight = font.Medium
							lbl.Color = fg
							lbl.MaxLines = 1
							return lbl.Layout(gtx)
						}),
					)
				})
			}),
		)
	})
}
