// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_app is the single unified demo: a wesktop MainWindow shell whose
// left tabs host the seven published examples (Widgets, Layouts, Searchable,
// FormGen, Worker, Platform, Shell). One binary, one download, one page for
// the whole toolkit — the WASM site serves it directly. Each tab builder is
// ported from its standalone example (kept faithful, identifiers namespaced
// per file); the "Shell" tab runs the shell-management interactions against
// THIS window, because this window IS the shell.
//
// Run natively:  go run ./example_app
// Run in the browser: fyne serve (from this folder)
package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

// heading / newWrappedLabel are the small shared widget helpers of this
// package (the standalone examples each carried their own copy).
func heading(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop unified app demo starting")

	a := app.New()
	mw := wesktop.NewMainWindow(a, "wesktop — unified examples")

	// Home ribbon doubles as the hover→status-bar showcase: every button's
	// ActionItem description lands in the shell's bottom status bar.
	home := wesktop.NewActionItem("Home", "Home ribbon", false, false,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("About", "wesktop — a personal project, shipped as-is", true, false,
				[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0,
				func(int) { mw.SetStatus("wesktop — UI toolkit on Fyne v2.7 — pick a tab on the left") }, nil),
			wesktop.NewActionItem("Source", "opens nothing — a ribbon action placeholder", true, false,
				[]fyne.Resource{theme.MailComposeIcon()}, false, false, false, 0,
				func(int) { mw.SetStatus("source: github.com/acs48/wesktop") }, nil),
		})
	homeRibbon := wesktop.NewRibbonFromActionItem(home, 60, 20, 2, 2, mw.StatusString, mw.Window)
	mw.AddRibbonTab(homeRibbon.GetTabItem())

	w := mw.Window
	mw.AddLeftTab("Widgets", theme.ListIcon(), nil, buildWidgetsTab(w))
	mw.AddLeftTab("Layouts", theme.GridIcon(), nil, buildLayoutsTab(w))
	mw.AddLeftTab("Searchable", theme.SearchIcon(), nil, buildLsTab(w))
	mw.AddLeftTab("FormGen", theme.DocumentCreateIcon(), nil, buildFormgenTab(w))
	mw.AddLeftTab("Worker", theme.HistoryIcon(), nil, buildWorkerTab(w))
	mw.AddLeftTab("Platform", theme.StorageIcon(), nil, buildPlatformTab(w))

	// The Shell tab starts empty (its rail hidden — the panel-set visibility
	// policy) and is filled after AddLeftTab so its buttons can hold the
	// LeftTab handle they manage.
	shellContent := container.NewVBox()
	shellHandle := mw.AddLeftTab("Shell", theme.ViewRefreshIcon(), nil, shellContent)
	buildShellTab(shellContent, mw, homeRibbon.GetTabItem(), shellHandle)

	mw.SetStatus("ready — pick a tab on the left, hover the ribbon")
	mw.Window.Resize(fyne.NewSize(1200, 760))
	mw.ShowAndRun()
}
