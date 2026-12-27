// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Command example_listablesearchable showcases the ListableSearchableWidget:
// a search bar + selectable list driven end-to-end by a small in-memory
// ListableSearchable model — live filtering, selection round-trips without
// handler echoes, a moreButton menu that grows with the ActionItem tree, and
// a background worker publishing from its own goroutine (the widget's
// fyne.Do marshalling makes that safe; watch the browser console).
//
// Run natively:
//
//	go run ./example_listablesearchable
//
// Run in the browser (requires the fyne CLI; run from within this folder):
//
//	fyne serve
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"

	"github.com/acs48/wesktop"
	"github.com/acs48/wesktop/dataconnector"
)

// demoModel is the self-contained ListableSearchable model: the widget is a
// pure view of it. Every change that the widget must display is followed by
// NewDataAvaliable() — that publish protocol is the interface contract.
// The mutex serializes the UI writers against the background worker and
// guards reads made by the widget's apply; the lock is NEVER held across a
// publish (see the ActionableMenu #Threading honest boundary).
type demoModel struct {
	dataconnector.DataPublisherBase

	mu       sync.Mutex
	source   []string
	items    []string
	selected int // -1: none

	canvas fyne.Canvas
	log    func(string)

	// actions is returned by GetListableSearchableActions and stays the
	// SAME root for the widget's lifetime (interface contract); its
	// children may change — the widget tracks that and rebuilds the menu.
	actions *wesktop.ActionItem

	// the ActionItem API is write-side (no tree getters by design, A8), so
	// the example keeps its own references to the leaves it drives.
	firstLeaf *wesktop.ActionItem
}

func newDemoModel(canvas fyne.Canvas, log func(string)) *demoModel {
	source := []string{
		"Almagest", "Bell Labs Recorder", "Comet Halley Notes",
		"Dymaxion Map Draft", "Enceladus Flyby Plan", "Foucault Pendulum Log",
		"Genome Assembly v0", "Huygens Probe Descent", "Iapetus Shadow Study",
		"Kardashev Scale Memo", "Laniakea Survey Cut", "Magnetar Burst Cache",
		"Newton Principia Copy", "Oort Cloud Census", "Pioneer Anomaly Tape",
	}
	m := &demoModel{
		source:   source,
		items:    append([]string(nil), source...),
		selected: -1,
		canvas:   canvas,
		log:      log,
	}
	m.actions = m.buildActions()
	return m
}

func (m *demoModel) buildActions() *wesktop.ActionItem {
	icon := []fyne.Resource{theme.DocumentIcon()}
	noop := func(int) {}

	sortLeaf := wesktop.NewActionItem("Sort A-Z", "sort the model alphabetically", false, false,
		icon, false, false, false, 0, func(int) { m.sortSource() }, nil)
	reverseLeaf := wesktop.NewActionItem("Reverse", "reverse the item order", false, false,
		icon, false, false, false, 0, func(int) { m.reverseSource() }, nil)

	extras := wesktop.NewActionItem("Extras", "nested submenu demo", false, true,
		icon, false, false, false, 0, nil,
		[]*wesktop.ActionItem{
			wesktop.NewActionItem("Ping", "fires the event log", false, false,
				icon, false, false, false, 0, func(int) { m.log("Ping from the Extras submenu") }, nil),
			wesktop.NewActionItem("Sleep", "disabled leaf (greyed in the menu)", false, false,
				icon, true, false, false, 0, noop, nil),
		})

	root := wesktop.NewActionItem("Actions", "moreButton menu root", false, false,
		icon, false, false, false, 0, nil,
		[]*wesktop.ActionItem{sortLeaf, reverseLeaf, extras})
	m.firstLeaf = sortLeaf
	return root
}

// --- ListableSearchable implementation ------------------------------------

func (m *demoModel) ListLen() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

func (m *demoModel) CreateListItem() fyne.CanvasObject {
	l := widget.NewLabel("")
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

func (m *demoModel) UpdateListItem(i int, o fyne.CanvasObject) {
	m.mu.Lock()
	name := ""
	if i >= 0 && i < len(m.items) {
		name = m.items[i]
	}
	m.mu.Unlock()
	if l, ok := o.(*widget.Label); ok {
		l.SetText(fmt.Sprintf("%3d  %s", i, name))
	}
}

func (m *demoModel) GetSelected() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.selected
}

// OnSelectedItem fires for USER selections only — the widget never re-fires
// it when it syncs a model-side selection change on a publish. No publish is
// needed here: the list already shows the new selection.
func (m *demoModel) OnSelectedItem(i int) {
	m.mu.Lock()
	m.selected = i
	name := ""
	if i >= 0 && i < len(m.items) {
		name = m.items[i]
	}
	m.mu.Unlock()
	m.log(fmt.Sprintf("user selected %d (%s) — OnSelectedItem", i, name))
}

func (m *demoModel) GetListableSearchableActions() *wesktop.ActionItem { return m.actions }

func (m *demoModel) GetCanvas() fyne.Canvas { return m.canvas }

// ClearSearch / StartSearch are invoked by the widget's buttons; the widget
// repaints from the PUBLISH below — that is the protocol.
func (m *demoModel) ClearSearch() {
	m.mu.Lock()
	m.items = append([]string(nil), m.source...)
	n := len(m.items)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("ClearSearch — " + fmt.Sprint(n) + " items")
}

func (m *demoModel) StartSearch(q string) {
	m.mu.Lock()
	out := []string{}
	for _, s := range m.source {
		if strings.Contains(strings.ToLower(s), strings.ToLower(q)) {
			out = append(out, s)
		}
	}
	m.items = out
	n := len(out)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("StartSearch " + fmt.Sprintf("%q", q) + " — " + fmt.Sprint(n) + " items")
}

// --- model mutators (every one ends with a publish) ------------------------

func (m *demoModel) addItem(name string, fromWorker bool) {
	m.mu.Lock()
	m.source = append(m.source, name)
	m.items = append(m.items, name)
	m.mu.Unlock()
	m.NewDataAvaliable()
	if !fromWorker {
		m.log("model addItem → " + name)
	}
}

func (m *demoModel) removeLast() {
	m.mu.Lock()
	if len(m.source) > 0 {
		m.source = m.source[:len(m.source)-1]
		m.items = append([]string(nil), m.source...)
	}
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model removeLast")
}

func (m *demoModel) replaceSet() {
	set := []string{"Alpha Set", "Bravo Set", "Charlie Set", "Delta Set", "Echo Set"}
	m.mu.Lock()
	m.source = append([]string(nil), set...)
	m.items = append([]string(nil), set...)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model replaceSet (5 items)")
}

func (m *demoModel) sortSource() {
	m.mu.Lock()
	sort.Strings(m.source)
	m.items = append([]string(nil), m.source...)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("actions: Sort A-Z")
}

func (m *demoModel) reverseSource() {
	m.mu.Lock()
	for i, j := 0, len(m.source)-1; i < j; i, j = i+1, j-1 {
		m.source[i], m.source[j] = m.source[j], m.source[i]
	}
	m.items = append([]string(nil), m.source...)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("actions: Reverse")
}

// selectFromCode changes the selection model-side. The widget must DISPLAY
// it on the publish WITHOUT re-firing OnSelectedItem — watch: no "user
// selected" line appears, yet the highlight moves.
func (m *demoModel) selectFromCode(i int) {
	m.mu.Lock()
	m.selected = i
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model selectFromCode → " + fmt.Sprint(i) + " (no OnSelectedItem echo expected)")
}

// --- background worker (threading proof) ------------------------------------

type worker struct {
	m     *demoModel
	stop  chan struct{}
	alive bool
	mu    sync.Mutex
}

// tick mutates + publishes from ITS OWN goroutine. A single publish at a
// quiet moment is the supported worker shape (the widget marshals the apply
// through fyne.Do and coalesces bursts).
func (wk *worker) start() {
	wk.mu.Lock()
	defer wk.mu.Unlock()
	if wk.alive {
		return
	}
	wk.alive = true
	wk.stop = make(chan struct{})
	stop := wk.stop
	go func() {
		t := time.NewTicker(1500 * time.Millisecond)
		defer t.Stop()
		for n := 1; ; n++ {
			select {
			case <-stop:
				fyne.Do(func() { wk.logSafe("background worker stopped") })
				return
			case <-t.C:
				name := fmt.Sprintf("Worker item %d", n)
				wk.m.mu.Lock()
				wk.m.source = append(wk.m.source, name)
				wk.m.items = append(wk.m.items, name)
				wk.m.mu.Unlock()
				wk.m.NewDataAvaliable() // the threading check: worker-goroutine publish
				wk.logSafe("worker publish → " + name)
			}
		}
	}()
	wk.logSafe("background worker started — publishing every 1.5 s from its own goroutine")
}

func (wk *worker) logSafe(msg string) {
	fyne.Do(func() { wk.m.log(msg) })
}

func (wk *worker) stopNow() {
	wk.mu.Lock()
	defer wk.mu.Unlock()
	if wk.alive {
		close(wk.stop)
		wk.alive = false
	}
}

// --- UI ---------------------------------------------------------------------

func newWrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func newEventLog() (*widget.Label, func(string)) {
	l := newWrappedLabel("No events yet — search, select, or press a control.")
	return l, func(msg string) {
		lines := []string{time.Now().Format("15:04:05") + "  " + msg}
		for _, s := range strings.Split(l.Text, "\n") {
			if s != "" && len(lines) < 18 {
				lines = append(lines, s)
			}
		}
		l.SetText(strings.Join(lines, "\n"))
	}
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop ListableSearchableWidget example starting")

	a := app.New()
	w := a.NewWindow("wesktop — ListableSearchableWidget")
	logLabel, log := newEventLog()

	m := newDemoModel(w.Canvas(), log)

	// Two widgets on ONE model: the second powers the visibility-toggle view
	// swap (the D1-safe pattern — never Stack RemoveAll+Add at runtime) and
	// proves both views track the same publishes independently.
	lw1 := wesktop.NewListableSearchableWidget(m)
	lw2 := wesktop.NewListableSearchableWidget(m)
	lw2.Hide()
	viewSlot := container.NewStack(lw1, lw2)
	left := container.NewBorder(
		widget.NewLabelWithStyle("The widget is a pure view of demoModel — everything changes through publishes",
			fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, viewSlot)

	added := 0
	dataCard := widget.NewCard("1. Model data", "every change ends with NewDataAvaliable() — the publish protocol",
		container.NewHBox(
			widget.NewButton("Add item", func() {
				added++
				m.addItem("Extra item "+fmt.Sprint(added), false)
			}),
			widget.NewButton("Remove last", func() { m.removeLast() }),
			widget.NewButton("Replace set", func() { m.replaceSet() }),
		))

	selCard := widget.NewCard("2. Model-side selection", "the widget displays it WITHOUT echoing OnSelectedItem — no 'user selected' log line appears",
		container.NewHBox(
			widget.NewButton("Select row 0", func() { m.selectFromCode(0) }),
			widget.NewButton("Select row 4", func() { m.selectFromCode(4) }),
			widget.NewButton("Clear selection", func() { m.selectFromCode(-1) }),
		))

	wk := &worker{m: m}
	workerCard := widget.NewCard("3. Background worker", "publishes from its own goroutine — the widget's fyne.Do marshalling keeps it safe (console stays silent)",
		container.NewHBox(
			widget.NewButton("Start worker", wk.start),
			widget.NewButton("Stop worker", wk.stopNow),
		))

	labeled := 0
	disabled := false
	actionsCard := widget.NewCard("4. moreButton menu", "the menu rebuilds live on structural writes; the ⋮ popup shows membership/structure changes on the NEXT open",
		container.NewHBox(
			widget.NewButton("Add action", func() {
				labeled++
				m.actions.AppendActions(wesktop.NewActionItem(
					"Added "+fmt.Sprint(labeled), "appended at runtime", false, false,
					[]fyne.Resource{theme.ListIcon()}, false, false, false, 0,
					func(int) { log("Added action fired") }, nil))
				log("AppendActions on the actions ROOT — the widget rebuilt the menu")
			}),
			widget.NewButton("Rename first", func() {
				m.firstLeaf.SetName("Renamed " + fmt.Sprint(time.Now().Second()))
				log("first action renamed (property publish)")
			}),
			widget.NewButton("Toggle first disabled", func() {
				disabled = !disabled
				m.firstLeaf.Disable(disabled)
				log(fmt.Sprintf("first action Disable(%v) — greyed on next open", disabled))
			}),
		))

	disposed := false
	viewOnSecond := false
	lifeCard := widget.NewCard("5. Lifecycle", "Dispose stops all listeners, releases the menu and hides any open popup; the second widget shows the same model",
		container.NewHBox(
			widget.NewButton("Dispose first widget", func() {
				if disposed {
					log("first widget already disposed")
					return
				}
				disposed = true
				lw1.Dispose()
				log("lw1.Dispose() — listeners stopped, menu released; any open popup of lw1 is hidden (overlay count: " +
					fmt.Sprint(len(w.Canvas().Overlays().List())) + ")")
			}),
			widget.NewButton("Switch view", func() {
				if viewOnSecond {
					lw2.Hide()
					lw1.Show()
					canvas.Refresh(lw1) // show-edge refresh (4ad4fca rule)
					log("view → first widget")
				} else {
					lw1.Hide()
					lw2.Show()
					canvas.Refresh(lw2)
					log("view → second widget (same model)")
				}
				viewOnSecond = !viewOnSecond
			}),
		))

	howto := widget.NewCard("Try the widget itself", "search bar and list interactions", newWrappedLabel(
		"Type a fragment (e.g. \"o\") and press the Search button; press Clear\n"+
			"(✕) to restore the full list.\n\n"+
			"Select a row, press \"Replace set\", then Search/Clear: the selection\n"+
			"follows the model — an id past a narrowed filter reads as unselected\n"+
			"and is restored when back in range.\n\n"+
			"The ⋮ (moreButton) opens the ActionItem-backed menu; press \"Add\n"+
			"action\" and reopen the popup to see the rebuilt generation."))

	controls := container.NewVBox(howto, dataCard, selCard, workerCard, actionsCard, lifeCard)
	logPanel := container.NewBorder(
		widget.NewLabelWithStyle("Event log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil, logLabel)

	rightSplit := container.NewVSplit(container.NewScroll(controls), logPanel)
	rightSplit.Offset = 0.62

	split := container.NewHSplit(left, rightSplit)
	split.Offset = 0.55

	w.SetContent(split)
	w.Resize(fyne.NewSize(1150, 700))
	w.ShowAndRun()
}
