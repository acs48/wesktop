// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

// example_widgets demonstrates custom widgets provided by wesktop.
// Run with: go run main.go

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("WESktop Widget Examples")
	myWindow.Resize(fyne.NewSize(800, 600))

	// --- SizableLabel: label with configurable text size ---
	bigLabel := wesktop.NewSizableLabel(
		"Large SizableLabel",
		36.0,  // text size
		false, // truncate
		true,  // multiline
		theme.Color(theme.ColorNameForeground),
		nil,   // background
		false, // bold is handled by style
		fyne.TextStyle{Bold: true},
		myWindow.Canvas(),
	)

	smallLabel := wesktop.NewSizableLabel(
		"Small SizableLabel",
		14.0,
		false,
		true,
		theme.Color(theme.ColorNameForeground),
		nil,
		false,
		fyne.TextStyle{},
		myWindow.Canvas(),
	)

	// --- FlexButton: customizable button with icon ---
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
		myWindow.Canvas(),
		func(state int) {
			myApp.SendNotification(&fyne.Notification{
				Title:   "FlexButton Tapped",
				Content: "Button was clicked!",
			})
		},
		nil, // refresher
		nil, // tooltip binding (uses popup tooltip instead)
	)

	// --- DateTimePicker: date/time selection ---
	dtPicker := wesktop.NewDateTimePicker(func(t time.Time) {
		myApp.SendNotification(&fyne.Notification{
			Title:   "DateTimePicker",
			Content: t.Format(time.RFC1123),
		})
	})

	// --- ShadowedWidget: content with shadow ---
	shadowed := wesktop.NewShadowedWidget(
		widget.NewLabel("This has a shadow behind it"),
	)

	// --- SideBar: vertical sidebar with mini widgets ---
	sideContent1 := wesktop.NewSizableLabel("Home", 14, false, false,
		theme.Color(theme.ColorNameForeground), nil, false, fyne.TextStyle{}, myWindow.Canvas())
	sideBtn1 := wesktop.NewMiniWidget(
		"Home", false, 40, sideContent1, false, // header, headerOnTop, headerSize, content, shadowed
		false, nil, // showMinimize, onMinimize
		false, nil, // showClose, onClose
		false, nil, nil, // showMove, onMoveUp, onMoveDown
		false, nil, // showMore, onMore
		nil, myWindow.Canvas(), // refresher, canvas
	)

	sideContent2 := wesktop.NewSizableLabel("Settings", 14, false, false,
		theme.Color(theme.ColorNameForeground), nil, false, fyne.TextStyle{}, myWindow.Canvas())
	sideBtn2 := wesktop.NewMiniWidget(
		"Settings", false, 40, sideContent2, false,
		false, nil,
		false, nil,
		false, nil, nil,
		false, nil,
		nil, myWindow.Canvas(),
	)

	sideBar := wesktop.NewSideBar(sideBtn1, sideBtn2)

	// --- Ribbon: ribbon-style toolbar ---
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
	ribbon := wesktop.NewRibbonFromActionItem(rootAction, 60, 20, 2, 2, nil, myWindow)

	// --- MiniWidget standalone: compact widget with header ---
	standaloneContent := canvas.NewRectangle(theme.Color(theme.ColorNameSuccess))
	standaloneContent.SetMinSize(fyne.NewSize(200, 80))
	standaloneMW := wesktop.NewMiniWidget(
		"Standalone", false, 30, standaloneContent, true, // shadowed
		true, nil, // showMinimize
		true, nil, // showClose
		false, nil, nil,
		false, nil,
		nil, myWindow.Canvas(),
	)

	// Build the UI
	mainContent := container.NewVBox(
		widget.NewLabelWithStyle("Widget Examples", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		bigLabel,
		smallLabel,
		flexBtn,
		dtPicker,
		shadowed,
		standaloneMW,
	)

	myWindow.SetContent(container.NewBorder(
		ribbon,  // Top: ribbon
		nil,     // Bottom
		sideBar, // Left: sidebar
		nil,     // Right
		container.NewHSplit(sideBar, mainContent),
	))

	myWindow.ShowAndRun()
}
