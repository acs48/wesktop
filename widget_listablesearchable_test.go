// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// ListableSearchable arc tests (2026-12-22, backlog LS1..LS9): data-path
// threading, selection-restore gating, the moreButton popup lifecycle and the
// constructor guards. The widget had ZERO tests and ZERO godoc before this arc.
//
// NOTE (AGENTS threading contract): the test driver runs fyne.Do INLINE on the
// calling goroutine, so the marshalling itself cannot be unit-pinned here —
// only the semantics (what is applied, when, and what must never be re-fired).
// Real-driver verification: example_listablesearchable via fyne serve.

// lsModel is a small self-contained ListableSearchable implementation for
// tests: an in-memory string list with substring filtering. Like every
// publisher it notifies on every data/search change; fields are plain (the
// ActionItem-style contract: the caller serializes writers).
type lsModel struct {
	dataconnector.DataPublisherBase

	source   []string
	items    []string
	selected int // -1: none

	// publishOnAdd simulates a publish racing the widget constructor:
	// AddListener notifies its listener immediately (the dataconnector
	// re-entrancy contract makes this legal).
	publishOnAdd bool

	// echo counts OnSelectedItem invocations — the LS2 bug re-fires it on
	// every publish (fyne v2.7.4 List.Select defers OnSelected).
	echo atomic.Int32

	actions *ActionItem
	canvas  fyne.Canvas
}

func newLSModel() *lsModel {
	return &lsModel{selected: -1}
}

func (m *lsModel) ListLen() int { return len(m.items) }

func (m *lsModel) CreateListItem() fyne.CanvasObject { return widget.NewLabel("") }

func (m *lsModel) UpdateListItem(i int, o fyne.CanvasObject) {
	if lbl, ok := o.(*widget.Label); ok && i >= 0 && i < len(m.items) {
		lbl.SetText(m.items[i])
	}
}

func (m *lsModel) GetSelected() int { return m.selected }

func (m *lsModel) OnSelectedItem(i int) {
	m.echo.Add(1)
	m.selected = i
}

func (m *lsModel) GetListableSearchableActions() *ActionItem { return m.actions }
func (m *lsModel) GetCanvas() fyne.Canvas                    { return m.canvas }

func (m *lsModel) SetData(items ...string) {
	m.source = append([]string(nil), items...)
	m.items = append([]string(nil), items...)
	m.NewDataAvaliable()
}

func (m *lsModel) ClearSearch() {
	m.items = append([]string(nil), m.source...)
	m.NewDataAvaliable()
}

func (m *lsModel) StartSearch(q string) {
	out := []string{}
	for _, s := range m.source {
		if strings.Contains(strings.ToLower(s), strings.ToLower(q)) {
			out = append(out, s)
		}
	}
	m.items = out
	m.NewDataAvaliable()
}

// SelectFromCode changes the selection model-side (no OnSelectedItem echo —
// the widget must sync the visual selection on the following publish without
// re-invoking OnSelectedItem).
func (m *lsModel) SelectFromCode(i int) {
	m.selected = i
	m.NewDataAvaliable()
}

func (m *lsModel) AddListener(l dataconnector.DataListener) {
	m.DataPublisherBase.AddListener(l)
	if m.publishOnAdd {
		m.NewDataAvaliable()
	}
}

func lsWindow(t *testing.T) fyne.Window {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	return win
}

// lsActions returns a stable actions root with two leaves — the moreButton
// menu shape a real model provides.
func lsActions() *ActionItem {
	noop := func(int) {}
	icon := []fyne.Resource{theme.DocumentIcon()}
	return NewActionItem("Actions", "more menu", false, false, icon, false, false, false, 0, nil,
		[]*ActionItem{
			NewActionItem("Alpha", "alpha", false, false, icon, false, false, false, 0, noop, nil),
			NewActionItem("Beta", "beta", false, false, icon, false, false, false, 0, noop, nil),
		})
}

// lsWasSelected reports whether the list currently shows id selected. fyne
// v2.7.4 List.Select fires NO callback when id is already the current
// selection and exactly one when it was not, so a temporary spy tells the two
// apart. The spy swallows the probe's own selection and clears it again,
// leaving the model untouched. Probe only in-range ids: an out-of-range id
// fires nothing and would read as "selected".
func lsWasSelected(l *widget.List, id widget.ListItemID) bool {
	fired := false
	oldOn, oldOff := l.OnSelected, l.OnUnselected
	l.OnSelected = func(widget.ListItemID) { fired = true }
	l.OnUnselected = func(widget.ListItemID) {}
	l.Select(id)
	if fired {
		l.UnselectAll()
	}
	l.OnSelected, l.OnUnselected = oldOn, oldOff
	return !fired
}

// lsTapSelect simulates the user selecting a row: widget.List.Tapped calls
// Select(id), which fires the widget's OnSelected forwarder.
func lsTapSelect(w *ListableSearchableWidget, id widget.ListItemID) {
	w.listView.Select(id)
}

func lsOverlayCount(win fyne.Window) int {
	return len(win.Canvas().Overlays().List())
}

// TestLSMidBuildPublishSafe (RED before LS1): the constructor must register as
// a listener only at the END of the build. A publish racing the registration
// (legal per the dataconnector re-entrancy contract) used to run the Refresh
// path while searchEdit/listView were still nil — nil-deref, the MiniWidget
// P0-6 class of latent constructor panic.
func TestLSMidBuildPublishSafe(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("aa", "bb", "cc")
	m.selected = 2
	m.publishOnAdd = true

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("constructor panicked on a publish racing listener registration: %v", r)
		}
	}()
	w := NewListableSearchableWidget(m)
	if w == nil {
		return
	}
	if !lsWasSelected(w.listView, 2) {
		t.Error("the publish racing registration (or the constructor's own sync) must leave the model selection applied")
	}
}

// TestLSInitialSelectionSyncAtCtor (RED before LS1): the constructor must
// sync directly at the end of the build (P0-6 parity with FlexButton/
// MiniWidget/Ribbon) — a model selection set before construction must be
// visible WITHOUT waiting for the first publish.
func TestLSInitialSelectionSyncAtCtor(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")
	m.selected = 2

	w := NewListableSearchableWidget(m)
	if !lsWasSelected(w.listView, 2) {
		t.Error("model selection present at construction is not applied until the first publish")
	}
}

// TestLSNoSelectionEchoPerPublish (RED before LS2): UnselectAll+Select on
// EVERY publish re-fires List.OnSelected → the model's OnSelectedItem, so a
// side-effectful selection handler runs again on every data publish and every
// theme repaint. After the user selects once, further publishes must not
// touch OnSelectedItem.
func TestLSNoSelectionEchoPerPublish(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)
	lsTapSelect(w, 1)
	if got := m.echo.Load(); got != 1 {
		t.Fatalf("harness: user selection fired OnSelectedItem %d times, want 1", got)
	}

	m.SetData("b1", "b2", "b3")
	m.SetData("c1", "c2", "c3")
	if got := m.echo.Load(); got != 1 {
		t.Errorf("two data publishes re-fired OnSelectedItem (echo=%d, want 1) — selection is re-selected on every publish", got)
	}
	if !lsWasSelected(w.listView, 1) {
		t.Error("selection must still be displayed after the data publishes")
	}
}

// TestLSNoUnselectChurn (RED before LS2): the selection sync must act only on
// a real selection edge. Every UnselectAll with a selection fires
// OnUnselected, so a plain counter on the (widget-untouched) OnUnselected
// field proves the churn is gone.
func TestLSNoUnselectChurn(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)
	var unselects []widget.ListItemID
	w.listView.OnUnselected = func(id widget.ListItemID) { unselects = append(unselects, id) }

	lsTapSelect(w, 1)
	m.SetData("b1", "b2", "b3")
	m.SetData("c1", "c2", "c3")

	if len(unselects) != 0 {
		t.Errorf("%d Unselect events (%v) while the selection never changed — every publish tears it down and rebuilds it", len(unselects), unselects)
	}
}

// TestLSSelectionDroppedOutOfRangeRestored (RED before LS2): GetSelected may
// return an id past a narrowed search result. The widget must normalize it
// (read as unselected, Unselect edge fires once) and RESTORE it when the
// filter clears — without re-firing OnSelectedItem on either transition.
func TestLSSelectionDroppedOutOfRangeRestored(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("keep0", "keep1", "hit2", "keep3", "keep4")

	w := NewListableSearchableWidget(m)
	var unselects []widget.ListItemID
	w.listView.OnUnselected = func(id widget.ListItemID) { unselects = append(unselects, id) }

	lsTapSelect(w, 2) // model.selected == 2
	m.StartSearch("hit")
	if m.ListLen() != 1 {
		t.Fatal("harness: search did not narrow the list")
	}
	if len(unselects) != 1 || unselects[0] != 2 {
		t.Errorf("narrowing past the selected id must drop it exactly once, got %v", unselects)
	}
	if lsWasSelected(w.listView, 0) {
		t.Error("an out-of-range model selection must render as unselected")
	}
	if got := m.echo.Load(); got != 1 {
		t.Errorf("filter transition re-fired OnSelectedItem (echo=%d, want 1)", got)
	}

	m.ClearSearch()
	if !lsWasSelected(w.listView, 2) {
		t.Error("selection must be restored when the filter clears (GetSelected unchanged)")
	}
	if got := m.echo.Load(); got != 1 {
		t.Errorf("restore re-fired OnSelectedItem (echo=%d, want 1)", got)
	}
	if len(unselects) != 1 {
		t.Errorf("restore must not churn Unselected, got %v", unselects)
	}
}

// TestLSModelSideSelectionSync (RED before LS2): a model-side selection
// change (code, not user) must become visible on the publish WITHOUT echoing
// back into OnSelectedItem.
func TestLSModelSideSelectionSync(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)
	lsTapSelect(w, 0)
	m.SelectFromCode(2)

	if !lsWasSelected(w.listView, 2) {
		t.Error("model-side selection change not synced by the publish")
	}
	if got := m.echo.Load(); got != 1 {
		t.Errorf("model-side selection change echoed into OnSelectedItem (echo=%d, want 1)", got)
	}
}

// TestLSNilCanvasTapNoPanic (RED before LS4): an actions item with a nil
// canvas used to nil-deref inside the tap handler (the canvas was captured at
// construction and never re-checked). The tap must degrade to a logged no-op.
func TestLSNilCanvasTapNoPanic(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.actions = lsActions()
	m.canvas = nil // GetCanvas() stays nil

	w := NewListableSearchableWidget(m)
	if !w.moreButton.Visible() {
		t.Fatal("harness: actions present must show the moreButton")
	}

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("tapping moreButton with a nil canvas panicked: %v", r)
		}
	}()
	test.Tap(w.moreButton)
}

// TestLSOnlyOneLivePopup (RED before LS4): per-tap NewPopUpMenu was untracked,
// so repeated taps stacked overlays. The widget must track one live popup and
// replace it on the next show (the Ribbon R2 pattern); natural dismiss must
// clear the tracking so re-show works.
func TestLSOnlyOneLivePopup(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.actions = lsActions()
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)

	test.Tap(w.moreButton)
	if lsOverlayCount(win) != 1 {
		t.Fatal("harness: first moreButton tap did not open a popup")
	}
	test.Tap(w.moreButton)
	if n := lsOverlayCount(win); n != 1 {
		t.Errorf("two taps left %d overlays, want the first replaced (1)", n)
	}

	if f := win.Canvas().Focused(); f != nil {
		if pm, ok := f.(*widget.PopUpMenu); ok {
			pm.Dismiss()
		}
	}
	if n := lsOverlayCount(win); n != 0 {
		t.Errorf("dismiss left %d overlay(s), want 0", n)
	}
	test.Tap(w.moreButton)
	if lsOverlayCount(win) != 1 {
		t.Error("re-show after dismiss did not open a popup")
	}
}

// TestLSAppendedActionDismissesOpenPopup (RED before LS4/LS5): a structural
// change on the actions root must tear down the old menu generation and hide
// the popup that still shows it — a rebuild must never leave a live popup
// over a disposed menu (Ribbon R12 lesson).
func TestLSAppendedActionDismissesOpenPopup(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.actions = lsActions()
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)

	test.Tap(w.moreButton)
	if lsOverlayCount(win) != 1 {
		t.Fatal("harness: tap did not open the popup")
	}

	m.actions.AppendActions(NewActionItem("Gamma", "gamma", false, false,
		[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(int) {}, nil))

	if n := lsOverlayCount(win); n != 0 {
		t.Errorf("structural actions change left %d overlay(s) over the stale menu generation, want 0", n)
	}
}

// TestLSNilModelInert (pin): a nil iList keeps the constructor and every
// interaction inert — the documented nil-tail parity of the other widgets.
func TestLSNilModelInert(t *testing.T) {
	win := lsWindow(t)
	w := NewListableSearchableWidget(nil)
	if w == nil {
		t.Fatal("constructor returned nil for a nil model")
	}
	if got := w.listView.Length(); got != 0 {
		t.Errorf("nil model Length()=%d, want 0", got)
	}
	if w.moreButton.Visible() {
		t.Error("nil model must leave the moreButton hidden")
	}
	test.Tap(w.searchButton)
	test.Tap(w.clearButton)
	if lsOverlayCount(win) != 0 {
		t.Error("nil model taps must not open overlays")
	}
	w.Refresh()
}

// TestLSNoActionsHidesMoreButton (pin): a model without an actions root never
// shows the moreButton.
func TestLSNoActionsHidesMoreButton(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)
	if w.moreButton.Visible() {
		t.Error("moreButton visible without an actions item")
	}
}

// ---------------------------------------------------------------------------
// Phase B — the additive Dispose API, the watcher generation semantics and
// the coalescing flag contract (backlog LS1/LS3/LS5). Red-before-fix for the
// leak tests was demonstrated by removing the matching guard lines from
// Dispose / the watcher registration (same compile-instant API).
// ---------------------------------------------------------------------------

// TestLSDisposeReleasesMenuListeners (RED on the L1 leak): the ActionableMenu
// behind the moreButton registers listeners on the shared ActionItems;
// Dispose must stop them. Seam: the menu's own readerPasses counter.
func TestLSDisposeReleasesMenuListeners(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2")
	m.actions = lsActions()
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)
	leaf := m.actions.subActions[0]

	before := w.moreMenu.readerPasses.Load()
	leaf.SetName("Alpha renamed")
	if w.moreMenu.readerPasses.Load() != before+1 {
		t.Fatal("harness: property publish on a bound action did not reach the menu")
	}
	menu := w.moreMenu

	w.Dispose()
	w.Dispose() // idempotent (atomic CAS) — must not panic

	leaf.SetName("Alpha renamed again")
	if got := menu.readerPasses.Load(); got != before+1 {
		t.Errorf("after Dispose the menu still received %d publish(es) — listeners leak on the shared items (app-lifetime)", got-(before+1))
	}
}

// TestLSDisposeInertToModelPublishes: a disposed widget never applies again —
// no selection sync, no OnSelectedItem echo — and post-Dispose Refresh is
// inert.
func TestLSDisposeInertToModelPublishes(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)
	lsTapSelect(w, 1)

	w.Dispose()
	m.SelectFromCode(2)
	m.SetData("b1", "b2", "b3")
	w.Refresh()

	if got := m.echo.Load(); got != 1 {
		t.Errorf("publishes after Dispose fired OnSelectedItem (echo=%d, want 1)", got)
	}
	if !lsWasSelected(w.listView, 1) {
		t.Error("disposed widget must freeze its last visual state, not apply model changes")
	}
}

// TestLSDisposeDismissesOpenPopup: Dispose must hide the popup before
// releasing the menu generation behind it (Ribbon R2 shape).
func TestLSDisposeDismissesOpenPopup(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.actions = lsActions()
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)
	test.Tap(w.moreButton)
	if lsOverlayCount(win) != 1 {
		t.Fatal("harness: tap did not open the popup")
	}

	w.Dispose()
	if n := lsOverlayCount(win); n != 0 {
		t.Errorf("Dispose left %d overlay(s), want 0", n)
	}
	test.Tap(w.moreButton) // disposed: tap must stay inert
	if n := lsOverlayCount(win); n != 0 {
		t.Errorf("tap after Dispose opened %d overlay(s), want 0", n)
	}
}

// TestLSPopupTracksTopLevelGrowth (RED before LS5): the menu is bound over a
// snapshot of the root's children, so top-level AppendActions only become
// visible if the widget tracks the ROOT's structural revision and rebuilds
// the menu generation. Property-only root/leaf publishes must NOT rebuild
// (the generation instance stays).
func TestLSPopupTracksTopLevelGrowth(t *testing.T) {
	win := lsWindow(t)
	m := newLSModel()
	m.SetData("a1")
	m.actions = lsActions()
	m.canvas = win.Canvas()

	w := NewListableSearchableWidget(m)
	gen1 := w.moreMenu

	m.actions.subActions[0].SetName("Alpha renamed") // property-only — no rebuild
	if w.moreMenu != gen1 {
		t.Error("property-only publish rebuilt the menu generation (watcher must skip it)")
	}
	if lsMenuHasItem(gen1, "Gamma") {
		t.Fatal("harness: Gamma present before it was appended")
	}

	m.actions.AppendActions(NewActionItem("Gamma", "gamma", false, false,
		[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(int) {}, nil))

	if w.moreMenu == gen1 {
		t.Fatal("top-level AppendActions did not rebuild the menu generation — added actions are invisible forever")
	}
	if !lsMenuHasItem(w.moreMenu, "Alpha renamed") || !lsMenuHasItem(w.moreMenu, "Gamma") {
		t.Error("rebuilt menu does not reflect the current children")
	}
	if lsMenuHasItem(gen1, "Gamma") {
		t.Error("the old menu generation was mutated instead of replaced")
	}
	_ = win
}

func lsMenuHasItem(am *ActionableMenu, label string) bool {
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == label {
			return true
		}
	}
	return false
}

// TestLSWorkerPublishApplies (M4-shape pin, like TestMenuWorkerGoroutine):
// a publish from a worker goroutine keeps the synchronous liveness answer
// and applies the change. The test driver runs fyne.Do INLINE on the calling
// goroutine, so this pins the semantics only — the real marshalling is
// WASM-verified via example_listablesearchable's worker button.
func TestLSWorkerPublishApplies(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)

	done := make(chan struct{})
	go func() {
		defer close(done)
		m.SetData("b1", "b2", "b3", "b4") // mutate + publish from the worker (quiet moment)
	}()
	<-done

	if got := w.listView.Length(); got != 4 {
		t.Errorf("worker publish applied %d items, want 4", got)
	}
}

// TestLSCoalescingFlagContract pins the applyPending contract (the queue
// itself is driver-only): while the flag is set, a publish must NOT enqueue
// an apply; once cleared, the next publish does.
func TestLSCoalescingFlagContract(t *testing.T) {
	lsWindow(t)
	m := newLSModel()
	m.SetData("a1", "a2", "a3")

	w := NewListableSearchableWidget(m)

	w.applyPending.Store(true) // pretend an apply is already queued
	m.SelectFromCode(1)
	if lsWasSelected(w.listView, 1) {
		t.Error("publish with applyPending set still ran an apply — the coalescing flag does nothing")
	}

	w.applyPending.Store(false)
	m.NewDataAvaliable()
	if !lsWasSelected(w.listView, 1) {
		t.Error("publish after clearing applyPending did not apply")
	}
	if got := m.echo.Load(); got != 0 {
		t.Errorf("programmatic sync echoed OnSelectedItem (echo=%d, want 0)", got)
	}
}

// ---------------------------------------------------------------------------
// Benchmarks. NOTE (AGENTS): under the default test driver each fyne.Do pays
// the main-goroutine guard (runtime.Stack ~4-5 —s); compare arcs under
// -tags=migrated_fynedo for the algorithm-only cost.
// ---------------------------------------------------------------------------

func lsBenchWidget(b *testing.B) (*lsModel, *ListableSearchableWidget) {
	b.Helper()
	a := test.NewApp()
	m := newLSModel()
	m.canvas = a.NewWindow("").Canvas()
	items := make([]string, 20)
	for i := range items {
		items[i] = "item " + string(rune('A'+i%26)) + string(rune('a'+i/26))
	}
	m.SetData(items...)
	w := NewListableSearchableWidget(m)
	return m, w
}

// BenchmarkLSPublishNoChange prices a model publish that changes nothing:
// one coalesced apply, full list refresh pass, selection gate stays closed
// (no Unselect/Select churn, no OnSelectedItem echo).
func BenchmarkLSPublishNoChange(b *testing.B) {
	m, w := lsBenchWidget(b)
	defer w.Dispose()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.NewDataAvaliable()
	}
}

// BenchmarkLSPublishSelectionChange prices the worst selection edge: every
// publish moves the selection (UnselectAll + Select + scrollTo + the
// suppressed-echo forwarder).
func BenchmarkLSPublishSelectionChange(b *testing.B) {
	m, w := lsBenchWidget(b)
	defer w.Dispose()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.selected = i % 20
		m.NewDataAvaliable()
	}
}
