// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_flexbutton showcases the FlexButton widget: layout
// variants, per-state icons, ActionItem data binding and the two tooltip
// paths (hover popup and a ToolTipper binding routed to the status bar).
//
// Run natively:
//
//	go run ./example_flexbutton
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

const (
	fullH  = 60.
	horizH = 40.
	textH  = 20.
)

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// newEventLog returns a label and a logging function that keeps the newest
// message first, capped to a few lines.
func newEventLog() (*widget.Label, func(string)) {
	l := newWrappedLabel("No events yet — tap a button.")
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
	logutil.Info("main", "wesktop FlexButton example starting")

	a := app.New()
	w := a.NewWindow("wesktop — FlexButton examples")
	mCanvas := w.Canvas()

	logLabel, log := newEventLog()

	intro := widget.NewCard("FlexButton", "a flexible icon/text button — the building block of Ribbon and MiniWidget", newWrappedLabel(
		"A FlexButton shows one text and one icon at a time: every icon passed at\n"+
			"construction stands for one integer state, and the icon matching the\n"+
			"current state is the visible one.\n\n"+
			"Two tooltip paths are available: with no ToolTipper binding, hovering\n"+
			"a button whose text is hidden pops up the text/description after a\n"+
			"two-second dwell (try the icon-only buttons below); with a ToolTipper\n"+
			"binding, the description is written to that binding on hover instead\n"+
			"(see the status bar at the bottom).\n\n"+
			"Pass an ActionItem as refresher (sections 2 and 3) to drive text,\n"+
			"description, state, disabled and hidden live from your data model.\n"+
			"Application code that detaches a button for good should call Dispose()."))

	basic := widget.NewCard("1. Plain buttons", "no data binding: text, icons and layout flags at construction", container.NewHBox(
		wesktop.NewFlexButton("Document", []fyne.Resource{theme.DocumentIcon()}, false, false, true, false, false, fullH, textH, mCanvas, func(int) { log("tapped: Document") }, nil, nil),
		wesktop.NewFlexButton("Folder Open", []fyne.Resource{theme.FolderOpenIcon()}, true, false, false, false, false, horizH, textH, mCanvas, func(int) { log("tapped: Folder Open") }, nil, nil),
		wesktop.NewFlexButton("Save current document", []fyne.Resource{theme.DocumentSaveIcon()}, false, true, false, false, false, fullH, textH, mCanvas, func(int) { log("tapped: Save (text hidden: hover 2 s for the popup)") }, nil, nil),
		wesktop.NewFlexButton("Tools", []fyne.Resource{theme.SettingsIcon()}, false, false, false, true, true, fullH, textH, mCanvas, func(int) { log("tapped: Tools (has a 'more' indicator)") }, nil, nil),
		func() fyne.CanvasObject {
			b := wesktop.NewFlexButton("Disabled", []fyne.Resource{theme.CancelIcon()}, false, false, true, false, false, fullH, textH, mCanvas, func(int) { log("a disabled button never fires OnTapped") }, nil, nil)
			b.Disable()
			return b
		}(),
	))

	// 2. Stateful buttons: the visible icon follows the ActionItem state.
	muteItem := wesktop.NewActionItem("Mute", "Mute audio (tap toggles)", false, false,
		[]fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()}, false, false, false, 0, nil, nil)
	muteItem.SetTriggered(func(state int) {
		next := (state + 1) % 2
		muteItem.SetState(next)
		log("mute state → " + fmt.Sprint(next))
	})
	muteBtn := wesktop.NewFlexButtonFromActionItem(muteItem, false, false, false, false, fullH, textH, mCanvas, nil)

	mediaItem := wesktop.NewActionItem("Player", "Playback state (tap cycles)", false, false,
		[]fyne.Resource{theme.MediaPlayIcon(), theme.MediaPauseIcon(), theme.MediaReplayIcon()}, false, false, false, 0, nil, nil)
	mediaItem.SetTriggered(func(state int) {
		next := (state + 1) % 3
		mediaItem.SetState(next)
		log("player state → " + fmt.Sprint(next))
	})
	mediaBtn := wesktop.NewFlexButtonFromActionItem(mediaItem, false, false, false, false, fullH, textH, mCanvas, nil)

	// Background worker: SetState runs from OUR OWN goroutine — this is the
	// P0-6 data-path threading check: the button icon must flip safely,
	// with no "Error in Fyne call thread" in the console (logutil output
	// goes to stdout/the browser console under fyne serve).
	workerItem := wesktop.NewActionItem("Worker", "Icon flips from a background goroutine", false, false,
		[]fyne.Resource{theme.MediaRecordIcon(), theme.MediaStopIcon()}, false, false, false, 0, nil, nil)
	workerBtn := wesktop.NewFlexButtonFromActionItem(workerItem, false, false, false, false, fullH, textH, mCanvas, nil)
	var stopWorker chan struct{}

	states := widget.NewCard("2. Stateful buttons", "one icon per state; the visible icon follows the ActionItem state", container.NewBorder(nil, nil,
		container.NewHBox(muteBtn, mediaBtn, workerBtn),
		container.NewVBox(
			widget.NewButton("Force player to state 1", func() {
				mediaItem.SetState(1)
				log("player state forced → 1 from code")
			}),
			widget.NewButton("Force player to state 2", func() {
				mediaItem.SetState(2)
				log("player state forced → 2 from code")
			}),
			widget.NewButton("Start background worker", func() {
				if stopWorker != nil {
					return
				}
				stopWorker = make(chan struct{})
				go func(stop chan struct{}) {
					tick := time.NewTicker(time.Second)
					defer tick.Stop()
					for n := 1; ; n++ {
						select {
						case <-stop:
							// The event label is Fyne state: OUR goroutine must
							// marshal UI touches through fyne.Do (the widget
							// itself needs nothing extra — ActionItem publishes
							// are marshalled inside FlexButton, P0-6).
							fyne.Do(func() { log("background worker stopped") })
							return
						case <-tick.C:
							workerItem.SetState(n % 2)
						}
					}
				}(stopWorker)
				log("background worker started — icon flips every second")
			}),
			widget.NewButton("Stop background worker", func() {
				if stopWorker != nil {
					close(stopWorker)
					stopWorker = nil
				}
			}),
		), nil))

	// 3. Live updates from the data model + ToolTipper status-bar binding.
	toolTip := binding.NewString()
	statusLabel := widget.NewLabel("")
	statusLabel.Bind(toolTip)

	liveItem := wesktop.NewActionItem("Upload", "Upload the document to the server", true, false,
		[]fyne.Resource{theme.UploadIcon()}, false, false, false, 0, func(int) {
			log("Upload tapped")
		}, nil)
	liveBtn := wesktop.NewFlexButtonFromActionItem(liveItem, true, false, false, false, horizH, textH, mCanvas, toolTip)

	renames := 0
	descs := 0
	live := widget.NewCard("3. Live updates and status-bar tooltip", "ActionItem setters refresh the bound button on the fly; hovering it writes its description to the status bar below", container.NewBorder(nil, nil,
		container.NewHBox(liveBtn),
		container.NewHBox(
			widget.NewButton("Rename", func() {
				renames++
				liveItem.SetName(fmt.Sprintf("Upload #%d", renames))
				log("SetName → Upload #" + fmt.Sprint(renames))
			}),
			widget.NewButton("Change description", func() {
				descs++
				if descs%2 == 1 {
					liveItem.SetDescription("Description set at " + time.Now().Format("15:04:05"))
				} else {
					liveItem.SetDescription("Upload the document to the server")
				}
				log("SetDescription → " + liveItem.GetDescription())
			}),
			widget.NewButton("Disable", func() { liveItem.Disable(true); log("Disable(true)") }),
			widget.NewButton("Enable", func() { liveItem.Disable(false); log("Disable(false)") }),
			widget.NewButton("Hide", func() { liveItem.Hide(true); log("Hide(true)") }),
			widget.NewButton("Show", func() { liveItem.Hide(false); log("Hide(false)") }),
		), nil))

	sections := container.NewVBox(intro, basic, states, live)

	logPanel := container.NewBorder(
		widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, logLabel)

	split := container.NewHSplit(container.NewScroll(sections), container.NewScroll(logPanel))
	split.Offset = 0.72

	statusBar := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle("Tooltip binding:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, statusLabel)

	w.SetContent(container.NewBorder(nil, statusBar, nil, nil, split))
	w.Resize(fyne.NewSize(1050, 680))
	w.ShowAndRun()
}
