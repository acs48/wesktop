// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// SideBar revision suite (2026-12-22 session, backlog IN PROGRESS SB1-SB7):
// red regression tests for the EnableMoveWidget lost repaint (SB1), the
// flag-swallowed Refresh contract (SB2), the split-offset reset (SB3), the
// AddWidget callback wrap / duplicate / clobber + missing RemoveWidget (SB4),
// and the grouping edge-case blanks (SB5). Repaint/canvas-dirty effects are
// NOT assertion-observable under the on-demand-paint test driver (AGENTS.md
// repaint discipline) — they are pinned through the rebuilds/invalidations
// test seams plus WASM verification; tree-content/order claims are checked by
// walking the built container tree.

func sbHarness(t *testing.T) fyne.Canvas {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(600, 600))
	return win.Canvas()
}

// sbPanel builds a standalone MiniWidget with minimize + move buttons shown
// (sidebar-relevant header buttons), optional caller hooks.
func sbPanel(name string, c fyne.Canvas, onMin func(bool), onUp, onDown func(*MiniWidget)) *MiniWidget {
	content := canvas.NewRectangle(color.NRGBA{R: 40, G: 40, B: 40, A: 255})
	return NewMiniWidget(name, true, 24, content, false,
		true, onMin, false, nil, true, onUp, onDown, false, nil, nil, c)
}

// walkSidebar recursively collects the MiniWidgets placed in the sidebar tree,
// descending through plain containers and Split leading/trailing children.
func walkSidebar(obj fyne.CanvasObject, out *[]*MiniWidget) {
	switch v := obj.(type) {
	case *MiniWidget:
		*out = append(*out, v)
	case *fyne.Container:
		for _, o := range v.Objects {
			walkSidebar(o, out)
		}
	case *container.Split:
		walkSidebar(v.Leading, out)
		walkSidebar(v.Trailing, out)
	}
}

// sidebarTreeWidgets returns the MiniWidgets actually rendered by the sidebar
// model (deduplicated by pointer), independent of layout.
func sidebarTreeWidgets(sb *SideBar) []*MiniWidget {
	var found []*MiniWidget
	for _, o := range sb.mContent.Objects {
		walkSidebar(o, &found)
	}
	seen := map[*MiniWidget]bool{}
	uniq := make([]*MiniWidget, 0, len(found))
	for _, mw := range found {
		if !seen[mw] {
			seen[mw] = true
			uniq = append(uniq, mw)
		}
	}
	return uniq
}

// sidebarTreeOccurrences returns the RAW count of MiniWidgets placed in the
// tree (before dedup), so a panel wrongly rendered into two regions is caught —
// the deduped sidebarTreeWidgets oracle is blind to double-rendering.
func sidebarTreeOccurrences(sb *SideBar) int {
	var found []*MiniWidget
	for _, o := range sb.mContent.Objects {
		walkSidebar(o, &found)
	}
	return len(found)
}

// modelNames returns the sidebar model order (top-to-bottom).
func modelNames(sb *SideBar) []string {
	out := make([]string, len(sb.mObjects))
	for i, m := range sb.mObjects {
		out[i] = m.headerLabel.GetText()
	}
	return out
}

// collectSplits returns every Split in the sidebar tree in pre-order (the
// outermost/top split first, since the tree is a right-leaning nest of
// VSplit(leadingGroup, trailingRest)).
func collectSplits(obj fyne.CanvasObject, out *[]*container.Split) {
	switch v := obj.(type) {
	case *fyne.Container:
		for _, o := range v.Objects {
			collectSplits(o, out)
		}
	case *container.Split:
		*out = append(*out, v)
		collectSplits(v.Leading, out)
		collectSplits(v.Trailing, out)
	}
}

// sidebarSplitsTopDown lists splits top-to-bottom via tree pre-order (positions
// are parent-relative so absolute-Y sorting is unreliable — AGENTS testing).
func sidebarSplitsTopDown(sb *SideBar) []*container.Split {
	var splits []*container.Split
	for _, o := range sb.mContent.Objects {
		collectSplits(o, &splits)
	}
	return splits
}

// --- SB1: EnableMoveWidget must invalidate the tree on a button edge ---

func TestSBEnableMoveWidgetInvalidates(t *testing.T) {
	c := sbHarness(t)
	sb := NewSideBar(sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil))

	// Buttons start shown (sidebar default), so DISABLING is the visibility
	// edge that must repaint; a repaint-invalidating EnableMoveWidget must
	// dirty the canvas. The old code toggled the buttons then called a
	// flag-gated no-op Refresh, so nothing repainted.
	before := sb.invalidations.Load()
	sb.EnableMoveWidget(false)
	if sb.invalidations.Load() == before {
		t.Error("EnableMoveWidget(false) hid the move buttons but invalidated nothing")
	}
	for _, o := range sb.mObjects {
		if o.moveUpBtn.Visible() || o.moveDownBtn.Visible() {
			t.Error("move buttons must be hidden after EnableMoveWidget(false)")
		}
	}

	before = sb.invalidations.Load()
	sb.EnableMoveWidget(true)
	if sb.invalidations.Load() == before {
		t.Error("EnableMoveWidget(true) showed the move buttons but invalidated nothing")
	}
	for _, o := range sb.mObjects {
		if !o.moveUpBtn.Visible() || !o.moveDownBtn.Visible() {
			t.Error("move buttons must be visible after EnableMoveWidget(true)")
		}
	}
}

// --- SB2: a plain Refresh must invalidate; only a structural change rebuilds ---

func TestSBBareRefreshInvalidatesButDoesNotRebuild(t *testing.T) {
	c := sbHarness(t)
	sb := NewSideBar(sbPanel("A", c, nil, nil, nil))

	rebBefore := sb.rebuilds.Load()
	invalBefore := sb.invalidations.Load()
	sb.Refresh() // fullRefresh is false: must NOT rebuild, but MUST invalidate
	if sb.rebuilds.Load() != rebBefore {
		t.Errorf("plain Refresh rebuilt the tree (%d -> %d)", rebBefore, sb.rebuilds.Load())
	}
	if sb.invalidations.Load() == invalBefore {
		t.Error("plain Refresh invalidated nothing (flag-swallowed no-op)")
	}
}

func TestSBStructuralChangeRebuildsAndInvalidates(t *testing.T) {
	c := sbHarness(t)
	sb := NewSideBar()
	before := sb.rebuilds.Load()
	sb.AddWidget(sbPanel("A", c, nil, nil, nil))
	if sb.rebuilds.Load() == before {
		t.Error("AddWidget did not rebuild the tree")
	}
}

// --- SB4: AddWidget contract (dedupe, wrap-once, no clobber, nil inert) ---

func TestSBAddWidgetDedupes(t *testing.T) {
	c := sbHarness(t)
	a := sbPanel("A", c, nil, nil, nil)
	sb := NewSideBar(a)
	sb.AddWidget(a) // duplicate add must be inert
	if len(sb.mObjects) != 1 {
		t.Fatalf("duplicate AddWidget grew the model to %d, want 1", len(sb.mObjects))
	}
	if got := len(sidebarTreeWidgets(sb)); got != 1 {
		t.Errorf("duplicate widget rendered %d times, want 1", got)
	}
	if got := sidebarTreeOccurrences(sb); got != 1 {
		t.Errorf("duplicate widget tree occurrence = %d, want 1 (no double-render)", got)
	}
}

func TestSBOnMinimizeFiresCallerOnce(t *testing.T) {
	c := sbHarness(t)
	calls := 0
	a := sbPanel("A", c, func(bool) { calls++ }, nil, nil)
	b := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)
	sb.AddWidget(a) // re-add: must not chain the caller callback again

	a.Minimize(true)
	a.OnMinimize(true) // simulate the user tapping the minimize button
	if calls != 1 {
		t.Errorf("caller OnMinimize fired %d times, want 1", calls)
	}
}

func TestSBAddWidgetDoesNotClobberMoveHooks(t *testing.T) {
	c := sbHarness(t)
	upCalls, downCalls := 0, 0
	a := sbPanel("A", c, nil,
		func(*MiniWidget) { upCalls++ },
		func(*MiniWidget) { downCalls++ })
	NewSideBar(a) // AddWidget runs inside

	a.OnMoveUp(a)
	a.OnMoveDown(a)
	if upCalls != 1 {
		t.Errorf("caller OnMoveUp fired %d times, want 1 (SideBar clobbered it)", upCalls)
	}
	if downCalls != 1 {
		t.Errorf("caller OnMoveDown fired %d times, want 1 (SideBar clobbered it)", downCalls)
	}
}

func TestSBAddWidgetNilInert(t *testing.T) {
	sbHarness(t)
	sb := NewSideBar()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AddWidget(nil) panicked: %v", r)
		}
	}()
	sb.AddWidget(nil)
	if len(sb.mObjects) != 0 {
		t.Errorf("nil widget appended, model size %d", len(sb.mObjects))
	}
}

func TestSBRemoveWidgetDetachesAndUnwires(t *testing.T) {
	c := sbHarness(t)
	aCaller := 0
	a := sbPanel("A", c, func(bool) { aCaller++ }, nil, nil)
	b := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)

	sb.RemoveWidget(a)
	for _, o := range sb.mObjects {
		if o == a {
			t.Error("RemoveWidget left A in the model")
		}
	}
	tree := sidebarTreeWidgets(sb)
	for _, o := range tree {
		if o == a {
			t.Error("RemoveWidget left A rendered in the tree")
		}
	}
	// A's hooks must be unwired back to its originals: the sidebar wrapper is
	// gone, so tapping minimize now fires only the caller callback and must NOT
	// rebuild the sidebar it was removed from.
	rebBefore := sb.rebuilds.Load()
	a.Minimize(true)
	a.OnMinimize(true)
	if aCaller != 1 {
		t.Errorf("caller OnMinimize after remove fired %d times, want 1", aCaller)
	}
	if sb.rebuilds.Load() != rebBefore {
		t.Error("removed widget's minimize still rebuilt the sidebar")
	}
}

func TestSBRemoveWidgetRestoresMoveHooks(t *testing.T) {
	c := sbHarness(t)
	upCalls := 0
	a := sbPanel("A", c, nil, func(*MiniWidget) { upCalls++ }, nil)
	sb := NewSideBar(a, sbPanel("B", c, nil, nil, nil))
	sb.RemoveWidget(a)

	a.OnMoveUp(a)
	if upCalls != 1 {
		t.Errorf("caller OnMoveUp after remove fired %d times, want 1 (wrapper not unwired)", upCalls)
	}
}

// TestSBRemovedTerminatorOffsetDropped (SB3 companion): removing a panel that
// terminated a divider region must not leave a stale offset entry behind (which
// would pin the detached — in the example, disposed — MiniWidget and hand a
// re-added panel a stale divider offset instead of the documented default).
func TestSBRemovedTerminatorOffsetDropped(t *testing.T) {
	c := sbHarness(t)
	a := sbPanel("A", c, nil, nil, nil)
	mb := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, mb, sbPanel("C", c, nil, nil, nil))

	splits := sidebarSplitsTopDown(sb)
	if len(splits) != 2 {
		t.Fatalf("want 2 splits, got %d", len(splits))
	}
	splits[0].SetOffset(0.25) // top divider, keyed by region terminator A
	sb.Rebuild()              // persist the dragged offset into sb.offsets

	sb.RemoveWidget(a) // A is the current top-divider terminator
	for k := range sb.offsets {
		if sb.indexOf(k) < 0 {
			t.Errorf("stale offset key for detached widget %q", k.headerLabel.GetText())
		}
	}

	// Re-adding A must start its divider at the default, not the stale 0.25.
	sb.AddWidget(a)
	after := sidebarSplitsTopDown(sb)
	if len(after) == 0 {
		t.Fatal("expected a divider after re-adding A")
	}
	if got := after[0].Offset; got < 0.49 || got > 0.51 {
		t.Errorf("re-added terminator split offset = %v, want default ~0.5 (stale offset regained)", got)
	}
}

// TestSBRemoveWidgetRestoresMoveButtonVisibility (SB4): the sidebar overrides a
// panel's move-button visibility while attached; RemoveWidget must restore the
// caller's original state (a showMove=false panel comes back hidden).
func TestSBRemoveWidgetRestoresMoveButtonVisibility(t *testing.T) {
	c := sbHarness(t)
	content := canvas.NewRectangle(color.Transparent)
	a := NewMiniWidget("A", true, 24, content, false, true, nil, false, nil,
		false, nil, nil, false, nil, nil, c) // showMove=false
	if a.moveUpBtn.Visible() {
		t.Fatal("precondition: showMove=false must start the move buttons hidden")
	}
	sb := NewSideBar(a, sbPanel("B", c, nil, nil, nil))
	if !a.moveUpBtn.Visible() {
		t.Fatal("sidebar (move enabled) should show the move buttons while attached")
	}

	sb.RemoveWidget(a)
	if a.moveUpBtn.Visible() || a.moveDownBtn.Visible() {
		t.Error("RemoveWidget must restore the caller's showMove=false (buttons hidden again)")
	}
}

// --- SB3: split offsets persist across a structural rebuild ---

func TestSBSplitOffsetsPersistAcrossRebuild(t *testing.T) {
	c := sbHarness(t)
	mid := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(
		sbPanel("A", c, nil, nil, nil),
		mid,
		sbPanel("C", c, nil, nil, nil))

	splits := sidebarSplitsTopDown(sb)
	if len(splits) != 2 {
		t.Fatalf("3 expanded panels → %d splits, want 2", len(splits))
	}
	splits[0].SetOffset(0.3)
	splits[1].SetOffset(0.7)

	// A real structural rebuild that returns to the SAME grouping (minimize then
	// restore one panel) must carry the user's divider offsets. The old code
	// rebuilt every Split fresh at the 0.5 default, snapping the dividers.
	sbMinimize(mid, true)
	sbMinimize(mid, false)
	after := sidebarSplitsTopDown(sb)
	if len(after) != 2 {
		t.Fatalf("minimize/restore changed split count to %d, want 2", len(after))
	}
	if got := after[0].Offset; got < 0.29 || got > 0.31 {
		t.Errorf("top split offset = %v after rebuild, want ~0.3 (SB3 reset to default)", got)
	}
	if got := after[1].Offset; got < 0.69 || got > 0.71 {
		t.Errorf("bottom split offset = %v after rebuild, want ~0.7 (SB3 reset to default)", got)
	}
}

// --- SB5: grouping edge cases render (no phantom blanks) ---

func TestSBAllExpandedNestedAndOrdered(t *testing.T) {
	c := sbHarness(t)
	a, b, d := sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil), sbPanel("C", c, nil, nil, nil)
	sb := NewSideBar(a, b, d)

	if len(sb.mObjects) != 3 {
		t.Fatalf("model has %d widgets, want 3", len(sb.mObjects))
	}
	if got := len(sidebarTreeWidgets(sb)); got != 3 {
		t.Errorf("all-expanded sidebar rendered %d widgets, want 3", got)
	}
	if got := sidebarTreeOccurrences(sb); got != 3 {
		t.Errorf("all-expanded tree occurrence = %d, want 3 (no double-render)", got)
	}
	if got := len(sidebarSplitsTopDown(sb)); got != 2 {
		t.Errorf("all-expanded 3-panel sidebar made %d splits, want 2", got)
	}
}

// sbMinimize drives a panel's minimize/restore through the FULL user chain
// (state flip + the OnMinimize callback the button invokes), which is what
// actually triggers the sidebar's structural rebuild.
func sbMinimize(mw *MiniWidget, min bool) {
	mw.Minimize(min)
	if mw.OnMinimize != nil {
		mw.OnMinimize(min)
	}
}

func TestSBSingleMinimizedRenders(t *testing.T) {
	c := sbHarness(t)
	a := sbPanel("A", c, nil, nil, nil)
	sb := NewSideBar(a)
	sbMinimize(a, true)

	if got := len(sidebarTreeWidgets(sb)); got != 1 {
		t.Errorf("single minimized panel rendered %d widgets, want 1 (SB5 blank gap)", got)
	}
}

func TestSBAllMinimizedRenders(t *testing.T) {
	c := sbHarness(t)
	a, b := sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)
	sbMinimize(a, true)
	sbMinimize(b, true)

	tree := sidebarTreeWidgets(sb)
	if len(tree) != 2 {
		t.Errorf("all-minimized sidebar rendered %d widgets, want 2 (SB5: headers vanished)", len(tree))
	}
}

func TestSBFirstMinimizedMixRenders(t *testing.T) {
	c := sbHarness(t)
	a, b := sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)
	sbMinimize(a, true) // first minimized, second expanded

	tree := sidebarTreeWidgets(sb)
	if len(tree) != 2 {
		t.Errorf("first-minimized mix rendered %d widgets, want 2", len(tree))
	}
}

func TestSBLastMinimizedMixRenders(t *testing.T) {
	c := sbHarness(t)
	a, b := sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)
	sbMinimize(b, true) // last minimized

	tree := sidebarTreeWidgets(sb)
	if len(tree) != 2 {
		t.Errorf("last-minimized mix rendered %d widgets, want 2", len(tree))
	}
}

func TestSBAlternatingRendersAll(t *testing.T) {
	c := sbHarness(t)
	mws := []*MiniWidget{
		sbPanel("A", c, nil, nil, nil), sbPanel("B", c, nil, nil, nil),
		sbPanel("C", c, nil, nil, nil), sbPanel("D", c, nil, nil, nil),
	}
	sb := NewSideBar(mws...)
	sbMinimize(mws[1], true)
	sbMinimize(mws[3], true)

	if got := len(sidebarTreeWidgets(sb)); got != 4 {
		t.Errorf("alternating min/render gave %d widgets, want 4", got)
	}
}

func TestSBHiddenWidgetExcludedThenReAdded(t *testing.T) {
	c := sbHarness(t)
	a := sbPanel("A", c, nil, nil, nil)
	b := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)

	a.Hide()
	sb.Rebuild()
	if got := len(sidebarTreeWidgets(sb)); got != 1 {
		t.Errorf("hidden widget still rendered: %d widgets, want 1", got)
	}

	a.Show()
	sb.Rebuild()
	if got := len(sidebarTreeWidgets(sb)); got != 2 {
		t.Errorf("re-shown widget not restored: %d widgets, want 2", got)
	}
}

func TestSBEmptySidebarRendersNothing(t *testing.T) {
	sb := NewSideBar()
	sb.Resize(fyne.NewSize(300, 400))
	if got := len(sb.mContent.Objects); got != 0 {
		t.Errorf("empty sidebar rendered %d top objects, want 0", got)
	}
}

func TestSBMoveUpDownReorders(t *testing.T) {
	c := sbHarness(t)
	a := sbPanel("A", c, nil, nil, nil)
	b := sbPanel("B", c, nil, nil, nil)
	sb := NewSideBar(a, b)

	sb.moveDownChild(a) // A goes below B
	if got := modelNames(sb); got[0] != "B" || got[1] != "A" {
		t.Errorf("after moveDown(A) order = %v, want [B A]", got)
	}
	sb.moveUpChild(a) // back up
	if got := modelNames(sb); got[0] != "A" || got[1] != "B" {
		t.Errorf("after moveUp(A) order = %v, want [A B]", got)
	}
}

// --- benchmarks (SB3 rebuild churn pricing) ---

func benchSideBar(b *testing.B, n int) *SideBar {
	a := test.NewApp()
	b.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(600, 600))
	c := win.Canvas()
	mws := make([]*MiniWidget, n)
	for i := range mws {
		mws[i] = sbPanel(string(rune('A'+i)), c, nil, nil, nil)
	}
	return NewSideBar(mws...)
}

// BenchmarkSideBarRebuild prices a full structural teardown + rebuild of an
// 8-panel all-expanded sidebar (the minimize/move churn path).
func BenchmarkSideBarRebuild(b *testing.B) {
	sb := benchSideBar(b, 8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sb.fullRefresh = true
		sb.Refresh()
	}
}

// BenchmarkSideBarInvalidateNoop prices the common repaint-only refresh (no
// structural change): the flat, non-rebuilding path.
func BenchmarkSideBarInvalidateNoop(b *testing.B) {
	sb := benchSideBar(b, 8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sb.Refresh()
	}
}

// Post-review pin (2026-12-28, MainWindow arc MW9): rail visibility follows
// the panel set — empty ctor starts hidden, AddWidget shows on the
// empty→non-empty edge, RemoveWidget hides again on the last detach. A manual
// caller Hide holds until the next model change (re-show on AddWidget).
func TestSBVisibilityFollowsPanelSet(t *testing.T) {
	c := sbHarness(t)

	empty := NewSideBar()
	if empty.Visible() {
		t.Fatal("an empty sidebar must start hidden")
	}

	p := sbPanel("P", c, nil, nil, nil)
	empty.AddWidget(p)
	if !empty.Visible() {
		t.Fatal("the first panel must show the rail (invisible-panel trap)")
	}

	empty.RemoveWidget(p)
	if empty.Visible() {
		t.Fatal("removing the last panel must hide the rail")
	}

	pre := NewSideBar(sbPanel("Q", c, nil, nil, nil))
	if !pre.Visible() {
		t.Fatal("a populated sidebar must start visible")
	}
	pre.Hide()
	pre.AddWidget(sbPanel("R", c, nil, nil, nil))
	if !pre.Visible() {
		t.Fatal("a manual Hide holds only until the next model change")
	}
}
