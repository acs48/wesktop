// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Ribbon revision tests (2026-12-21 arc, backlog R1..R7): the open-submenu
// popup lifecycle across rebuilds, the vertical-stack height formula, the
// nil-window constructor guard, and the semantic pins the fyne.Do/coalescing
// rework must preserve.
//
// NOTE (AGENTS threading contract): the test driver runs fyne.Do INLINE on the
// calling goroutine, so the marshalling itself cannot be unit-pinned here —
// only the semantics (what is rebuilt, when, and what a stale popup/disposed
// ribbon must not do). Real-driver verification: example_ribbon via fyne serve
// (live-update buttons rebuild + repaint, popups dismiss, console clean).

func r12Window(t *testing.T) fyne.Window {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	t.Cleanup(win.Close)
	return win
}

// r12Tree: root -> "Group" (MiniWidget) -> [Direct (button), Sub1 (submenu),
// Sub2 (submenu)]. Returns the ribbon plus the two submenu buttons.
func r12Tree(t *testing.T, win fyne.Window) (*Ribbon, *ActionItem, *FlexButton, *FlexButton) {
	t.Helper()
	noop := func(int) {}
	icon := []fyne.Resource{theme.DocumentIcon()}
	leaf := func(n string) *ActionItem {
		return NewActionItem(n, n+" description", false, false,
			icon, false, false, false, 0, noop, nil)
	}
	sub1 := NewActionItem("Sub1", "sub one", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("S1a"), leaf("S1b")})
	sub2 := NewActionItem("Sub2", "sub two", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("S2a"), leaf("S2b")})
	group := NewActionItem("Group", "group", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("Direct"), sub1, sub2})
	root := NewActionItem("Home", "home tab", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{group})

	rib := NewRibbonFromActionItem(root, 76., 20., 3, 2, nil, win)

	mw, ok := rib.container.Objects[0].(*MiniWidget)
	if !ok {
		t.Fatalf("harness: first ribbon object is %T, want *MiniWidget", rib.container.Objects[0])
	}
	hbox, ok := mw.externalContent.(*fyne.Container)
	if !ok {
		t.Fatalf("harness: group content is %T, want *fyne.Container", mw.externalContent)
	}
	b1, ok := hbox.Objects[1].(*FlexButton)
	if !ok {
		t.Fatalf("harness: submenu slot 1 is %T, want *FlexButton", hbox.Objects[1])
	}
	b2, ok := hbox.Objects[2].(*FlexButton)
	if !ok {
		t.Fatalf("harness: submenu slot 2 is %T, want *FlexButton", hbox.Objects[2])
	}
	return rib, root, b1, b2
}

func r12OverlayCount(win fyne.Window) int {
	return len(win.Canvas().Overlays().List())
}

// r12LivePopup returns the focused popup menu if a submenu popup is open.
func r12LivePopup(t *testing.T, win fyne.Window) *widget.PopUpMenu {
	t.Helper()
	f := win.Canvas().Focused()
	if f == nil {
		return nil
	}
	pm, ok := f.(*widget.PopUpMenu)
	if !ok {
		t.Fatalf("harness: focused object is %T, want *widget.PopUpMenu", f)
	}
	return pm
}

// TestR12RebuildDismissesOpenSubmenu (RED before R2): a structural root publish
// while a submenu popup is open must not leave a visible popup whose
// ActionableMenu the rebuild just disposed (stale menu + overlay retention).
func TestR12RebuildDismissesOpenSubmenu(t *testing.T) {
	win := r12Window(t)
	rib, root, b1, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	b1.Tapped(&fyne.PointEvent{})
	if r12OverlayCount(win) != 1 {
		t.Fatal("harness: tapping the submenu button did not open a popup")
	}

	root.SetActions(root.subActions...) // structural write (bumps revision): full rebuild

	if n := r12OverlayCount(win); n != 0 {
		t.Errorf("rebuild left %d overlay(s) open over the disposed menu tree; want 0", n)
	}
}

// TestR12OnlyOneLivePopup (RED before R2): showing a submenu must replace any
// popup the ribbon still tracks — the widget must never accumulate popups.
func TestR12OnlyOneLivePopup(t *testing.T) {
	win := r12Window(t)
	rib, _, b1, b2 := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	b1.Tapped(&fyne.PointEvent{})
	if r12OverlayCount(win) != 1 {
		t.Fatal("harness: first submenu tap did not open a popup")
	}
	b2.Tapped(&fyne.PointEvent{})
	if n := r12OverlayCount(win); n != 1 {
		t.Errorf("two submenu taps left %d overlays, want the first replaced (1)", n)
	}

	if pm := r12LivePopup(t, win); pm != nil {
		pm.Dismiss() // natural dismiss path (outside-tap / item-select / Escape)
	}
	if n := r12OverlayCount(win); n != 0 {
		t.Errorf("dismiss left %d overlay(s), want 0", n)
	}
	b1.Tapped(&fyne.PointEvent{}) // re-show after dismiss must still work
	if r12OverlayCount(win) != 1 {
		t.Error("re-show after dismiss did not open a popup")
	}
}

// TestR12SubmenuPopupNoAccumulation (pin): the normal open→dismiss→open cycle
// must not grow overlays; Dispose with an open popup must not panic.
func TestR12SubmenuPopupNoAccumulation(t *testing.T) {
	win := r12Window(t)
	_, _, b1, _ := r12Tree(t, win)

	for i := 0; i < 3; i++ {
		b1.Tapped(&fyne.PointEvent{})
		if n := r12OverlayCount(win); n != 1 {
			t.Fatalf("iteration %d: overlay count %d after tap, want 1", i, n)
		}
		if pm := r12LivePopup(t, win); pm != nil {
			pm.Dismiss()
		}
		if n := r12OverlayCount(win); n != 0 {
			t.Fatalf("iteration %d: dismiss left %d overlays, want 0", i, n)
		}
	}
}

// r12StackRibbon builds root -> "Group" (MiniWidget) -> "Stack"
// (non-container sub-group, 3 leaves ≤ lines) so buildL1Actions takes the
// EquallySpacedPaddedVBox branch; returns the ribbon and that stack box.
func r12StackRibbon(t *testing.T, win fyne.Window, maxSize float32) *Ribbon {
	t.Helper()
	noop := func(int) {}
	icon := []fyne.Resource{theme.DocumentIcon()}
	leaf := func(n string) *ActionItem {
		return NewActionItem(n, n+" d", false, false, icon, false, false, false, 0, noop, nil)
	}
	stack := NewActionItem("Stack", "stack", false, false, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("A"), leaf("B"), leaf("C")})
	group := NewActionItem("Group", "group", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{stack})
	root := NewActionItem("Home", "home", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{group})
	return NewRibbonFromActionItem(root, maxSize, 20, 3, 2, nil, win)
}

func r12StackBox(t *testing.T, rib *Ribbon) *fyne.Container {
	t.Helper()
	stackBox, ok := rib.container.Objects[0].(*MiniWidget).externalContent.(*fyne.Container).Objects[0].(*fyne.Container)
	if !ok {
		t.Fatal("harness: Stack did not render as the vertical sub-group container")
	}
	return stackBox
}

// TestR12VerticalStackHeightFormula (RED before R3): the per-line height the
// ribbon hands FlexButtons must match what EquallySpacedPaddedVBox.Layout
// actually allocates — (maxSize - padding*(n-1)) / n, clamped at zero — not
// maxSize/n - padding*(n-1), which over-subtracts padding*(n-2).
func TestR12VerticalStackHeightFormula(t *testing.T) {
	win := r12Window(t)
	const maxSize = float32(100)
	rib := r12StackRibbon(t, win, maxSize)
	t.Cleanup(rib.Dispose)

	stackBox := r12StackBox(t, rib)
	want := nonNegativeF((maxSize - theme.Padding()*float32(3-1)) / float32(3))
	for i, o := range stackBox.Objects {
		fb, ok := o.(*FlexButton)
		if !ok {
			t.Fatalf("line %d is %T, want *FlexButton", i, o)
		}
		if got := fb.MinSize().Height; got != want {
			t.Errorf("line %d MinSize().Height = %v, want the EquallySpacedPaddedVBox strip %v", i, got, want)
		}
	}
}

// TestR12VerticalStackHeightClamped (RED before R3): a maxSize smaller than
// the total gaps must clamp the per-line height at zero, not hand FlexButtons
// a negative fullHeight.
func TestR12VerticalStackHeightClamped(t *testing.T) {
	win := r12Window(t)
	rib := r12StackRibbon(t, win, 2)
	t.Cleanup(rib.Dispose)

	stackBox := r12StackBox(t, rib)
	for i, o := range stackBox.Objects {
		if h := o.(*FlexButton).MinSize().Height; h < 0 {
			t.Errorf("line %d MinSize().Height = %v, want >= 0 (gap-clamped)", i, h)
		}
	}
}

// TestR12NilWindowGuardPanic (RED before R4): a non-nil item needs a canvas
// for every built widget — the constructor must fail with the documented
// guard message, not an opaque nil-pointer dereference mid-build.
func TestR12NilWindowGuardPanic(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewRibbonFromActionItem(item, ..., nil window) must panic")
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, "window") {
			t.Errorf("panic was %q, want the documented nil-window guard message", msg)
		}
	}()
	root := NewActionItem("Home", "home", false, true, []fyne.Resource{theme.HomeIcon()},
		false, false, false, 0, nil, nil)
	NewRibbonFromActionItem(root, 60, 20, 2, 2, nil, nil)
}

// TestR12NilItemNilWindowInert (pin): the nil-item path needs no window —
// it stays the documented inert construction.
func TestR12NilItemNilWindowInert(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	rib := NewRibbonFromActionItem(nil, 60, 20, 2, 2, nil, nil)
	if rib == nil {
		t.Fatal("nil-item ribbon must still be constructed")
	}
	if tab := rib.GetTabItem(); tab == nil || tab.Text != "" {
		t.Errorf("nil-item tab = %+v, want empty text", tab)
	}
	if rib.IsListening() {
		t.Error("nil-item ribbon has no publisher — StopListening must mark it inert")
	}
}

// TestR12TabItemTitleSync (pin): a root rename must flow to the shared TabItem
// (the parent Tabs header repaints on its own next refresh — documented).
func TestR12TabItemTitleSync(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	if got := rib.GetTabItem().Text; got != "Home" {
		t.Fatalf("initial tab text = %q, want %q", got, "Home")
	}
	root.SetName("Renamed")
	if got := rib.GetTabItem().Text; got != "Renamed" {
		t.Errorf("tab text after root rename = %q, want %q", got, "Renamed")
	}
}

// TestR12MenuCountBoundedAcrossRebuilds (pin, extends TestP02RibbonRebuildNoGrowth):
// submenu menus must not accumulate across rebuilds — the live set stays at one
// build's worth and every previous generation stopped listening.
func TestR12MenuCountBoundedAcrossRebuilds(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	gen0 := rib.menus
	if len(gen0) == 0 {
		t.Fatal("harness: tree built no submenu menus")
	}
	for i := 0; i < 4; i++ {
		root.SetActions(root.subActions...) // structural write: real rebuild each pass
	}
	if got := len(rib.menus); got != len(gen0) {
		t.Errorf("live submenu menus = %d after 4 rebuilds, want %d (one build's worth)", got, len(gen0))
	}
	for i, m := range gen0 {
		if m.IsListening() {
			t.Errorf("generation-0 submenu menu %d still listening after rebuilds", i)
		}
	}
	for i, m := range rib.menus {
		if !m.IsListening() {
			t.Errorf("current submenu menu %d not listening — rebuild lost it", i)
		}
	}
}

// TestR12RootShapeSemantics (pin, documents the quirk): a root with nil
// subActions renders the ROOT itself as the single group; an explicitly empty
// (non-nil) slice renders nothing.
func TestR12RootShapeSemantics(t *testing.T) {
	win := r12Window(t)
	icon := []fyne.Resource{theme.HomeIcon()}
	root := NewActionItem("Solo", "solo", false, false, icon, false, false, false, 0,
		func(int) {}, nil)

	rib := NewRibbonFromActionItem(root, 60, 20, 2, 2, nil, win)
	t.Cleanup(rib.Dispose)

	if got := len(rib.container.Objects); got != 1 {
		t.Fatalf("nil-subActions root built %d groups, want 1 (the root as group)", got)
	}
	if _, ok := rib.container.Objects[0].(*MiniWidget); !ok {
		t.Fatalf("root group is %T, want *MiniWidget", rib.container.Objects[0])
	}

	root.SetActions() // variadic no-args -> nil slice -> still the root-as-group shape
	if got := len(rib.container.Objects); got != 1 {
		t.Errorf("after SetActions() (nil slice): %d groups, want 1", got)
	}

	empty := []*ActionItem{}
	root.SetActions(empty...) // explicitly empty, non-nil slice -> empty bar
	if got := len(rib.container.Objects); got != 0 {
		t.Errorf("after SetActions(empty non-nil slice): %d groups, want 0", got)
	}
}

// TestR12PropertyOnlyPublishSkipsRebuild (RED before Arc 1): a root publish
// that carries NO structural change is a property-only publish — the bound
// MiniWidget/FlexButton listeners already applied it in place, so buildContent
// must be skipped entirely and the live generation kept. This is the whole-bar
// equivalent of the FlexButton/MiniWidget "no-change publish is cheap" gates:
// Disable/Enable-type presses must not tear down and rebuild the bar.
//
// The root's SUBTREE revision is the signal (structural writes anywhere bump
// it; property setters never do). It is RED on the pre-Arc-1 ribbon, which
// rebuilt on every root publish regardless of kind.
func TestR12PropertyOnlyPublishSkipsRebuild(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	group := root.subActions[0]
	live := rib.container.Objects[0]

	group.Disable(true)     // property write: never bumps the revision
	root.NewDataAvaliable() // root publish, structurally inert

	if got := rib.container.Objects[0]; got != live {
		t.Errorf("property-only publish rebuilt the bar: Objects[0] %p -> %p", live, got)
	}
	if mw, ok := live.(*MiniWidget); ok && mw.disposed.Load() {
		t.Error("property-only publish disposed the live MiniWidget; buildContent was not skipped")
	}
}

// TestR12PropertyOnlySyncsTabTitle (pin, Arc 1): the skip path still keeps the
// shared TabItem title in sync with a root rename, because the Ribbon holds the
// TabItem pointer the parent Tabs shows (the header repaints on its own next
// refresh — documented). buildContent is skipped, but the title is not a
// structural concern.
func TestR12PropertyOnlySyncsTabTitle(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	live := rib.container.Objects[0]
	root.SetName("Home2") // property-only publish on the root

	if got := rib.GetTabItem().Text; got != "Home2" {
		t.Errorf("tab text after property-only root rename = %q, want %q", got, "Home2")
	}
	if rib.container.Objects[0] != live {
		t.Error("property-only root rename rebuilt the bar; want the skip path")
	}
}

// TestR12StructuralPublishStillRebuilds (pin, Arc 1): a same-content
// SetActions rewrite IS a structural write — it bumps the revision even though
// the child pointers are unchanged — so the bar must rebuild (the
// deep-mutate/rewrite shape the model documents). Guards the "counts WRITES"
// half of the contract against a future content-diff "simplification".
func TestR12StructuralPublishStillRebuilds(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	live := rib.container.Objects[0]
	root.SetActions(root.subActions...) // same children, structural write

	if rib.container.Objects[0] == live {
		t.Error("same-content SetActions did not rebuild; the revision counts writes, not content")
	}
	if mw, ok := live.(*MiniWidget); ok && !mw.disposed.Load() {
		t.Error("structural publish kept the old MiniWidget alive; rebuild did not run")
	}
}

// TestR12DisposedReaderInert (pin, must survive the fyne.Do rework): a reader
// call on a disposed ribbon reports false and never touches the tree; a queued
// or post-dispose publish cannot resurrect a rebuild.
func TestR12DisposedReaderInert(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)

	rib.Dispose()
	if rib.NewDataReader() {
		t.Error("NewDataReader on a disposed ribbon must report false")
	}
	if got := len(rib.container.Objects); got != 0 {
		t.Errorf("disposed ribbon rebuilt: %d objects after Dispose", got)
	}
	root.NewDataAvaliable()
	if got := len(rib.container.Objects); got != 0 {
		t.Errorf("publish after Dispose resurrected %d objects", got)
	}
}

// TestR12ReaderCoalescingFlag (pin, R1): each reader call must leave the
// rebuildPending flag cleared under the test driver (fyne.Do runs inline, so
// applyRebuild clears it before returning) and the rebuild must have run. This
// pins the Swap-before-Do / clear-at-top contract; the actual burst-collapsing
// is WASM-only (the real driver queues applyRebuild).
func TestR12ReaderCoalescingFlag(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	gen1mw := rib.container.Objects[0].(*MiniWidget)
	root.SetActions(root.subActions...) // structural write: forces a rebuild to pin

	if rib.rebuildPending.Load() {
		t.Error("rebuildPending left set after an inline applyRebuild — flag not cleared at closure top")
	}
	if !gen1mw.disposed.Load() {
		t.Error("root publish did not rebuild the bar")
	}
}

// TestR12WorkerPublishRebuilds (semantics pin): a publish from a worker
// goroutine must produce the rebuild (inline under the test driver; the real
// driver defers it to the UI goroutine — WASM-verified).
func TestR12WorkerPublishRebuilds(t *testing.T) {
	win := r12Window(t)
	rib, root, _, _ := r12Tree(t, win)
	t.Cleanup(rib.Dispose)

	gen1mw := rib.container.Objects[0].(*MiniWidget)

	done := make(chan struct{})
	go func() {
		root.AppendActions(NewActionItem("Late", "late", false, true,
			[]fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil, nil))
		root.NewDataAvaliable()
		close(done)
	}()
	<-done

	if !gen1mw.disposed.Load() {
		t.Error("worker publish did not rebuild: generation-1 MiniWidget still alive")
	}
	if got := len(rib.container.Objects); got != 2 {
		t.Errorf("after worker rebuild: %d groups, want 2", got)
	}
}

// TestR12RemovalNetZeroRebuilds (RED before the Arc-1 cancellation fix): a
// SetActions that DROPS a child carrying prior structural revisions must still
// rebuild. With a naive ++ bump the writer's +1 cancels the removed child's own
// subtree revision, the root's SubtreeRevision returns to the cached value, and
// the gate wrongly treats the removal as property-only and ghosts the outgoing
// group. SetActions now absorbs the outgoing children's revisions so the tree
// sum can only increase — this pins that the removal is detected.
func TestR12RemovalNetZeroRebuilds(t *testing.T) {
	win := r12Window(t)
	icon := []fyne.Resource{theme.DocumentIcon()}
	leaf := func(n string) *ActionItem {
		return NewActionItem(n, n, false, false, icon, false, false, false, 0, func(int) {}, nil)
	}
	// G carries one prior structural write (AppendActions -> structRev 1), so
	// dropping it nets the subtree sum back to the cached value under a naive ++.
	g := NewActionItem("G", "g", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("g1")})
	g.AppendActions(leaf("g2"))
	h := NewActionItem("H", "h", false, true, icon, false, false, false, 0, nil,
		[]*ActionItem{leaf("h1")})
	root := NewActionItem("R", "r", false, false, icon, false, false, false, 0, nil,
		[]*ActionItem{g, h})

	rib := NewRibbonFromActionItem(root, 76., 20., 3, 2, nil, win)
	t.Cleanup(rib.Dispose)
	if got := len(rib.container.Objects); got != 2 {
		t.Fatalf("harness: %d groups, want 2", got)
	}
	g0 := rib.container.Objects[0]

	root.SetActions(h) // drop the rev-carrying G: the naive net-zero case

	if got := len(rib.container.Objects); got != 1 {
		t.Errorf("net-zero removal did not rebuild: %d groups remain (G ghosted); want 1", got)
	}
	if rib.container.Objects[0] == g0 {
		t.Error("net-zero removal kept the outgoing group pointer; buildContent was skipped")
	}
}

// --- benchmarks -------------------------------------------------------------

// r12BenchTree: 4 groups, each with 2 leaves + one submenu container
// (2 leaves) — a representative ribbon bar.
func r12BenchTree() *ActionItem {
	noop := func(int) {}
	icon := []fyne.Resource{theme.DocumentIcon()}
	leaf := func(n string) *ActionItem {
		return NewActionItem(n, n+" d", false, false, icon, false, false, false, 0, noop, nil)
	}
	group := func(n string) *ActionItem {
		return NewActionItem(n, n+" d", false, true, icon, false, false, false, 0, nil,
			[]*ActionItem{
				leaf(n + "/a"),
				leaf(n + "/b"),
				NewActionItem(n+"/Sub", "sub d", false, true, icon, false, false, false, 0, nil,
					[]*ActionItem{leaf(n + "/s1"), leaf(n + "/s2")}),
			})
	}
	children := make([]*ActionItem, 0, 4)
	for _, g := range []string{"File", "Edit", "View", "Tools"} {
		children = append(children, group(g))
	}
	return NewActionItem("Home", "home", false, true, icon, false, false, false, 0, nil, children)
}

// BenchmarkRibbonBuild prices the full construction (bar + menus + subtrees).
func BenchmarkRibbonBuild(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	defer win.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rib := NewRibbonFromActionItem(r12BenchTree(), 76., 20., 3, 2, nil, win)
		rib.Dispose()
	}
}

// BenchmarkRibbonRebuild prices the rebuild path — the teardown + rebuild of the
// identical tree triggered by a STRUCTURAL write (inline under the test driver;
// the CPU the R1 coalescing amortizes across publish bursts). Arc 1 gated the
// rebuild on the structural revision, so a bare publish no longer rebuilds:
// this loop must bump the revision each pass (same-content SetActions rewrite)
// to keep pricing the full rebuild.
func BenchmarkRibbonRebuild(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	defer win.Close()

	root := r12BenchTree()
	rib := NewRibbonFromActionItem(root, 76., 20., 3, 2, nil, win)
	defer rib.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root.SetActions(root.subActions...) // structural write: full rebuild
	}
}

// BenchmarkRibbonPublishPropertyOnly prices the Arc 1 skip path: a root publish
// with no structural change (revision unchanged) must skip buildContent and run
// in ~0 allocations, against the ~38k of BenchmarkRibbonRebuild. This is the
// cost of a Disable/Enable-type press that used to tear the whole bar down.
func BenchmarkRibbonPublishPropertyOnly(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	defer win.Close()

	root := r12BenchTree()
	rib := NewRibbonFromActionItem(root, 76., 20., 3, 2, nil, win)
	defer rib.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		root.NewDataAvaliable() // property-only publish: revision-gated skip
	}
}
