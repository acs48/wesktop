// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

// example_layouts demonstrates all custom layouts provided by wesktop.
// Run with: go run main.go

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("WESktop Layout Examples")
	myWindow.Resize(fyne.NewSize(800, 700))

	// --- PaddedBox: object 0 fills, object 1 centered with padding ---
	paddedBox := container.New(&wesktop.PaddedBox{},
		canvas.NewRectangle(theme.Color(theme.ColorNameButton)),
		widget.NewLabel("Centered with padding"),
	)

	// --- MaxMinBox: object 0 fills, object 1 at MinSize centered ---
	maxMinBox := container.New(&wesktop.MaxMinBox{},
		canvas.NewRectangle(theme.Color(theme.ColorNameSuccess)),
		widget.NewLabel("At MinSize"),
	)

	// --- MaxMaxBox: both fill container ---
	maxMaxBox := container.New(&wesktop.MaxMaxBox{},
		canvas.NewRectangle(theme.Color(theme.ColorNameWarning)),
		widget.NewLabel("Both fill"),
	)

	// --- ShadowedLayout: content with shadow offset (object 0 = shadow, object 1 = content) ---
	shadowedBox := container.New(&wesktop.ShadowedLayout{},
		canvas.NewRectangle(theme.ShadowColor()),
		widget.NewLabel("Shadowed content"),
	)

	// --- EquallySpacedPaddedHBox: equal width with padding ---
	eqHBox := container.New(&wesktop.EquallySpacedPaddedHBox{},
		widget.NewLabel("1"),
		widget.NewLabel("2"),
		widget.NewLabel("3"),
		widget.NewLabel("4"),
	)

	// --- EquallySpacedPaddedVBox: equal height with padding ---
	eqVBox := container.New(&wesktop.EquallySpacedPaddedVBox{},
		widget.NewLabel("A"),
		widget.NewLabel("B"),
		widget.NewLabel("C"),
	)

	// --- ExpandingFirstUnpaddedHBox: first object expands ---
	expHBox := container.New(&wesktop.ExpandingFirstUnpaddedHBox{},
		widget.NewLabel("Expanding first"),
		widget.NewLabel("Fixed"),
	)

	// --- GiveUpLastExpandingUnpaddedHBox: last object is sacrificed ---
	giveUpHBox := container.New(&wesktop.GiveUpLastExpandingUnpaddedHBox{},
		widget.NewLabel("Expands"),
		widget.NewLabel("Sacrificed"),
	)

	// Build the UI
	row1 := container.New(layout.NewGridLayout(2),
		container.NewVBox(widget.NewLabel("PaddedBox"), paddedBox),
		container.NewVBox(widget.NewLabel("MaxMinBox"), maxMinBox),
	)

	row2 := container.New(layout.NewGridLayout(2),
		container.NewVBox(widget.NewLabel("MaxMaxBox"), maxMaxBox),
		container.NewVBox(widget.NewLabel("ShadowedLayout"), shadowedBox),
	)

	row3 := container.New(layout.NewGridLayout(2),
		container.NewVBox(widget.NewLabel("EquallySpacedPaddedHBox"), eqHBox),
		container.NewVBox(widget.NewLabel("EquallySpacedPaddedVBox"), eqVBox),
	)

	row4 := container.New(layout.NewGridLayout(2),
		container.NewVBox(widget.NewLabel("ExpandingFirstUnpaddedHBox"), expHBox),
		container.NewVBox(widget.NewLabel("GiveUpLastExpandingUnpaddedHBox"), giveUpHBox),
	)

	myWindow.SetContent(container.NewScroll(
		container.NewVBox(
			widget.NewLabelWithStyle("Custom Layout Examples", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			row1, row2, row3, row4,
		),
	))

	myWindow.ShowAndRun()
}
