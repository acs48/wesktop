// Ported from example_listablesearchable — the ListableSearchableWidget
// driven end-to-end by a small in-memory model: live filtering, selection
// round-trips without handler echoes, a growing moreButton menu, and a
// background worker publishing from its own goroutine.
package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
	"github.com/acs48/wesktop/dataconnector"
)

// lsModel is the self-contained ListableSearchable model: the widget is a
// pure view of it. Every change the widget must display ends with
// NewDataAvaliable() — the publish protocol is the interface contract.
// The mutex serializes UI writers against the background worker; it is
// NEVER held across a publish.
type lsModel struct {
	dataconnector.DataPublisherBase

	mu       sync.Mutex
	source   []string
	items    []string
	selected int // -1: none

	cnv  fyne.Canvas
	log  func(string)
	root *wesktop.ActionItem

	// The ActionItem API is write-side (no tree getters, A8), so the demo
	// keeps its own reference to the leaf it drives.
	firstLeaf *wesktop.ActionItem
}

func newLSModel(cnv fyne.Canvas, log func(string)) *lsModel {
	source := []string{
		"Almagest", "Bell Labs Recorder", "Comet Halley Notes",
		"Dymaxion Map Draft", "Enceladus Flyby Plan", "Foucault Pendulum Log",
		"Genome Assembly v0", "Huygens Probe Descent", "Iapetus Shadow Study",
		"Kardashev Scale Memo", "Laniakea Survey Cut", "Magnetar Burst Cache",
		"Newton Principia Copy", "Oort Cloud Census", "Pioneer Anomaly Tape",
	}
	m := &lsModel{
		source:   source,
		items:    append([]string(nil), source...),
		selected: -1,
		cnv:      cnv,
		log:      log,
	}
	m.root = m.buildActions()
	return m
}

func (m *lsModel) buildActions() *wesktop.ActionItem {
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

func (m *lsModel) ListLen() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

func (m *lsModel) CreateListItem() fyne.CanvasObject {
	l := widget.NewLabel("")
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

func (m *lsModel) UpdateListItem(i int, o fyne.CanvasObject) {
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

func (m *lsModel) GetSelected() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.selected
}

// OnSelectedItem fires for USER selections only — the widget never re-fires
// it when it syncs a model-side selection change on a publish.
func (m *lsModel) OnSelectedItem(i int) {
	m.mu.Lock()
	m.selected = i
	name := ""
	if i >= 0 && i < len(m.items) {
		name = m.items[i]
	}
	m.mu.Unlock()
	m.log(fmt.Sprintf("user selected %d (%s) — OnSelectedItem", i, name))
}

func (m *lsModel) GetListableSearchableActions() *wesktop.ActionItem { return m.root }

func (m *lsModel) GetCanvas() fyne.Canvas { return m.cnv }

// ClearSearch / StartSearch are invoked by the widget's buttons; the widget
// repaints from the PUBLISH below — that is the protocol.
func (m *lsModel) ClearSearch() {
	m.mu.Lock()
	m.items = append([]string(nil), m.source...)
	n := len(m.items)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("ClearSearch — " + fmt.Sprint(n) + " items")
}

func (m *lsModel) StartSearch(q string) {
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

func (m *lsModel) addItem(name string, fromWorker bool) {
	m.mu.Lock()
	m.source = append(m.source, name)
	m.items = append(m.items, name)
	m.mu.Unlock()
	m.NewDataAvaliable()
	if !fromWorker {
		m.log("model addItem → " + name)
	}
}

func (m *lsModel) removeLast() {
	m.mu.Lock()
	if len(m.source) > 0 {
		m.source = m.source[:len(m.source)-1]
		m.items = append([]string(nil), m.source...)
	}
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model removeLast")
}

func (m *lsModel) replaceSet() {
	set := []string{"Alpha Set", "Bravo Set", "Charlie Set", "Delta Set", "Echo Set"}
	m.mu.Lock()
	m.source = append([]string(nil), set...)
	m.items = append([]string(nil), set...)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model replaceSet (5 items)")
}

func (m *lsModel) sortSource() {
	m.mu.Lock()
	sort.Strings(m.source)
	m.items = append([]string(nil), m.source...)
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("actions: Sort A-Z")
}

func (m *lsModel) reverseSource() {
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
func (m *lsModel) selectFromCode(i int) {
	m.mu.Lock()
	m.selected = i
	m.mu.Unlock()
	m.NewDataAvaliable()
	m.log("model selectFromCode → " + fmt.Sprint(i) + " (no OnSelectedItem echo expected)")
}

// --- background worker (threading proof) ------------------------------------

type lsTickerWorker struct {
	m     *lsModel
	stop  chan struct{}
	alive bool
	mu    sync.Mutex
}

// start mutates + publishes from ITS OWN goroutine. A single publish at a
// quiet moment is the supported worker shape (the widget marshals the apply
// through fyne.Do and coalesces bursts).
func (wk *lsTickerWorker) start() {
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

func (wk *lsTickerWorker) logSafe(msg string) {
	fyne.Do(func() { wk.m.log(msg) })
}

func (wk *lsTickerWorker) stopNow() {
	wk.mu.Lock()
	defer wk.mu.Unlock()
	if wk.alive {
		close(wk.stop)
		wk.alive = false
	}
}

// --- UI ---------------------------------------------------------------------

func lsEventLog() (*widget.Label, func(string)) {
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

// buildLsTab assembles the example_listablesearchable layout.
func buildLsTab(w fyne.Window) fyne.CanvasObject {
	logLabel, log := lsEventLog()

	m := newLSModel(w.Canvas(), log)

	// Two widgets on ONE model: the second powers the visibility-toggle view
	// swap (the D1-safe pattern — never Stack RemoveAll+Add at runtime) and
	// proves both views track the same publishes independently.
	lw1 := wesktop.NewListableSearchableWidget(m)
	lw2 := wesktop.NewListableSearchableWidget(m)
	lw2.Hide()
	viewSlot := container.NewStack(lw1, lw2)
	left := container.NewBorder(
		widget.NewLabelWithStyle("The widget is a pure view of the model — everything changes through publishes",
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

	wk := &lsTickerWorker{m: m}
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
				m.root.AppendActions(wesktop.NewActionItem(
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
	return split
}
