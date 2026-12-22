// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_menu demonstrates ONE ActionItem tree feeding the
// application's NATIVE menu bar: each top-level group becomes a
// wesktop.ActionableMenu2 whose *fyne.Menu goes into fyne.NewMainMenu and
// w.SetMainMenu — the standard Fyne menu-rendering path (OS-native bar on
// macOS, the in-window Fyne bar on Windows/Linux). Menu items stay bound to
// the shared items: property updates (rename/disable/hide/state icon) flow
// live; clicking an item invokes its ActionItem.triggered with the live
// state, which the event log echoes.
//
// The menu/ribbon choice is a build-time decision: this example is menus
// only. ActionableMenu2 keeps its other role — the in-canvas popup menus
// the Ribbon and FlexButton submenus use (see example_ribbon).
//
// Structure and properties are both live (backlog Arc 1): a structural
// AppendActions/SetActions rebuilds the menu's item tree in place so added
// children appear and removed ones drop out. The native bar is torn down only
// when the item SET changes (a structural write, or Hide/Show); a rename/
// disable/state press mutates the shared item live and skips the bar rebuild.
// One honest gap stays for Arc 2:
// M1 — isContainer items would render an empty submenu (this tree uses
// non-container groups, whose children flatten inline in menus).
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
	viewGroup := wesktop.NewActionItem("View", "View commands", false, false,
		[]fyne.Resource{theme.ViewRefreshIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{toggleItem, leaf("Zoom", "Reset zoom"), leaf("Fullscreen", "Toggle fullscreen")})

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
				"One ActionItem tree feeds every menu bar item\nvia wesktop.ActionableMenu2 → fyne.NewMainMenu.",
				w)
		}, nil)
	helpGroup := wesktop.NewActionItem("Help", "Help commands", false, false,
		[]fyne.Resource{theme.HelpIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{aboutItem, quitItem})

	root := wesktop.NewActionItem("App", "shared tree", false, false,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{fileGroup, editGroup, viewGroup, helpGroup})

	// --- Native menu bar: one ActionableMenu2 per group --------------------
	//
	// The group is passed to NewActionableMenu2; a non-container group
	// flattens its children inline (nested groups like Export appear inline
	// in menus today — M1 keeps isContainer submenus empty). The wrapper's
	// .Menu is the plain *fyne.Menu the platform bar consumes.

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
		"ActionableMenu2 → fyne.NewMainMenu (the same *fyne.Menu the popup path uses)", newWrappedLabel(
			"Every menu-bar entry is an ActionItem: File/Edit/View/Help wrap one\n"+
				"shared hierarchy through an ActionableMenu2 per group. On macOS the\n"+
				"bar is the OS-native menu; on Windows/Linux Fyne draws the bar in\n"+
				"the window. Item state stays live: disable/hide/rename the items\n"+
				"below and reopen the menu to watch the menu reflect them, and click\n"+
				"an item to fire its ActionItem.triggered (state included).\n\n"+
				"Role split by design: ActionableMenu2 feeds the in-canvas popup menus\n"+
				"(Ribbon/FlexButton submenus — see example_ribbon), while the app menu\n"+
				"bar uses this native fyne.MainMenu path.\n\n"+
				"Structure is live too (backlog Arc 1): 'Add Late' and 'Replace File\n"+
				"children' above reach the menu immediately, and the bar is torn down\n"+
				"only when the item set changes (structural edits or hide/show) — a\n"+
				"rename/disable/state press updates live without rebuilding the bar.\n"+
				"Still open for Arc 2:\n"+
				"+ M1  — isContainer groups would show an EMPTY submenu; this tree\n"+
				"  uses non-container groups, which flatten their children inline.\n"+
				"+ WASM/mobile have no application menu bar — run this natively."))

	split := container.NewHSplit(container.NewVBox(controls, intro), container.NewScroll(
		container.NewBorder(widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading,
			fyne.TextStyle{Bold: true}), nil, nil, nil, logLabel)))
	split.Offset = 0.58

	w.SetContent(split)
	w.Resize(fyne.NewSize(1000, 680))
	w.ShowAndRun()
}
