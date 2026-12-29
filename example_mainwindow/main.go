// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// example_mainwindow is the dedicated miniapp for the MainWindow shell — the
// interactive twin of the mainwindow_app_test.go suite. What to watch:
//
//   - TOP RIBBON: the Home ribbon is built from an ActionItem tree; hover any
//     button and its description lands in the BOTTOM STATUS BAR (the
//     toolTipper wiring — the shell hands the ribbon its StatusString).
//   - LEFT TAB "Ops": three MiniWidget panels on the SideBar rail. Add/Remove
//     them through the handle: removing the LAST panel hides the rail, adding
//     one brings it back (visibility follows the panel set). Remove detaches
//     BEFORE disposing — the ownership contract.
//   - LEFT TAB "Rail": starts with NO panels, so its rail is hidden. Adding
//     the first panel makes the rail (and the divider) appear.
//   - RAIL WIDTH: the SetOffset buttons retune the split — a raw Offset
//     field write would only apply on the next relayout.
//   - BOTTOM BAR: the "Run worker" button updates SetStatus/SetProgress from
//     a plain goroutine — zero fyne.Do in this file (the binding marshals the
//     refresh; the shell's one any-goroutine-safe surface).
//   - GUARDS: the nil-tab and duplicate-replace buttons demonstrate the
//     fail-fast panics (caught and logged, not fatal).
package main

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))

	a := app.New()
	mw := wesktop.NewMainWindow(a, "wesktop — MainWindow miniapp")

	logLabel := widget.NewLabel("Welcome. Hover a ribbon button (its description shows in the " +
		"status bar), then try the buttons. Every action also lands here.")
	logLabel.Wrapping = fyne.TextWrapWord
	logLine := func(format string, args ...any) {
		s := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
		lines := append([]string{s}, strings.Split(logLabel.Text, "\n")...)
		if len(lines) > 16 {
			lines = lines[:16]
		}
		logLabel.SetText(strings.Join(lines, "\n"))
		mw.SetMessage(strings.SplitN(s, "  ", 2)[1])
	}

	var opsTab *wesktop.LeftTab // referenced by ribbon callbacks, built below
	var railTab *wesktop.LeftTab
	opsPanels := []*wesktop.MiniWidget{}

	panel := func(name string) *wesktop.MiniWidget {
		return wesktop.NewMiniWidget(name, true, 30, widget.NewLabel("content of "+name), false,
			true, nil, false, nil, true, nil, nil, false, nil, nil, mw.Window.Canvas())
	}

	// --- ribbon: Home (hover its buttons: descriptions go to the status bar)
	home := wesktop.NewActionItem("Home", "Home ribbon", false, false,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("File", "File operations", false, true,
				[]fyne.Resource{theme.FolderIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
					wesktop.NewActionItem("New", "New file — sets the message bar", true, false,
						[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0,
						func(int) { mw.SetStatus("ribbon action: New") }, nil),
					wesktop.NewActionItem("Open", "Open file — sets the message bar", true, false,
						[]fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0,
						func(int) { mw.SetStatus("ribbon action: Open") }, nil),
					wesktop.NewActionItem("Save", "Save file — sets the message bar", true, false,
						[]fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0,
						func(int) { mw.SetStatus("ribbon action: Save") }, nil),
				}),
			wesktop.NewActionItem("Toggles", "Move buttons on the Ops rail", false, true,
				[]fyne.Resource{theme.ViewRefreshIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
					wesktop.NewActionItem("Move ON", "EnableMoveWidget(true) on the Ops rail", true, false,
						[]fyne.Resource{theme.MediaPlayIcon()}, false, false, false, 0,
						func(int) { opsTab.Sidebar.EnableMoveWidget(true); logLine("ribbon: EnableMoveWidget(true)") }, nil),
					wesktop.NewActionItem("Move OFF", "EnableMoveWidget(false) on the Ops rail", true, false,
						[]fyne.Resource{theme.MediaStopIcon()}, false, false, false, 0,
						func(int) { opsTab.Sidebar.EnableMoveWidget(false); logLine("ribbon: EnableMoveWidget(false)") }, nil),
				}),
		})
	homeRibbon := wesktop.NewRibbonFromActionItem(home, 60, 20, 2, 2, mw.StatusString, mw.Window)
	mw.AddRibbonTab(homeRibbon.GetTabItem())

	help := wesktop.NewActionItem("Help", "Help ribbon", false, false,
		[]fyne.Resource{theme.HelpIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("About", "About the demo — sets the status bar", true, false,
				[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0,
				func(int) { mw.SetStatus("MainWindow miniapp — a personal project, as-is") }, nil),
		})
	helpRibbon := wesktop.NewRibbonFromActionItem(help, 60, 20, 2, 2, mw.StatusString, mw.Window)
	helpTab := helpRibbon.GetTabItem()
	tempTab := container.NewTabItem("Temp", widget.NewLabel("a plain TabItem — ribbons are not mandatory here"))

	// --- left tab "Ops": panels + the shell-management buttons
	addPanel := widget.NewButton("Add panel", func() {
		p := panel(fmt.Sprintf("Panel %d", len(opsPanels)+1))
		opsPanels = append(opsPanels, p)
		opsTab.Sidebar.AddWidget(p)
		logLine("AddWidget — rail shows itself if it was empty")
	})
	removePanel := widget.NewButton("Remove last", func() {
		if len(opsPanels) == 0 {
			logLine("no panels to remove — the rail is already hidden")
			return
		}
		p := opsPanels[len(opsPanels)-1]
		opsPanels = opsPanels[:len(opsPanels)-1]
		opsTab.Sidebar.RemoveWidget(p) // detach FIRST…
		p.Dispose()                    // …then dispose (caller-owned contract)
		logLine("RemoveWidget + Dispose — removing the LAST panel hides the rail")
	})
	moveChk := widget.NewCheck("Enable move buttons", func(on bool) {
		if opsTab == nil {
			return // SetChecked during build fires once before the handle exists
		}
		opsTab.Sidebar.EnableMoveWidget(on)
		logLine("EnableMoveWidget(%v)", on)
	})
	moveChk.SetChecked(true)
	workerRunning := &atomic.Bool{}
	workerBtn := widget.NewButton("Run worker (progress from a goroutine)", func() {
		if !workerRunning.CompareAndSwap(false, true) {
			logLine("worker already running")
			return
		}
		go func() {
			for i := 1; i <= 20; i++ {
				mw.SetProgress(float64(i) / 20) // ANY-goroutine safe: the
				mw.SetStatus(fmt.Sprintf("worker goroutine tick %d/20", i))
				time.Sleep(150 * time.Millisecond) // binding marshals the
			}
			mw.SetStatus("worker done — no fyne.Do was written in this file")
			workerRunning.Store(false)
		}()
		logLine("worker started — watch the status/progress bar update from a goroutine")
	})
	resetBtn := widget.NewButton("Reset bar", func() {
		mw.SetStatus("")
		mw.SetMessage("")
		mw.SetProgress(0)
		logLine("status/message/progress cleared")
	})
	rail25 := widget.NewButton("Rail 25%", func() {
		opsTab.Split.SetOffset(0.25) // SetOffset, NOT the raw Offset field
		logLine("Split.SetOffset(0.25) — rail narrows, content grows")
	})
	rail50 := widget.NewButton("Rail 50%", func() {
		opsTab.Split.SetOffset(0.5)
		logLine("Split.SetOffset(0.5) — back to the default")
	})
	addHelp := widget.NewButton("Add Help ribbon tab", func() {
		mw.AddRibbonTab(helpTab)
		logLine("AddRibbonTab(Help) — second ribbon tab on top")
	})
	replaceHelp := widget.NewButton("Replace Help→Temp", func() {
		mw.ReplaceRibbonTab(helpTab, tempTab)
		logLine("ReplaceRibbonTab — position kept, Help stays caller-owned")
	})
	removeTemp := widget.NewButton("Remove Temp tab", func() {
		mw.RemoveRibbonTab(tempTab)
		logLine("RemoveRibbonTab(Temp) — the shell disposes nothing")
	})
	nilGuard := widget.NewButton("Try AddRibbonTab(nil)", func() {
		defer func() {
			if r := recover(); r != nil {
				logLine("guard panic (recovered): %v", r)
			}
		}()
		mw.AddRibbonTab(nil)
		logLine("NO panic — unexpected")
	})
	dupGuard := widget.NewButton("Try replace with a tab already present", func() {
		defer func() {
			if r := recover(); r != nil {
				logLine("guard panic (recovered): %v", r)
			}
		}()
		mw.ReplaceRibbonTab(tempTab, homeRibbon.GetTabItem())
		logLine("NO panic — unexpected")
	})

	opsControls := container.NewVScroll(container.NewVBox(
		widget.NewLabel("The rail beside me is managed through the LeftTab handle:"),
		container.NewHBox(addPanel, removePanel),
		moveChk,
		container.NewHBox(rail25, rail50),
		widget.NewSeparator(),
		container.NewHBox(addHelp, replaceHelp, removeTemp),
		container.NewHBox(workerBtn, resetBtn),
		container.NewHBox(nilGuard, dupGuard),
		widget.NewSeparator(),
		logLabel,
	))
	opsTab = mw.AddLeftTab("Ops", theme.SettingsIcon(),
		[]*wesktop.MiniWidget{panel("Home"), panel("Settings"), panel("Profile")}, opsControls)

	// --- left tab "Rail": empty rail -> hidden rail; first panel -> visible
	railPanels := []*wesktop.MiniWidget{}
	railAdd := widget.NewButton("Add first panel", func() {
		p := panel("Rail panel")
		railPanels = append(railPanels, p)
		railTab.Sidebar.AddWidget(p)
		logLine("first panel added — this rail was EMPTY and hidden; it should appear now")
	})
	railRemove := widget.NewButton("Remove it", func() {
		if len(railPanels) == 0 {
			logLine("rail already empty (and hidden)")
			return
		}
		p := railPanels[0]
		railPanels = railPanels[:0]
		railTab.Sidebar.RemoveWidget(p)
		p.Dispose()
		logLine("last panel removed — the rail should be GONE and the content full-width")
	})
	selectOps := widget.NewButton("Select 'Ops' tab", func() {
		mw.SelectLeftTab(opsTab.TabItem)
		logLine("SelectLeftTab via the handle's TabItem")
	})
	removeRailTab := widget.NewButton("Remove the 'Rail' tab", func() {
		mw.RemoveLeftTab(railTab.TabItem)
		logLine("RemoveLeftTab — tab, rail and content stay caller-owned")
	})
	railControls := container.NewVScroll(container.NewVBox(
		widget.NewLabel("This tab started with NO panels, so its rail is hidden —"),
		widget.NewLabel("rail visibility follows the panel set. Watch the divider too."),
		container.NewHBox(railAdd, railRemove),
		widget.NewSeparator(),
		container.NewHBox(selectOps, removeRailTab),
	))
	railTab = mw.AddLeftTab("Rail", theme.ViewRefreshIcon(), nil, railControls)

	mw.SetStatus("ready — hover the ribbon buttons")
	mw.Window.Resize(fyne.NewSize(1050, 660))
	mw.ShowAndRun()
}
