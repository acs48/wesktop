// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_flexbutton is a manual harness for the FlexButton tooltip
// behavior and its resource lifetime (backlog item P0-2).
//
// Run: go run ./example_flexbutton
package main

import (
	"fmt"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func leaf(name, desc string, icon fyne.Resource) *wesktop.ActionItem {
	return wesktop.NewActionItem(name, desc, false, false,
		[]fyne.Resource{icon}, false, false, false, 0, func(int) {}, nil)
}

func main() {
	a := app.New()
	w := a.NewWindow("wesktop — P0-2 FlexButton tooltip/leak demo")

	root := wesktop.NewActionItem("Home", "Home ribbon tab", false, true,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			leaf("New", "Create a new document", theme.DocumentCreateIcon()),
			leaf("Open", "Open an existing document", theme.FolderOpenIcon()),
			wesktop.NewActionItem("Tools", "Tool actions", false, true,
				[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
				[]*wesktop.ActionItem{
					leaf("Save", "Save current document", theme.DocumentSaveIcon()),
					leaf("Print", "Print current document", theme.DocumentPrintIcon()),
					leaf("Copy", "Copy selection", theme.ContentCopyIcon()),
				}),
		})

	// toolTipper nil → the popup-tooltip path (the P0-2 one).
	ribbon := wesktop.NewRibbonFromActionItem(root, 60., 20., 2, 2, nil, w)
	tabs := container.NewAppTabs(ribbon.GetTabItem())

	metrics := newWrappedLabel("metrics: initializing…")
	disabled := false
	published := 0

	controls := container.NewVBox(
		widget.NewLabelWithStyle("Live process metrics", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		metrics,
		widget.NewButton("Publish root state (rebuilds ribbon once)", func() {
			published++
			root.SetState(published % 2)
		}),
		widget.NewButton("Publish 10x (fast leak demo)", func() {
			for i := 0; i < 10; i++ {
				published++
				root.SetState(published % 2)
			}
		}),
		widget.NewButton("Toggle root disabled (rebuilds ribbon)", func() {
			disabled = !disabled
			root.Disable(disabled)
		}),
	)

	brief := widget.NewCard("Manual checks (hover the ribbon buttons)", "", newWrappedLabel(
		"1. Hover any ribbon icon for >= 2 s.\n"+
			"   BEFORE fix: the tooltip DOES appear (the ribbon layout hides\n"+
			"   the label, opening the timer gate) — but it is driven by a\n"+
			"   per-button goroutine touching shared state off the UI thread\n"+
			"   (data races: mRelPos and PopUp state, see go test -race).\n"+
			"   AFTER fix: identical behavior with no goroutines and no races.\n\n"+
			"2. Click 'Publish 10x' a few times.\n"+
			"   BEFORE fix: 'goroutines' climbs by ~5 per rebuild and never\n"+
			"   comes back down — one leaked tooltip goroutine per button.\n"+
			"   AFTER fix: the counter stays flat (±1 for this demo's own\n"+
			"   metrics goroutine) across any number of publishes.\n\n"+
			"3. Keep hovering while clicking publish.\n"+
			"   Automated: go test -race -run TestP02 .\n"+
			"   (leak/dispose/tooltip tests are expected RED until the fix)."))

	content := container.NewHSplit(
		container.NewBorder(tabs, nil, nil, nil, container.NewPadded(brief)),
		container.NewScroll(controls),
	)
	content.Offset = 0.68
	w.SetContent(content)

	go func() {
		tick := time.NewTicker(500 * time.Millisecond)
		for range tick.C {
			g := runtime.NumGoroutine()
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			fyne.Do(func() {
				metrics.SetText(fmt.Sprintf(
					"goroutines: %d\nheap alloc: %.1f MiB\nsys mem: %.1f MiB",
					g, float64(ms.HeapAlloc)/1048576., float64(ms.Sys)/1048576.))
			})
		}
	}()

	w.Resize(fyne.NewSize(1050, 680))
	w.ShowAndRun()
}
