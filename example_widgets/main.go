// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

// example_widgets demonstrates the custom widgets provided by wesktop,
// one widget per tab, organized in left-side tabs (same pattern as
// example_layouts). SizableLabel is the first tab so its sizing and
// truncation behavior can be reviewed visually in isolation.
// Run with: go run . (or fyne serve for WASM)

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

	return container.NewVBox(
		heading("MiniWidget"),
		standaloneMW,
	)
}

// --- SideBar: vertical sidebar with mini widgets ---
func sideBarTab(w fyne.Window) fyne.CanvasObject {
	sideContent1 := wesktop.NewSizableLabel("Home", 14, false, false,
		theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{}, w.Canvas())
	sideBtn1 := wesktop.NewMiniWidget(
		"Home", false, 40, sideContent1, false, // header, headerOnTop, headerSize, content, shadowed
		false, nil, // showMinimize, onMinimize
		false, nil, // showClose, onClose
		false, nil, nil, // showMove, onMoveUp, onMoveDown
		false, nil, // showMore, onMore
		nil, w.Canvas(), // refresher, canvas
	)

	sideContent2 := wesktop.NewSizableLabel("Settings", 14, false, false,
		theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{}, w.Canvas())
	sideBtn2 := wesktop.NewMiniWidget(
		"Settings", false, 40, sideContent2, false,
		false, nil,
		false, nil,
		false, nil, nil,
		false, nil,
		nil, w.Canvas(),
	)

	sideBar := wesktop.NewSideBar(sideBtn1, sideBtn2)
	content := container.NewCenter(widget.NewLabel("Drag the divider — SideBar demo"))

	return container.NewHSplit(sideBar, content)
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
	)
	tabs.SetTabLocation(container.TabLocationLeading)

	myWindow.SetContent(tabs)
	myWindow.ShowAndRun()
}
