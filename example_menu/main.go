// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_menu demonstrates ONE ActionItem tree feeding the
// application's NATIVE menu bar: each top-level group becomes a
// wesktop.ActionableMenu whose *fyne.Menu goes into fyne.NewMainMenu and
// w.SetMainMenu — the standard Fyne menu-rendering path (OS-native bar on
// macOS, the in-window Fyne bar on Windows/Linux). Menu items stay bound to
// the shared items: property updates (rename/disable/hide/state icon) flow
// live; clicking an item invokes its ActionItem.triggered with the live
// state, which the event log echoes.
//
// The menu/ribbon choice is a build-time decision: this example is menus
// only. ActionableMenu keeps its other role — the in-canvas popup menus
// the Ribbon and FlexButton submenus use (see example_ribbon).
//
// Structure and properties are both live (backlog Arc 1 + Arc 2): a structural
// AppendActions/SetActions rebuilds the menu's item tree in place so added
// children appear and removed ones drop out. The native bar is rebuilt only
// when something VISIBLE changes (a structural write, Hide/Show, or a
// rename/disable/state-icon change); a re-publish that changes nothing skips
// the rebuild. (The bar caches each submenu, so a visible change must repaint
// it — a state icon left stale until this was fixed 2026-12-22.)
// isContainer items render a POPULATED submenu (backlog M1 fixed 2026-12-22:
// the View group's Tools entry — flyout submenu on the Fyne bar, a real
// native submenu on macOS), and menu-bound publishes never touch Fyne off the
// UI goroutine now that the listeners marshal through fyne.Do with pending
// coalescing (backlog M4 fixed — see the worker-publish control; the
// ActionableMenu #Threading contract covers the worker-publish boundary).
// (M12 — menu-bar titles blanked by the first publish — fixed 2026-12-21.)
//
// Run natively:
//
//	go run ./example_menu
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
)

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func newEventLog() (*widget.Label, func(string)) {
	l := newWrappedLabel("Open the menu bar and press items, or use the controls.")
	return l, func(msg string) {
		lines := []string{time.Now().Format("15:04:05") + "  " + msg}
		for _, s := range strings.Split(l.Text, "\n") {
			if s != "" && len(lines) < 15 {
				lines = append(lines, s)
			}
		}
		l.SetText(strings.Join(lines, "\n"))
	}
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop native-menu example starting")

	a := app.New()
	w := a.NewWindow("wesktop — native menus from one ActionItem tree")

	logLabel, log := newEventLog()

	// --- The shared ActionItem tree ---------------------------------------

	icon := []fyne.Resource{theme.DocumentIcon()}
	leaf := func(name, desc string) *wesktop.ActionItem {
		return wesktop.NewActionItem(name, desc, false, false, icon, false, false, false, 0,
			func(int) { log("menu action: " + name) }, nil)
	}

	pdf := leaf("Export PDF", "Export as PDF")
	xml := leaf("Export XML", "Export as XML")
	export := wesktop.NewActionItem("Export", "Export formats", false, false,
		[]fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{pdf, xml})
	openItem := leaf("Open", "Open an existing document")
	newItem := leaf("New", "Create a new document")
	fileGroup := wesktop.NewActionItem("File", "File commands", false, false,
		[]fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{newItem, openItem, export})

	// Stateful toggle: two icons, one per state; the click cycles the state.
	toggleItem := wesktop.NewActionItem("Mute", "Toggle audio mute", false, false,
		[]fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()}, false, false, false, 0, nil, nil)
	toggleItem.SetTriggered(func(state int) {
		next := (state + 1) % 2
		toggleItem.SetState(next)
		log("mute state → " + fmt.Sprint(next))
	})
	// isContainer demo (M1 fixed): the submenu content is populated and kept
	// in sync — a flyout submenu on Fyne's bar/popups, a real native submenu
	// on macOS. Non-container groups (File's Export) flatten inline instead.
	tools := wesktop.NewActionItem("Tools", "isContainer submenu", false, true,
		[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{leaf("Reset Layout", "reset the layout"), leaf("Compact Mode", "toggle compact mode")})
	viewGroup := wesktop.NewActionItem("View", "View commands", false, false,
		[]fyne.Resource{theme.ViewRefreshIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{toggleItem, leaf("Zoom", "Reset zoom"), leaf("Fullscreen", "Toggle fullscreen"), tools})

	editGroup := wesktop.NewActionItem("Edit", "Edit commands", false, false,
		[]fyne.Resource{theme.ContentCopyIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{leaf("Cut", "Cut"), leaf("Copy", "Copy"), leaf("Paste", "Paste"),
			leaf("Find", "Find in document"), leaf("Replace", "Replace in document")})

	quitItem := wesktop.NewActionItem("Quit", "Quit this app", false, false,
		[]fyne.Resource{theme.CancelIcon()}, false, false, false, 0,
		func(int) { log("quit"); w.Close() }, nil)
	aboutItem := wesktop.NewActionItem("About", "About this demo", false, false,
		[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0,
		func(int) {
			log("about")
			dialog.ShowInformation("wesktop — native menus",
				"One ActionItem tree feeds every menu bar item\nvia wesktop.ActionableMenu → fyne.NewMainMenu.",
				w)
		}, nil)
	helpGroup := wesktop.NewActionItem("Help", "Help commands", false, false,
		[]fyne.Resource{theme.HelpIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{aboutItem, quitItem})

	root := wesktop.NewActionItem("App", "shared tree", false, false,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{fileGroup, editGroup, viewGroup, helpGroup})

	// --- Native menu bar: one ActionableMenu per group --------------------
	//
	// The group is passed to NewActionableMenu2; a non-container group
	// flattens its children inline (nested groups like Export appear inline
	// in menus — isContainer ones like View/Tools become real submenus). The
	// wrapper's .Menu is the plain *fyne.Menu the platform bar consumes.

	menuOf := func(g *wesktop.ActionItem, title string) *fyne.Menu {
		am := wesktop.NewActionableMenu2(g)
		am.Menu.Label = title
		// The title survives every publish on the shared items (M12 fixed
		// 2026-12-21: the unnamed wrapper no longer clobbers Menu.Label).
		return am.Menu
	}

	w.SetMainMenu(fyne.NewMainMenu(
		menuOf(fileGroup, "File"),
		menuOf(editGroup, "Edit"),
		menuOf(viewGroup, "View"),
		menuOf(helpGroup, "Help"),
	))

	// --- Shared live controls (drive the same items the menu shows) --------

	controls := widget.NewCard("Shared tree controls",
		"these mutate the items the menu bar is built from — property and structural updates both reach the menu live", container.NewHBox(
			container.NewVBox(
				widget.NewLabelWithStyle("Properties", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewButton("Disable Open", func() { openItem.Disable(true); log("Open: Disable(true)") }),
				widget.NewButton("Enable Open", func() { openItem.Disable(false); log("Open: Disable(false)") }),
				widget.NewButton("Hide New", func() { newItem.Hide(true); log("New: Hide(true)") }),
				widget.NewButton("Show New", func() { newItem.Hide(false); log("New: Hide(false)") }),
				widget.NewButton("Rename Open", func() {
					openItem.SetName("Open " + time.Now().Format("15:04:05"))
					log("Open: SetName — reopen the File menu to see it")
				}),
			),
			container.NewVBox(
				widget.NewLabelWithStyle("State & structure", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewButton("Cycle Mute state", func() { toggleItem.SetState((toggleItem.GetState() + 1) % 2) }),
				widget.NewButton("Add 'Late' to File", func() {
					fileGroup.AppendActions(wesktop.NewActionItem("Late", "added late", false, false,
						icon, false, false, false, 0, func(int) { log("triggered: Late") }, nil))
					root.NewDataAvaliable()
					log("AppendActions: 'Late' now reaches the File menu (structural update lands)")
				}),
				widget.NewButton("Async rename Open (worker)", func() {
					// M4: a worker publish never touches Fyne off-UI — the menu
					// listeners marshal through fyne.Do. This is the supported
					// worker shape: ONE publish at a quiet moment. A continuous
					// worker stream should wrap mutate+publish in fyne.Do (see
					// the ActionableMenu #Threading contract). The log line is
					// itself a Fyne mutation, so the example marshals it too.
					go func() {
						time.Sleep(250 * time.Millisecond)
						openItem.SetName("Open (from worker " + time.Now().Format("15:04:05") + ")")
						fyne.Do(func() {
							log("worker published a rename — applied on the UI goroutine via fyne.Do (M4)")
						})
					}()
					log("worker scheduled: the rename lands in ~250ms")
				}),
				widget.NewButton("Replace File children", func() {
					fileGroup.SetActions(newItem, openItem)
					root.NewDataAvaliable()
					log("SetActions: File now shows only New/Open — the Export group dropped out")
				}),
				widget.NewButton("Reset demo state", func() {
					openItem.SetName("Open")
					openItem.Disable(false)
					newItem.Hide(false)
					toggleItem.SetState(0)
					log("controls reset")
				}),
			),
		))

	intro := widget.NewCard("Native menus from one tree",
		"ActionableMenu → fyne.NewMainMenu (the same *fyne.Menu the popup path uses)", newWrappedLabel(
			"Every menu-bar entry is an ActionItem: File/Edit/View/Help wrap one\n"+
				"shared hierarchy through an ActionableMenu per group. On macOS the\n"+
				"bar is the OS-native menu; on Windows/Linux (and WASM) Fyne draws\n"+
				"the bar in the window. Item state stays live: disable/hide/rename\n"+
				"the items below and reopen the menu to watch the menu reflect\n"+
				"them, and click an item to fire its ActionItem.triggered (state\n"+
				"included).\n\n"+
				"Role split by design: ActionableMenu feeds the in-canvas popup menus\n"+
				"(Ribbon/FlexButton submenus — see example_ribbon), while the app menu\n"+
				"bar uses this native fyne.MainMenu path.\n\n"+
				"Structure is live too: 'Add Late' and 'Replace File children' reach\n"+
				"the menu immediately, and the bar repaints only when something\n"+
				"visible changes (structural, hide/show, rename, disable, or a\n"+
				"state icon) — a re-publish that changes nothing is skipped.\n\n"+
				"Arc 2 (2026-12-22):\n"+
				"+ View → Tools is an isContainer submenu — populated, and grow/\n"+
				"  shrink/hide inside it track live (M1 fixed).\n"+
				"+ Cycle Mute state (or click View → Mute) now repaints the bar\n"+
				"  icon — a visible field change forces the rebuild it needs.\n"+
				"+ 'Async rename' publishes from a background goroutine: the menu\n"+
				"  apply marshals onto the UI goroutine via fyne.Do (M4 — one\n"+
				"  publish at a quiet moment; see the ActionableMenu Threading\n"+
				"  contract for worker streams).\n"+
				"+ WASM shows Fyne's in-window bar too (no OS-native bar off macOS);\n"+
				"  mobile has no application menu bar."))

	split := container.NewHSplit(container.NewVBox(controls, intro), container.NewScroll(
		container.NewBorder(widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading,
			fyne.TextStyle{Bold: true}), nil, nil, nil, logLabel)))
	split.Offset = 0.58

	w.SetContent(split)
	w.Resize(fyne.NewSize(1000, 680))
	w.ShowAndRun()
}
