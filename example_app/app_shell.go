// Ported from example_mainwindow — but RUN ON THE HOST SHELL: this window IS
// the MainWindow, so the shell-management interactions (ribbon add/replace/
// remove + guard panics, the SideBar rail lifecycle on this tab's own rail,
// the any-goroutine status/progress surface) operate on the real shell the
// whole demo is living in. Interactive twin of mainwindow_app_test.go.
package main

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

// buildShellTab fills hostContent (already installed as this LeftTab's
// content) with the shell demo wired against mw; homeTab is the host's
// ribbon tab used by the duplicate-replace guard demo; tab is the handle of
// THIS LeftTab (the rail management target).
func buildShellTab(hostContent *fyne.Container, mw *wesktop.MainWindow, homeTab *container.TabItem, tab *wesktop.LeftTab) {
	host := mw.Window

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

	shellTab := tab // the caller passes the handle obtained from AddLeftTab
	shellPanels := []*wesktop.MiniWidget{}

	panel := func(name string) *wesktop.MiniWidget {
		return wesktop.NewMiniWidget(name, true, 30, widget.NewLabel("content of "+name), false,
			true, nil, false, nil, true, nil, nil, false, nil, nil, host.Canvas())
	}

	help := wesktop.NewActionItem("Help", "Help ribbon", false, false,
		[]fyne.Resource{theme.HelpIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("About", "About the demo — sets the status bar", true, false,
				[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0,
				func(int) { mw.SetStatus("unified demo — a personal project, as-is") }, nil),
		})
	helpRibbon := wesktop.NewRibbonFromActionItem(help, 60, 20, 2, 2, mw.StatusString, host)
	helpTab := helpRibbon.GetTabItem()
	tempTab := container.NewTabItem("Temp", widget.NewLabel("a plain TabItem — ribbons are not mandatory here"))

	addPanel := widget.NewButton("Add panel", func() {
		p := panel(fmt.Sprintf("Panel %d", len(shellPanels)+1))
		shellPanels = append(shellPanels, p)
		shellTab.Sidebar.AddWidget(p)
		logLine("AddWidget — this rail was EMPTY and hidden; it should appear now")
	})
	removePanel := widget.NewButton("Remove last", func() {
		if len(shellPanels) == 0 {
			logLine("no panels to remove — the rail is already hidden")
			return
		}
		p := shellPanels[len(shellPanels)-1]
		shellPanels = shellPanels[:len(shellPanels)-1]
		shellTab.Sidebar.RemoveWidget(p) // detach FIRST…
		p.Dispose()                      // …then dispose (caller-owned contract)
		logLine("RemoveWidget + Dispose — removing the LAST panel hides the rail")
	})
	moveChk := widget.NewCheck("Enable move buttons", func(on bool) {
		if shellTab == nil {
			return // defensive parity with the standalone example's build-time fire
		}
		shellTab.Sidebar.EnableMoveWidget(on)
		logLine("EnableMoveWidget(%v)", on)
	})
	moveChk.SetChecked(true) // handle already exists here — fires once, safely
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
		shellTab.Split.SetOffset(0.25) // SetOffset, NOT the raw Offset field
		logLine("Split.SetOffset(0.25) — rail narrows, content grows")
	})
	rail50 := widget.NewButton("Rail 50%", func() {
		shellTab.Split.SetOffset(0.5)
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
		mw.ReplaceRibbonTab(tempTab, homeTab)
		logLine("NO panic — unexpected")
	})

	hostContent.Add(widget.NewLabel("You are INSIDE a wesktop MainWindow shell — this tab manages it directly:"))
	hostContent.Add(container.NewHBox(addPanel, removePanel))
	hostContent.Add(moveChk)
	hostContent.Add(container.NewHBox(rail25, rail50))
	hostContent.Add(widget.NewSeparator())
	hostContent.Add(container.NewHBox(addHelp, replaceHelp, removeTemp))
	hostContent.Add(container.NewHBox(workerBtn, resetBtn))
	hostContent.Add(container.NewHBox(nilGuard, dupGuard))
	hostContent.Add(widget.NewSeparator())
	hostContent.Add(logLabel)
}
