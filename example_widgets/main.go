// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_widgets demonstrates the custom widgets provided by wesktop,
// one widget per tab, organized in left-side tabs (same pattern as
// example_layouts). SizableLabel is the first tab so its sizing and
// truncation behavior can be reviewed visually in isolation. The last tab,
// Theming, is cross-cutting: a light/dark selector to watch which widgets
// follow the Fyne theme live versus capture it at construction.
// Run with: go run . (or fyne serve for WASM)
package main

import (
	"fmt"
	"image/color"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

var (
	colBlock = color.NRGBA{R: 70, G: 130, B: 180, A: 255}
	colCellA = color.NRGBA{R: 70, G: 130, B: 180, A: 210}
	colCellB = color.NRGBA{R: 220, G: 120, B: 60, A: 210}
	colCellC = color.NRGBA{R: 100, G: 170, B: 110, A: 210}
	colCellD = color.NRGBA{R: 180, G: 100, B: 160, A: 210}
)

func heading(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

// --- SizableLabel: label sized by widget height, not by font size ---
func sizableLabelTab(w fyne.Window) fyne.CanvasObject {
	c := w.Canvas()
	newLabel := func(text string, height float32, compressible bool, bg color.Color) *wesktop.SizableLabel {
		return wesktop.NewSizableLabel(text, height, false, false,
			theme.Color(theme.ColorNameForeground), bg, compressible, fyne.TextStyle{}, c)
	}

	bigLabel := wesktop.NewSizableLabel(
		"Large SizableLabel",
		36.0,  // vertical size (px)
		false, // padded
		true,  // align center
		theme.Color(theme.ColorNameForeground),
		color.Transparent,          // background
		false,                      // can compress (truncate + hover popup)
		fyne.TextStyle{Bold: true}, // text style
		c,
	)

	smallLabel := wesktop.NewSizableLabel(
		"Small SizableLabel",
		14.0,
		false,
		true,
		theme.Color(theme.ColorNameForeground),
		color.Transparent,
		false,
		fyne.TextStyle{},
		c,
	)

	// Heights: each label's height is set directly — the font auto-fits it.
	// The colored block beside each label has the same height: the two align
	// because height is a widget property, not a font-size guess.
	heightRows := []fyne.CanvasObject{}
	for _, h := range []float32{14, 20, 28, 40, 56} {
		block := canvas.NewRectangle(colBlock)
		block.SetMinSize(fyne.NewSize(10, h))
		lbl := newLabel(fmt.Sprintf("%.0f px tall — height set directly, font follows", h), h, false, theme.Color(theme.ColorNameButton))
		heightRows = append(heightRows, container.NewBorder(nil, nil, block, nil, lbl))
	}

	// Widths: one long text in four columns sized 1:2:3:4, canCompress=true —
	// each label truncates to its column width; hover a truncated label to get
	// the full text popup. Column heights differ too, to see both axes at once.
	long := "The quick brown fox jumps over the lazy dog, then keeps running far beyond this column"
	compressRow := container.New(&wesktop.GridWithSizedColumns{
		Cols:          4,
		RelativeSizes: []float32{1, 2, 3, 4},
	},
		newLabel(long, 16, true, colCellA),
		newLabel(long, 24, true, colCellB),
		newLabel(long, 32, true, colCellC),
		newLabel(long, 44, true, colCellD),
	)

	return container.NewVScroll(container.NewVBox(
		heading("SizableLabel"),
		bigLabel,
		smallLabel,
		heading("Heights — set the widget height, the font auto-fits"),
		container.NewVBox(heightRows...),
		heading("Widths — canCompress truncates to the column; rest the pointer on a truncated cell (2 s tooltip dwell) for the full-text popup"),
		compressRow,
	))
}

// --- FlexButton: customizable button with icon ---
func flexButtonTab(w fyne.Window) fyne.CanvasObject {
	flexBtn := wesktop.NewFlexButton(
		"Click Me",
		[]fyne.Resource{theme.ContentAddIcon()}, // icon
		false,                                   // text and icon horizontal
		false,                                   // compress text
		false,                                   // image padded
		false,                                   // has more icon
		false,                                   // more icon below
		60.0,                                    // full height
		20.0,                                    // text height
		w.Canvas(),
		func(state int) {
			fyne.CurrentApp().SendNotification(&fyne.Notification{
				Title:   "FlexButton Tapped",
				Content: "Button was clicked!",
			})
		},
		nil, // refresher
		nil, // tooltip binding (uses popup tooltip instead)
	)

	return container.NewVBox(
		heading("FlexButton"),
		flexBtn,
	)
}

// --- DateTimePicker: date/time selection ---
func dateTimePickerTab(w fyne.Window) fyne.CanvasObject {
	dtPicker := wesktop.NewDateTimePicker(func(t time.Time) {
		fyne.CurrentApp().SendNotification(&fyne.Notification{
			Title:   "DateTimePicker",
			Content: t.Format(time.RFC1123),
		})
	})

	return container.NewVBox(
		heading("DateTimePicker"),
		dtPicker,
	)
}

// --- ShadowedWidget: content with shadow ---
func shadowedTab(w fyne.Window) fyne.CanvasObject {
	shadowed := wesktop.NewShadowedWidget(
		widget.NewLabel("This has a shadow behind it"),
	)

	return container.NewVBox(
		heading("ShadowedWidget"),
		shadowed,
	)
}

// --- MiniWidget standalone: compact widget with header ---
func miniWidgetTab(w fyne.Window) fyne.CanvasObject {
	standaloneContent := canvas.NewRectangle(theme.Color(theme.ColorNameSuccess))
	standaloneContent.SetMinSize(fyne.NewSize(200, 80))
	standaloneMW := wesktop.NewMiniWidget(
		"Standalone", false, 30, standaloneContent, true, // shadowed
		true, nil, // showMinimize
		true, nil, // showClose
		false, nil, nil,
		false, nil,
		nil, w.Canvas(),
	)

	// Bound to an ActionItem: one item drives the block and the buttons below
	// publish property changes. Watch: rename reflow, hide/show, the disabled
	// veil (content dims and input is blocked across the whole block),
	// minimize collapse, SetContent swap. Console: OnMinimize
	// logs the callback's NEW-state argument.
	boundItem := wesktop.NewActionItem("Bound panel", "bound demo", false, false,
		[]fyne.Resource{}, false, false, false, 0, nil, nil)
	contentA := widget.NewButton("content A — input is blocked while disabled", func() {
		logutil.Info("main", "MiniWidget content A tapped")
	})
	contentB := canvas.NewRectangle(colCellC)
	contentB.SetMinSize(fyne.NewSize(200, 60))
	contentBVisible := false
	boundMW := wesktop.NewMiniWidget("Bound panel", true, 26, contentA, true,
		true, func(minimized bool) { logutil.Info("main", fmt.Sprintf("OnMinimize: new state = %v", minimized)) },
		true, func() { logutil.Info("main", "close tapped: bound item hidden") },
		true,
		func(mw *wesktop.MiniWidget) { logutil.Info("main", "move up requested") },
		func(mw *wesktop.MiniWidget) { logutil.Info("main", "move down requested") },
		true, func(o fyne.CanvasObject) { logutil.Info("main", "more tapped") },
		boundItem, w.Canvas())

	renamed := false
	ctrlRow := container.NewHBox(
		widget.NewButton("rename", func() {
			renamed = !renamed
			if renamed {
				boundItem.SetName("Bound panel — a much longer title")
			} else {
				boundItem.SetName("Bound panel")
			}
		}),
		widget.NewButton("disable/enable", func() { boundItem.Disable(!boundItem.IsDisabled()) }),
		widget.NewButton("hide/show", func() { boundItem.Hide(!boundItem.IsHidden()) }),
		widget.NewButton("minimize/restore", func() { boundItem.Minimize(!boundItem.IsMinimized()) }),
		widget.NewButton("swap content", func() {
			contentBVisible = !contentBVisible
			if contentBVisible {
				boundMW.SetContent(contentB)
			} else {
				boundMW.SetContent(contentA)
			}
		}),
	)

	return container.NewVScroll(container.NewVBox(
		heading("MiniWidget"),
		standaloneMW,
		heading("Bound to an ActionItem — publish property changes with the buttons"),
		ctrlRow,
		boundMW,
	))
}

// --- SideBar: vertical sidebar with mini widgets ---
// Hardened for the SideBar revision WASM pass: minimizable + movable panels,
// an EnableMoveWidget toggle (SB1 repaint check), Add/Remove panel buttons
// (SB4 ownership), and a drag-a-divider-then-minimize note (SB3 offset carry)
// plus an all-minimized check (SB5).
func sideBarTab(w fyne.Window) fyne.CanvasObject {
	c := w.Canvas()

	var next int
	newPanel := func(name string) *wesktop.MiniWidget {
		content := wesktop.NewSizableLabel(name, 14, false, false,
			theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{}, c)
		return wesktop.NewMiniWidget(
			name, true, 32, content, false, // header, headerOnTop, headerSize, content, shadowed
			true, nil, // showMinimize, onMinimize
			false, nil, // showClose, onClose
			true, nil, nil, // showMove, onMoveUp, onMoveDown
			false, nil, // showMore, onMore
			nil, c, // refresher, canvas
		)
	}

	panels := []*wesktop.MiniWidget{newPanel("Home"), newPanel("Settings"), newPanel("Profile")}
	sb := wesktop.NewSideBar(panels...)

	status := widget.NewLabel("Drag a divider, minimize a panel, toggle move, add/remove.")

	addBtn := widget.NewButton("Add panel", func() {
		next++
		p := newPanel("Panel " + fmt.Sprint(next))
		panels = append(panels, p)
		sb.AddWidget(p)
		status.SetText("AddWidget: " + "Panel " + fmt.Sprint(next) + " (duplicates are inert)")
	})
	removeBtn := widget.NewButton("Remove last", func() {
		if len(panels) == 0 {
			status.SetText("Nothing left to remove")
			return
		}
		p := panels[len(panels)-1]
		panels = panels[:len(panels)-1]
		sb.RemoveWidget(p) // detach + unwire; the widget is caller-owned so we dispose it
		p.Dispose()
		status.SetText("RemoveWidget: detached + disposed last panel")
	})
	moveChk := widget.NewCheck("Enable move buttons", func(on bool) {
		sb.EnableMoveWidget(on)
		state := "hide"
		if on {
			state = "appear"
		}
		status.SetText(fmt.Sprintf("EnableMoveWidget(%v) — move buttons should %s immediately (SB1)", on, state))
	})
	moveChk.SetChecked(true) // reflect the sidebar's move-enabled default (buttons start shown)
	status.SetText("Move buttons shown by default — toggle to hide, or drag a divider then minimize.")

	controls := container.NewVBox(
		heading("SideBar"),
		widget.NewLabel("Collapsible MiniWidget panels with draggable splits;"),
		widget.NewLabel("consecutive minimized panels share one header strip."),
		container.NewHBox(addBtn, removeBtn),
		moveChk,
		status,
		widget.NewLabelWithStyle("Verify: (SB1) toggle move → buttons repaint now; (SB3) drag a divider then minimize an unrelated panel → offset stays; (SB5) minimize ALL → headers stay visible.", fyne.TextAlignLeading, fyne.TextStyle{Italic: true}),
	)

	return container.NewHSplit(sb, container.NewVScroll(controls))
}

// --- Ribbon: ribbon-style toolbar ---
func ribbonTab(w fyne.Window) fyne.CanvasObject {
	rootAction := wesktop.NewActionItem(
		"Main", "Main ribbon", false, false, []fyne.Resource{},
		false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("File", "File operations", false, false, []fyne.Resource{theme.FileApplicationIcon()},
				false, false, false, 0, nil, []*wesktop.ActionItem{
					wesktop.NewActionItem("New", "New file", true, false, []fyne.Resource{theme.DocumentIcon()},
						false, false, false, 0, func(i int) {}, nil),
					wesktop.NewActionItem("Open", "Open file", true, false, []fyne.Resource{theme.FolderOpenIcon()},
						false, false, false, 0, func(i int) {}, nil),
				}),
			wesktop.NewActionItem("Edit", "Edit operations", false, false, []fyne.Resource{theme.DocumentCreateIcon()},
				false, false, false, 0, nil, []*wesktop.ActionItem{
					wesktop.NewActionItem("Copy", "Copy", true, false, []fyne.Resource{theme.ContentCopyIcon()},
						false, false, false, 0, func(i int) {}, nil),
					wesktop.NewActionItem("Paste", "Paste", true, false, []fyne.Resource{theme.ContentPasteIcon()},
						false, false, false, 0, func(i int) {}, nil),
				}),
		},
	)
	ribbon := wesktop.NewRibbonFromActionItem(rootAction, 60, 20, 2, 2, nil, w)
	body := container.NewCenter(widget.NewLabel("Ribbon demo — ribbon sits at the top of this tab"))

	return container.NewBorder(ribbon, nil, nil, nil, body)
}

// --- Theming: one place to flip dark/light and watch how widgets react ---
// On Settings().SetTheme the driver refreshes every widget. The split to
// observe: Fyne stock widgets repaint live, and the wesktop COMPOSITES
// (FlexButton, MiniWidget) repaint too because their Refresh() re-reads
// theme.Color() and pushes it into their child labels. A raw SizableLabel is
// different — it snapshots its colors at construction and only re-applies
// those, so it keeps its construction-time palette (only its truncation
// recomputes). The Rebuild button recreates the gallery so the raw labels
// pick up the current theme colors.
func themingTab(w fyne.Window) fyne.CanvasObject {
	c := w.Canvas()

	gallery := container.NewVBox()
	var owned []fyne.CanvasObject
	var oriented *wesktop.SizableLabel

	orientedCheck := widget.NewCheck("theme-oriented (follows the live theme)", func(on bool) {
		if oriented != nil {
			oriented.SetThemeOriented(on)
		}
	})
	orientedCheck.SetChecked(true) // showcase the live-following behavior without a rebuild

	rebuild := func() {
		for _, o := range owned {
			if d, ok := o.(interface{ Dispose() }); ok {
				d.Dispose()
			}
		}
		owned = owned[:0]

		title := wesktop.NewSizableLabel("Captured SizableLabel — colors from construction",
			30, false, false, theme.Color(theme.ColorNameForeground),
			theme.Color(theme.ColorNameInputBackground), false, fyne.TextStyle{Bold: true}, c)
		oriented = wesktop.NewSizableLabel("Theme-oriented SizableLabel — follows the live theme",
			30, false, false, theme.Color(theme.ColorNameForeground),
			theme.Color(theme.ColorNameInputBackground), false, fyne.TextStyle{Bold: true}, c)
		oriented.SetThemeOriented(orientedCheck.Checked)
		compress := wesktop.NewSizableLabel(
			"Compressible SizableLabel — narrow the window until this truncates, then rest the pointer 2 s for the full-text popup. Truncation recomputes on a theme switch; the captured colors need Rebuild.",
			20, false, false, theme.Color(theme.ColorNameForeground),
			color.Transparent, true, fyne.TextStyle{}, c)
		flex := wesktop.NewFlexButton("FlexButton", []fyne.Resource{theme.MediaPlayIcon()},
			true, false, false, false, false, 44, 18, c, nil, nil, nil)
		mwContent := canvas.NewRectangle(theme.Color(theme.ColorNameSuccess))
		mwContent.SetMinSize(fyne.NewSize(180, 60))
		mw := wesktop.NewMiniWidget("MiniWidget", false, 24, mwContent, false,
			true, nil, true, nil, false, nil, nil, false, nil, nil, c)
		shadowed := wesktop.NewShadowedWidget(widget.NewLabel("ShadowedWidget wraps this label"))
		stock := widget.NewButton("Fyne stock button — follows the theme live", func() {})

		owned = append(owned, title, oriented, compress, flex, mw, shadowed)

		gallery.RemoveAll()
		for _, o := range []fyne.CanvasObject{
			title, oriented, compress, container.NewHBox(stock, shadowed), flex, mw,
		} {
			gallery.Add(o)
		}
	}

	rg := widget.NewRadioGroup([]string{"Light", "Dark"}, func(sel string) {
		switch sel {
		case "Dark":
			fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme()) //nolint:staticcheck // demo swaps whole themes; SetVariant would not replace custom-theme captures
			logutil.Info("main", "theme switched to Dark")
		case "Light":
			fyne.CurrentApp().Settings().SetTheme(theme.LightTheme()) //nolint:staticcheck // demo swaps whole themes; SetVariant would not replace custom-theme captures
			logutil.Info("main", "theme switched to Light")
		}
	})
	rg.Horizontal = true
	if fyne.CurrentApp().Settings().ThemeVariant() == theme.VariantDark {
		rg.Selected = "Dark"
	} else {
		rg.Selected = "Light"
	}

	rebuild()

	top := container.NewVBox(
		heading("Theming — dark / light"),
		container.NewBorder(nil, nil, widget.NewLabel("App theme:"),
			widget.NewButtonWithIcon("Rebuild gallery", theme.ViewRefreshIcon(), rebuild), rg),
		container.NewHBox(orientedCheck),
		widget.NewLabel("Switch the theme: the stock button, FlexButton and MiniWidget repaint live; the captured SizableLabel keeps its construction-time colors until Rebuild — or tick theme-oriented and it follows without one."),
	)
	return container.NewBorder(top, nil, nil, nil, container.NewVScroll(gallery))
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop widgets example starting")

	myApp := app.New()
	myWindow := myApp.NewWindow("wesktop — custom widgets")
	myWindow.Resize(fyne.NewSize(1000, 700))

	tabs := container.NewAppTabs(
		container.NewTabItem("SizableLabel", sizableLabelTab(myWindow)),
		container.NewTabItem("FlexButton", flexButtonTab(myWindow)),
		container.NewTabItem("DateTime", dateTimePickerTab(myWindow)),
		container.NewTabItem("Shadowed", shadowedTab(myWindow)),
		container.NewTabItem("MiniWidget", miniWidgetTab(myWindow)),
		container.NewTabItem("SideBar", sideBarTab(myWindow)),
		container.NewTabItem("Ribbon", ribbonTab(myWindow)),
		container.NewTabItem("Theming", themingTab(myWindow)),
	)
	tabs.SetTabLocation(container.TabLocationLeading)

	myWindow.SetContent(tabs)
	myWindow.ShowAndRun()
}
