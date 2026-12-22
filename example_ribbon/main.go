// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_ribbon demonstrates the Ribbon widget: a toolbar rebuilt
// from an ActionItem hierarchy. It shows the layering rules, popup
// submenus, stateful items, live data updates, the two tooltip paths (one
// per tab) and the ribbon lifecycle (Dispose / rebuild).
//
// Run natively:
//
//	go run ./example_ribbon
//
// Run in the browser (requires the fyne CLI; run from within this folder):
//
//	fyne serve
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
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

// newEventLog returns a label and a logging function that keeps the newest
// message first, capped to a few lines.
func newEventLog() (*widget.Label, func(string)) {
	l := newWrappedLabel("No events yet — use the controls below the ribbon.")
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
	logutil.Info("main", "wesktop Ribbon example starting")

	a := app.New()
	w := a.NewWindow("wesktop — Ribbon examples")

	logLabel, log := newEventLog()

	// A leaf action: tapping it just logs, exactly what a command binding
	// would replace in a real application.
	leaf := func(name, desc string, icon fyne.Resource) *wesktop.ActionItem {
		return wesktop.NewActionItem(name, desc, false, false,
			[]fyne.Resource{icon}, false, false, false, 0, func(int) {
				log("triggered: " + name)
			}, nil)
	}

	// --- Home tab tree (toolTipper nil → 2 s hover popups) -----------------

	openItem := leaf("Open", "Open an existing document", theme.FolderOpenIcon())

	secretItem := wesktop.NewActionItem("Secret", "Hidden until you press Show", false, false,
		[]fyne.Resource{theme.MailComposeIcon()}, false, true, false, 0, func(int) {
			log("you found the Secret action")
		}, nil)

	// Stateful action: two icons, one per state; tapping flips the state.
	muteItem := wesktop.NewActionItem("Mute", "Toggle audio mute", false, false,
		[]fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()}, false, false, false, 0, nil, nil)
	muteItem.SetTriggered(func(state int) {
		next := (state + 1) % 2
		muteItem.SetState(next)
		log("mute state → " + fmt.Sprint(next))
	})

	saveKids := []*wesktop.ActionItem{
		leaf("Save", "Save current document", theme.DocumentSaveIcon()),
		leaf("Save as", "Save under a new name", theme.DocumentIcon()),
		wesktop.NewActionItem("Export", "Export formats", false, true,
			[]fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil,
			[]*wesktop.ActionItem{
				leaf("PDF", "Export as PDF", theme.DocumentIcon()),
				leaf("XML", "Export as XML", theme.ListIcon()),
			}),
	}
	saveGroup := wesktop.NewActionItem("Save", "Save commands", false, true,
		[]fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, nil, saveKids)

	toolsGroup := wesktop.NewActionItem("Tools", "Editing tools", false, true,
		[]fyne.Resource{theme.ContentCopyIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			leaf("Copy", "Copy selection", theme.ContentCopyIcon()),
			leaf("Cut", "Cut selection", theme.ContentCutIcon()),
			leaf("Paste", "Paste selection", theme.ContentPasteIcon()),
			leaf("Refresh", "Refresh view", theme.ViewRefreshIcon()),
			leaf("Info", "Show information", theme.InfoIcon()),
		})

	extrasGroup := wesktop.NewActionItem("Extras", "Extras", false, true,
		[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			secretItem,
			wesktop.NewActionItem("Dead", "A disabled action", false, false,
				[]fyne.Resource{theme.CancelIcon()}, true, false, false, 0, func(int) {
					log("a disabled action never fires")
				}, nil),
		})

	homeRoot := wesktop.NewActionItem("Home", "Home tab", false, true,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			leaf("New", "Create a new document", theme.DocumentCreateIcon()),
			openItem,
			saveGroup,
			wesktop.NewActionItem("Audio", "Audio state", false, true,
				[]fyne.Resource{theme.VolumeUpIcon()}, false, false, false, 0, nil,
				[]*wesktop.ActionItem{muteItem}),
			toolsGroup,
			extrasGroup,
		})

	// --- File tab tree (ToolTipper binding → descriptions in status bar) ---

	checkItem := wesktop.NewActionItem("Check", "A two-state check action", false, false,
		[]fyne.Resource{theme.CheckButtonFillIcon(), theme.CheckButtonCheckedIcon()}, false, false, false, 0, nil, nil)
	checkItem.SetTriggered(func(state int) {
		next := (state + 1) % 2
		checkItem.SetState(next)
		log("check state → " + fmt.Sprint(next))
	})

	fileRoot := wesktop.NewActionItem("File", "File tab", false, true,
		[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			checkItem,
			wesktop.NewActionItem("Import", "Import from", false, true,
				[]fyne.Resource{theme.MediaPhotoIcon()}, false, false, false, 0, nil,
				[]*wesktop.ActionItem{
					leaf("Camera", "Import from camera", theme.MediaPhotoIcon()),
					leaf("Storage", "Import from storage", theme.StorageIcon()),
				}),
			leaf("Print", "Print current document", theme.DocumentPrintIcon()),
		})

	// --- Ribbons ------------------------------------------------------------

	newHomeRibbon := func() *wesktop.Ribbon {
		return wesktop.NewRibbonFromActionItem(homeRoot, 76., 20., 3, 3, nil, w)
	}
	ribHome := newHomeRibbon()
	homeHost := container.NewStack(ribHome)

	toolTip := binding.NewString()
	statusLabel := widget.NewLabel("")
	statusLabel.Bind(toolTip)
	ribFile := wesktop.NewRibbonFromActionItem(fileRoot, 76., 20., 3, 3, toolTip, w)

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("Home", theme.HomeIcon(), container.NewHScroll(homeHost)),
		container.NewTabItemWithIcon("File", theme.FolderOpenIcon(), container.NewHScroll(ribFile)),
	)

	// --- Live-update controls ------------------------------------------------

	intro := widget.NewCard("Ribbon", "a toolbar rebuilt from an ActionItem hierarchy", newWrappedLabel(
		"The Ribbon listens to the root ActionItem; the rebuild is gated on a\n"+
			"structural revision, so only a structural root publish (SetActions/\n"+
			"AppendActions somewhere in the tree) rebuilds the whole MiniWidget/\n"+
			"FlexButton subtree. Property setters (SetName, SetDescription, SetState,\n"+
			"Disable, Hide) update the bound widgets in place and a root publish with\n"+
			"no structural change is a no-op for the bar.\n\n"+
			"Layering: every root child becomes a MiniWidget; sub-items that are\n"+
			"containers (or exceed the 'lines' threshold) render as buttons with\n"+
			"a popup submenu — see Save/Export and Import here.\n\n"+
			"Tooltips: the Home tab uses the 2 s hover popup (toolTipper nil);\n"+
			"the File tab routes descriptions to the status bar via a ToolTipper\n"+
			"binding. See example_flexbutton for the FlexButton widget itself.\n\n"+
			"Ownership: the Ribbon disposes its outgoing subtree on every rebuild;\n"+
			"call Ribbon.Dispose() when you detach it for good (try it below)."))

	extra := leaf("Late", "Added at runtime", theme.MediaRecordIcon())
	controls := widget.NewCard("Live updates", "structural changes also call root.NewDataAvaliable() to rebuild the bar", container.NewHBox(
		container.NewVBox(
			widget.NewLabelWithStyle("Structure", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewButton("Add action to Save", func() {
				saveGroup.AppendActions(extra)
				homeRoot.NewDataAvaliable()
				log("AppendActions('Late') + root publish")
			}),
			widget.NewButton("Shrink Save group", func() {
				saveGroup.SetActions(saveKids[:2]...)
				homeRoot.NewDataAvaliable()
				log("SetActions(Save, Save as) — Export removed")
			}),
			widget.NewButton("Restore Save group", func() {
				saveGroup.SetActions(saveKids...)
				homeRoot.NewDataAvaliable()
				log("SetActions(Save, Save as, Export)")
			}),
			widget.NewButton("Rename Tools group", func() {
				toolsGroup.SetName("Tools " + time.Now().Format("15:04:05"))
				log("SetName on Tools group")
			}),
		),
		container.NewVBox(
			widget.NewLabelWithStyle("Properties", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewButton("Disable Open", func() { openItem.Disable(true); log("Open: Disable(true)") }),
			widget.NewButton("Enable Open", func() { openItem.Disable(false); log("Open: Disable(false)") }),
			widget.NewButton("Show Secret", func() { secretItem.Hide(false); log("Secret: Hide(false)") }),
			widget.NewButton("Hide Secret", func() { secretItem.Hide(true); log("Secret: Hide(true)") }),
			widget.NewButton("Force mute → 1", func() { muteItem.SetState(1); log("mute state forced → 1") }),
			widget.NewButton("Force mute → 0", func() { muteItem.SetState(0); log("mute state forced → 0") }),
		),
		container.NewVBox(
			widget.NewLabelWithStyle("Lifecycle", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewButton("Dispose Home ribbon", func() {
				ribHome.Dispose()
				log("Dispose(): outgoing subtree released, no rebuild on publish anymore")
			}),
			widget.NewButton("Rebuild Home ribbon", func() {
				homeHost.RemoveAll()
				ribHome = newHomeRibbon()
				homeHost.Add(ribHome)
				log("a fresh Ribbon listening to the same ActionItem tree")
			}),
		),
	))

	sections := container.NewVBox(tabs, controls, intro)

	logPanel := container.NewBorder(
		widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, logLabel)

	split := container.NewHSplit(container.NewScroll(sections), container.NewScroll(logPanel))
	split.Offset = 0.72

	statusBar := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle("Tooltip binding:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, statusLabel)

	w.SetContent(container.NewBorder(nil, statusBar, nil, nil, split))
	w.Resize(fyne.NewSize(1100, 700))
	w.ShowAndRun()
}
