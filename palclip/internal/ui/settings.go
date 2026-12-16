package ui

import (
	"fmt"
	"image"
	"image/color"

	"palclip/pkg/config"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var historyLimitOptions = []int{50, 100, 200, 500, 0}

type settingsModalState struct {
	open bool

	scrimClick       widget.Clickable
	closeBtn         widget.Clickable
	darkThemeBtn     widget.Clickable
	lightThemeBtn    widget.Clickable
	limitBtns        [5]widget.Clickable
	closeOnCopy      widget.Bool
	showPreviewStrip widget.Bool
	showShortcuts    widget.Bool
	showTimestamps   widget.Bool
	clearOnOpen      widget.Bool
	paused           widget.Bool

	clearUnpinnedBtn widget.Clickable
	clearAllBtn      widget.Clickable
	confirmClearAll  bool
	scrollList       widget.List
}

func (s *settingsModalState) openWith(cfg config.Settings) {
	s.open = true
	s.confirmClearAll = false
	s.scrollList.Axis = layout.Vertical
	s.closeOnCopy.Value = cfg.CloseOnCopy
	s.showPreviewStrip.Value = cfg.ShowPreviewStrip
	s.showShortcuts.Value = cfg.ShowShortcuts
	s.showTimestamps.Value = cfg.ShowTimestamps
	s.clearOnOpen.Value = cfg.ClearSearchOnOpen
	s.paused.Value = cfg.Paused
}

func (s *settingsModalState) close() {
	s.open = false
	s.confirmClearAll = false
}

func (v *windowView) layoutSettingsModal(gtx layout.Context, th *material.Theme, pal Palette) layout.Dimensions {
	if !v.settings.open {
		return layout.Dimensions{}
	}

	cur := v.app.getSettings()
	changed := false

	if v.settings.closeBtn.Clicked(gtx) || v.settings.scrimClick.Clicked(gtx) {
		v.settings.close()
		v.needFocusSearch = true
		return layout.Dimensions{}
	}
	if v.settings.darkThemeBtn.Clicked(gtx) && cur.Theme != config.ThemeDark {
		cur.Theme = config.ThemeDark
		changed = true
	}
	if v.settings.lightThemeBtn.Clicked(gtx) && cur.Theme != config.ThemeLight {
		cur.Theme = config.ThemeLight
		changed = true
	}
	for i, limit := range historyLimitOptions {
		if v.settings.limitBtns[i].Clicked(gtx) && cur.MaxHistory != limit {
			cur.MaxHistory = limit
			changed = true
		}
	}
	if v.settings.closeOnCopy.Update(gtx) {
		cur.CloseOnCopy = v.settings.closeOnCopy.Value
		changed = true
	}
	if v.settings.showPreviewStrip.Update(gtx) {
		cur.ShowPreviewStrip = v.settings.showPreviewStrip.Value
		changed = true
	}
	if v.settings.showShortcuts.Update(gtx) {
		cur.ShowShortcuts = v.settings.showShortcuts.Value
		changed = true
	}
	if v.settings.showTimestamps.Update(gtx) {
		cur.ShowTimestamps = v.settings.showTimestamps.Value
		changed = true
	}
	if v.settings.clearOnOpen.Update(gtx) {
		cur.ClearSearchOnOpen = v.settings.clearOnOpen.Value
		changed = true
	}
	if v.settings.paused.Update(gtx) {
		cur.Paused = v.settings.paused.Value
		changed = true
	}
	if changed {
		v.app.UpdateSettings(cur)
	}

	if v.settings.clearUnpinnedBtn.Clicked(gtx) {
		v.app.ClearUnpinned()
	}
	if v.settings.clearAllBtn.Clicked(gtx) {
		if !v.settings.confirmClearAll {
			v.settings.confirmClearAll = true
		} else {
			v.app.ClearAll()
			v.settings.confirmClearAll = false
		}
	}

	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return v.settings.scrimClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fillRect(gtx, gtx.Constraints.Max, pal.Scrim)
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			maxW := gtx.Constraints.Max.X - gtx.Dp(32)
			maxH := gtx.Constraints.Max.Y - gtx.Dp(48)
			if maxW > gtx.Dp(420) {
				maxW = gtx.Dp(420)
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
					return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Label(th, unit.Sp(15), "Preferences")
										lbl.Font.Weight = font.SemiBold
										lbl.Color = pal.TextPrimary
										return lbl.Layout(gtx)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layoutIconPillButton(gtx, &v.settings.closeBtn, v.app.icons.Clear, pal.TextSecondary, pal.SurfaceAltBg, unit.Dp(28))
									}),
								)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return horizontalDivider(gtx, pal.Divider)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return material.List(th, &v.settings.scrollList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
									return v.layoutSettingsContent(gtx, th, pal, cur)
								})
							}),
						)
					})
				}),
			)
		}),
	)
}

func (v *windowView) layoutSettingsContent(gtx layout.Context, th *material.Theme, pal Palette, cur config.Settings) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutSettingsSectionTitle(gtx, th, pal, "APPEARANCE")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, unit.Sp(13), "Theme")
					lbl.Color = pal.TextPrimary
					return lbl.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return v.layoutSegmentOption(gtx, th, pal, &v.settings.darkThemeBtn, "Dark", cur.Theme == config.ThemeDark)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return v.layoutSegmentOption(gtx, th, pal, &v.settings.lightThemeBtn, "Light", cur.Theme == config.ThemeLight)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutSettingsSectionTitle(gtx, th, pal, "HISTORY LIMIT (UNPINNED)")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, len(historyLimitOptions)*2)
			for i, limit := range historyLimitOptions {
				idx := i
				lim := limit
				label := fmt.Sprintf("%d", lim)
				if lim == 0 {
					label = "All"
				}
				if idx > 0 {
					children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
				}
				children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return v.layoutSegmentOption(gtx, th, pal, &v.settings.limitBtns[idx], label, cur.MaxHistory == lim)
				}))
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutSettingsSectionTitle(gtx, th, pal, "BEHAVIOR")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.closeOnCopy, "Close window after copying", "Hide popup immediately on Enter or click")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.clearOnOpen, "Clear search on reopen", "Start with a clean filter every time")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.showPreviewStrip, "Show bottom preview strip", "Display expanded snippet for selected row")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.showShortcuts, "Show quick-copy badges", "Display ^1–^9 shortcut hints on top items")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.showTimestamps, "Show relative timestamps", "Display age next to each item")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutToggleRow(gtx, th, pal, &v.settings.paused, "Pause clipboard recording", "Temporarily ignore new copies")
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return v.layoutSettingsSectionTitle(gtx, th, pal, "SHORTCUTS & STORAGE")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(th, unit.Sp(11.5), "Global toggle: "+v.app.getHotkeyStatus()+"   •   ↑↓ Move   •   ↵ Copy   •   Space Preview   •   ^P Pin   •   ^S Secret")
			lbl.Color = pal.TextSecondary
			return lbl.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			clearAllLabel := "Clear All (incl. Pinned)"
			if v.settings.confirmClearAll {
				clearAllLabel = "Click Again to Confirm"
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layoutTextButton(gtx, th, &v.settings.clearUnpinnedBtn, "Clear Unpinned", pal.TextPrimary, pal.SurfaceAltBg)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layoutTextButton(gtx, th, &v.settings.clearAllBtn, clearAllLabel, pal.DangerColor, pal.SurfaceAltBg)
				}),
			)
		}),
	)
}

func (v *windowView) layoutSettingsSectionTitle(gtx layout.Context, th *material.Theme, pal Palette, title string) layout.Dimensions {
	return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		lbl := material.Label(th, unit.Sp(10.5), title)
		lbl.Font.Weight = font.Bold
		lbl.Color = pal.TextMuted
		return lbl.Layout(gtx)
	})
}

func (v *windowView) layoutSegmentOption(gtx layout.Context, th *material.Theme, pal Palette, btn *widget.Clickable, label string, active bool) layout.Dimensions {
	bg := pal.SurfaceAltBg
	fg := pal.TextSecondary
	if active {
		bg = pal.Accent
		fg = pal.RowSelectedFg
	}
	return layoutTextButton(gtx, th, btn, label, fg, bg)
}

func (v *windowView) layoutToggleRow(gtx layout.Context, th *material.Theme, pal Palette, b *widget.Bool, title, subtitle string) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(12.5), title)
						lbl.Color = pal.TextPrimary
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, unit.Sp(11), subtitle)
						lbl.Color = pal.TextMuted
						return lbl.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				sw := material.Switch(th, b, title)
				sw.Color.Enabled = pal.Accent
				sw.Color.Disabled = pal.Border
				sw.Color.Track = pal.SurfaceAltBg
				return sw.Layout(gtx)
			}),
		)
	})
}

func layoutTextButton(gtx layout.Context, th *material.Theme, btn *widget.Clickable, label string, fg, bg color.NRGBA) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Stack{Alignment: layout.Center}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				fillRoundedRect(gtx, gtx.Constraints.Min, unit.Dp(6), bg)
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, unit.Sp(12), label)
					lbl.Font.Weight = font.Medium
					lbl.Color = fg
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				})
			}),
		)
	})
}
