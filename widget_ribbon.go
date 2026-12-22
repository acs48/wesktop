// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"
	"github.com/acs48/wesktop/dataconnector"
)

/*
Ribbon is a ribbon-style toolbar widget that rebuilds its layout from the
hierarchy of an ActionItem: every root sub-action becomes a MiniWidget group,
whose children render as FlexButtons, stacked sub-groups or popup-submenu
buttons depending on the 'lines'/'cols' thresholds. Overflow uses
container.NewHScroll (via GetTabItem) instead of a custom renderer, and
DataListenerBase is embedded for lifecycle management.

# Model

The Ribbon listens to the ROOT item only (publisher-listener pattern):

  - Property changes on any item (SetName, SetState, Disable, Hide, Minimize,
    SetDescription) update the MiniWidgets/FlexButtons bound to THAT item in
    place — those widgets keep their own listeners. A root publish that carries
    no structural change is therefore a no-op for the bar: applyRebuild detects
    it (unchanged root SubtreeRevision) and SKIPS the rebuild.
  - Structural changes require a publish on the ROOT: the Ribbon then rebuilds
    the entire bar and disposes the outgoing subtree (MiniWidgets, FlexButtons,
    submenu menus), so nothing accumulates across rebuilds. Call
    SetActions/AppendActions on any item, then rootItem.NewDataAvaliable()
    (legacy spelling — keep it). The rebuild is gated on the structural
    revision, NOT on child pointers: a deep mutation + root publish keeps the
    root's child pointers equal, and a same-content SetActions rewrite must
    still rebuild, so the Ribbon must not (and does not) diff-skip on pointers.

# Layer Structure

The Ribbon renders ActionItem hierarchies with automatic layout decisions:

  - Layer 1: Top-level items rendered as MiniWidgets in a horizontal layout
  - Layer 2: Container items rendered as vertical subgroups within MiniWidgets
  - Layer 3: Horizontal layout of buttons/sub-groups (up to 'lines' items)
  - Layer 4: Vertical subgroup (up to 'cols' items) with popup for overflow
  - Layer 5+: Always rendered as popup menus

The 'lines' and 'cols' parameters control when items switch to popup menus:
  - If sub-actions exceed 'lines', use popup menu
  - If sub-actions exceed 'cols' at layer 4, use popup menu

A root with nil subActions renders the ROOT itself as the single group; an
explicitly empty (non-nil) slice renders nothing.

# Threading

ActionItem setters publish on the CALLER's goroutine, so a root publish is
safe from any goroutine: NewDataReader marshals the whole rebuild through
fyne.Do (never DoAndWait — see the dataconnector package contract) and
COALESCES bursts — at most one rebuild is queued. The rebuild — widget
construction AND teardown of the outgoing subtree (Dispose chains, tooltip
popups, overlays) — therefore always runs on the UI goroutine. A rebuild
queued before Dispose is inert.

# Ownership

The Ribbon owns and disposes everything buildContent builds: its MiniWidget
groups (with the content installed via SetContent) and the ActionableMenu
submenu trees. A disposed Ribbon never rebuilds again, even if the shared item
keeps publishing. Call Dispose() when the ribbon is detached for good; it must
run on the UI goroutine.

# Popups and tab title

Submenu buttons open a widget.PopUpMenu on the ribbon's canvas; the Ribbon
tracks the open popup and hides it on the next submenu show, on every rebuild
and on Dispose, so stale popups never outlive their menu tree. GetTabItem
exposes the Ribbon's container.TabItem for a Tabs container; a root rename
updates its Text on rebuild, but the parent Tabs header repaints only on its
own next refresh (the Ribbon holds no Tabs reference).

# Usage

To create a Ribbon:

```go
// Create action hierarchy
rootItem := NewActionItem("File", "File operations", false, false,

	[]fyne.Resource{theme.FileApplicationIcon()}, false, false, false, 0, nil, []*ActionItem{
		NewActionItem("New", "Create new", true, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(i int) {}, nil),
		NewActionItem("Open", "Open file", true, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, func(i int) {}, nil),
	})

// Create ribbon
ribbon := NewRibbonFromActionItem(rootItem, 60, 20, 2, 2, nil, window)

// Add to UI
window.SetContent(container.NewBorder(ribbon, nil, nil, nil, mainContent))
```

# Dynamic Updates

  - Property changes (state, hidden, disabled): propagate automatically via the
    setter on the item, updating the bound widgets in place; a root publish with
    no structural change is a no-op for the bar (the rebuild is revision-gated)
  - Structural changes (add/remove actions): call rootItem.NewDataAvaliable()
    for the full rebuild (safe from any goroutine); a same-content SetActions
    rewrite is a structural write and still rebuilds
  - When done: call ribbon.Dispose() to release resources and stop listening
*/
type Ribbon struct {
	widget.BaseWidget

	dataconnector.DataListenerBase
	item           *ActionItem
	disposed       atomic.Bool // set by Dispose; a disposed ribbon never rebuilds
	rebuildPending atomic.Bool // coalesces queued rebuilds; see NewDataReader

	// lastStructRev caches the root's SubtreeRevision at the last real rebuild.
	// UI-goroutine-only (read/written in applyRebuild, seeded in the
	// constructor). applyRebuild skips buildContent when a root publish leaves
	// it unchanged — a property-only publish that the bound MiniWidget /
	// FlexButton listeners already applied in place. Do NOT replace this with a
	// child-pointer diff: a deep mutate + root publish keeps the pointers
	// equal, and a same-content SetActions rewrite must still rebuild (the
	// revision counts structural WRITES, not content).
	lastStructRev uint64

	maxSize, headerSize float32
	lines, cols         int

	container *fyne.Container

	menus []*ActionableMenu // submenu trees built by buildContent, disposed on content teardown

	// livePopup is the submenu popup currently tracked by the ribbon (nil when
	// none). UI-goroutine-only state, like the rest of the widget: tap dispatch
	// and the marshalled rebuild share it.
	livePopup *widget.PopUpMenu

	tabItem container.TabItem

	toolTipper binding.String
	window     fyne.Window
}

// NewRibbonFromActionItem creates a Ribbon bound to the root ActionItem and
// builds its initial content. maxSize is the vertical budget handed to
// stacked sub-groups, headerSize the header/text height, and lines/cols the
// thresholds at which items switch to popup submenus (see the Ribbon type doc
// for the layering model). toolTipper is an optional status-bar binding —
// pass nil for the 2 s hover popup path. w provides the canvas for popups and
// tooltips: it may be nil ONLY when item is nil (the inert ribbon renders
// nothing); with an item it panics with a clear guard message.
//
// The listener registration happens at the END of construction, so a
// concurrent publish can never interleave a rebuild with the initial build.
// A nil item yields an empty, inert ribbon (documented no-panic contract).
func NewRibbonFromActionItem(item *ActionItem, maxSize, headerSize float32, lines, cols int, toolTipper binding.String, w fyne.Window) *Ribbon {
	if item != nil && w == nil {
		logutil.Error("ribbon", "NewRibbonFromActionItem called with non-nil item and nil window")
		panic("wesktop: NewRibbonFromActionItem requires a non-nil window when item is non-nil")
	}
	rib := &Ribbon{
		item:       item,
		maxSize:    maxSize,
		headerSize: headerSize,
		lines:      lines,
		cols:       cols,
		container:  container.NewHBox(),
		toolTipper: toolTipper,
		window:     w,
	}

	rib.ExtendBaseWidget(rib)

	name := ""
	if item != nil {
		name = item.name
	} else {
		logutil.Debug("ribbon", "nil root ActionItem: ribbon starts empty and inert")
	}

	rib.buildContent()
	if item != nil {
		// Seed the structural-revision baseline for the just-built tree so the
		// first property-only root publish correctly reads as "no rebuild".
		rib.lastStructRev = item.SubtreeRevision()
	}

	rib.tabItem = *container.NewTabItem(name, container.NewHScroll(rib.container))

	if item != nil {
		// Register last: the initial build above already reflects the item, and
		// a publish landing mid-construction must not run a second buildContent
		// against the half-built widget (MiniWidget P0-6 constructor ordering).
		item.AddListener(rib)
	} else {
		// Inert parity with the MiniWidget nil-refresher tail (F7): without a
		// publisher this listener is dead from birth.
		rib.StopListening()
	}

	return rib
}

// CreateRenderer implements the fyne.Widget interface.
func (rib *Ribbon) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(rib.container)
}

// buildContent reconstructs the ribbon content from the current ActionItem
// state. The previously built subtree is disposed first: Fyne v2.7 never
// disposes widgets on removal, and every rebuild would otherwise leave the old
// MiniWidget/FlexButton trees and their ActionableMenu submenus registered as
// listeners on the shared ActionItem forever. UI-goroutine-only: the
// constructor calls it directly, afterwards it runs exclusively from
// applyRebuild (behind the fyne.Do boundary).
func (rib *Ribbon) buildContent() {
	if rib.item == nil {
		return
	}
	logutil.Debug("ribbon", "rebuilding content from %d sub-action(s)", len(rib.item.subActions))
	rib.disposeContent()
	if rib.item.subActions != nil {
		for _, subitm := range rib.item.subActions {
			rib.container.Add(rib.buildMiniWidget(subitm))
		}
	} else {
		rib.container.Add(rib.buildMiniWidget(rib.item))
	}
}

// disposeContent disposes the live ribbon content subtree, dismisses any
// submenu popup still open (its menu belongs to the outgoing generation),
// disposes the submenu menu trees built with it (their menu items register as
// listeners on the shared ActionItems but the menus themselves live only in
// OnTapped closures, outside the container), and empties the content
// container. UI-goroutine-only.
func (rib *Ribbon) disposeContent() {
	if rib.livePopup != nil {
		rib.livePopup.Hide()
		rib.livePopup = nil
	}
	nObj, nMenu := len(rib.container.Objects), len(rib.menus)
	if nObj > 0 || nMenu > 0 {
		logutil.Debug("ribbon", "tearing down content: %d widget(s), %d submenu menu(s) disposed", nObj, nMenu)
	}
	for _, o := range rib.container.Objects {
		disposeTree(o)
	}
	rib.container.RemoveAll()
	for _, m := range rib.menus {
		m.Dispose()
	}
	rib.menus = nil
}

// newSubmenuActionableMenu builds the submenu menu for item's sub-actions and
// registers it so disposeContent disposes it on the next rebuild or Dispose.
func (rib *Ribbon) newSubmenuActionableMenu(item *ActionItem) *ActionableMenu {
	am := NewActionableMenu2(item.subActions...)
	rib.menus = append(rib.menus, am)
	return am
}

// showSubmenu displays sMenu as a popup anchored at rel (relative to anchor)
// on the ribbon canvas, replacing any popup the ribbon still tracks so the
// bar never accumulates overlays. UI-goroutine-only: it is called from
// FlexButton.OnTapped (tap dispatch) and shares livePopup with the rebuild
// path (which hides the tracked popup via disposeContent).
func (rib *Ribbon) showSubmenu(sMenu *fyne.Menu, anchor fyne.CanvasObject, rel fyne.Position) {
	if rib.livePopup != nil {
		rib.livePopup.Hide()
	}
	p := widget.NewPopUpMenu(sMenu, rib.window.Canvas())
	rib.livePopup = p
	dismiss := p.OnDismiss // set by NewPopUpMenu — hides the popup
	p.OnDismiss = func() {
		if rib.livePopup == p {
			rib.livePopup = nil
		}
		if dismiss != nil {
			dismiss()
		}
	}
	p.ShowAtRelativePosition(rel, anchor)
}

// NewDataReader implements the DataListener interface. It runs on WHATEVER
// goroutine published NewDataAvaliable() (ActionItem setters are unguarded),
// so the entire rebuild is marshalled through fyne.Do — never DoAndWait, see
// the dataconnector package contract. Rapid root publishes COALESCE (the
// rebuildPending flag, Swap before Do, cleared at the TOP of the closure):
// at most one rebuild is queued and a burst settles into a single rebuild.
// The liveness answer stays synchronous for the publisher's dead-listener
// sweep (P0-6 pattern); the queued closure re-checks disposal, so a rebuild
// enqueued before Dispose is inert.
func (rib *Ribbon) NewDataReader() bool {
	if rib.item == nil {
		rib.StopListening()
		return false
	}
	if rib.disposed.Load() {
		logutil.Debug("ribbon", "notification received after Dispose — rebuild skipped")
		return false
	}
	if !rib.rebuildPending.Swap(true) {
		fyne.Do(rib.applyRebuild)
	}
	return rib.IsListening()
}

// applyRebuild is the coalesced UI-goroutine half of a root publish. It first
// classifies the publish by structural revision: if the root's SubtreeRevision
// is unchanged since the last rebuild, this is a PROPERTY-ONLY publish — every
// bound MiniWidget/FlexButton already applied the change through its own
// listener, so buildContent is SKIPPED entirely (no teardown, no reallocation)
// and only the shared TabItem title is synced. A structural write anywhere in
// the tree bumps the revision, so any real add/remove/same-content-rewrite
// takes the rebuild path.
//
// On a real rebuild the canvas.Refresh pair is the whole-bar invalidation:
// Container Add/RemoveAll repaint nothing upward (v2.7.4), so a shrink would
// ghost the removed groups and a grown bar would not reflow its ancestors
// (detached-safe no-ops when neither the container nor the widget is on a
// canvas yet — see the MiniWidget 4ad4fca show-edge rule). The skip path needs
// no invalidation because no geometry changed.
func (rib *Ribbon) applyRebuild() {
	rib.rebuildPending.Store(false) // clear at TOP: anything landing after this re-enqueues
	// disposed: a rebuild queued before Dispose is inert (the real guard —
	// reachable under the real driver, which defers this closure).
	// item == nil: defense-in-depth — the sole caller (NewDataReader) already
	// returns false on a nil item, so this disjunct never fires; kept so a
	// future caller of applyRebuild can't reintroduce the nil-deref.
	if rib.disposed.Load() || rib.item == nil {
		return
	}

	// The tab title is not a structural concern: keep the shared TabItem in
	// sync on EVERY publish (the parent Tabs header repaints on its own next
	// refresh — the Ribbon holds no Tabs reference).
	rib.tabItem.Text = rib.item.name

	if rev := rib.item.SubtreeRevision(); rev != rib.lastStructRev {
		rib.lastStructRev = rev
		rib.buildContent()
		canvas.Refresh(rib.container)
		canvas.Refresh(rib)
	}
}

// buildMiniWidget creates a MiniWidget for an ActionItem2.
func (rib *Ribbon) buildMiniWidget(item *ActionItem) *MiniWidget {
	mw := NewMiniWidgetFromActionItem2(item.name, false, rib.headerSize, true, false, nil, false, nil, false, nil, nil, false, nil, item, rib.window.Canvas())

	if item.triggered != nil {
		mw.SetContent(NewFlexButtonFromActionItem(item, false, false, false, false, rib.maxSize, rib.headerSize, rib.window.Canvas(), rib.toolTipper))
	} else {
		hb := container.NewHBox()
		mw.SetContent(hb)
		for _, o := range item.subActions {
			hb.Add(rib.buildL1Actions(o))
		}
	}
	return mw
}

// buildL1Actions builds the first level of actions within a MiniWidget.
func (rib *Ribbon) buildL1Actions(item *ActionItem) fyne.CanvasObject {
	switch {
	case item.isContainer:
		fallthrough
	case len(item.subActions) > rib.lines:
		// Button with submenu
		nb := NewFlexButtonFromActionItem(item, false, false, true, true, rib.maxSize, rib.headerSize, rib.window.Canvas(), rib.toolTipper)

		sMenu := rib.newSubmenuActionableMenu(item).Menu

		nb.OnTapped = func(int) {
			rib.showSubmenu(sMenu, nb, fyne.NewPos(0, nb.Size().Height))
		}

		return nb
	case item.triggered != nil:
		return NewFlexButtonFromActionItem(item, false, false, false, true, rib.maxSize, rib.headerSize, rib.window.Canvas(), rib.toolTipper)
	default:
		// Guard against division by zero when subActions is empty
		if len(item.subActions) == 0 {
			return container.NewHBox()
		}
		ct := container.New(&EquallySpacedPaddedVBox{})
		// Must match EquallySpacedPaddedVBox.Layout's strip math — one
		// theme.Padding() gap total per (n-1), not per row.
		n := float32(len(item.subActions))
		height := nonNegativeF((rib.maxSize - theme.Padding()*(n-1)) / n)
		for _, o := range item.subActions {
			ct.Add(rib.buildButtonLine(o, height))
		}
		return ct
	}
}

// buildButtonLine builds a horizontal line of buttons at layer 4.
func (rib *Ribbon) buildButtonLine(item *ActionItem, height float32) fyne.CanvasObject {
	switch {
	case item.isContainer:
		fallthrough
	case len(item.subActions) > rib.cols:
		// Button with submenu
		nb := NewFlexButtonFromActionItem(item, true, false, true, false, height, rib.headerSize, rib.window.Canvas(), rib.toolTipper)

		sMenu := rib.newSubmenuActionableMenu(item).Menu

		nb.OnTapped = func(int) {
			rib.showSubmenu(sMenu, nb, fyne.NewPos(nb.Size().Width, 0.))
		}
		return nb
	case item.triggered != nil:
		return NewFlexButtonFromActionItem(item, true, false, false, false, height, rib.headerSize, rib.window.Canvas(), rib.toolTipper)
	default:
		ct := container.New(&EquallySpacedPaddedHBox{})
		for _, o := range item.subActions {
			ct.Add(rib.buildButtonOrMenu(o, height))
		}
		return ct
	}
}

// buildButtonOrMenu builds a button or popup menu button at layer 5.
func (rib *Ribbon) buildButtonOrMenu(item *ActionItem, height float32) fyne.CanvasObject {
	switch {
	case item.triggered != nil:
		return NewFlexButtonFromActionItem(item, true, false, false, false, height, rib.headerSize, rib.window.Canvas(), rib.toolTipper)
	default:
		nb := NewFlexButtonFromActionItem(item, true, false, true, false, height, rib.headerSize, rib.window.Canvas(), rib.toolTipper)

		sMenu := rib.newSubmenuActionableMenu(item).Menu

		nb.OnTapped = func(int) {
			rib.showSubmenu(sMenu, nb, fyne.NewPos(nb.Size().Width, 0.))
		}
		return nb
	}
}

// Dispose releases resources and stops listening for updates. It disposes the
// live content subtree, dismisses any open submenu popup and its submenu
// menus; call it when the ribbon is no longer needed to prevent listener and
// tooltip-countdown leaks. It is safe to call multiple times, and a disposed
// Ribbon never rebuilds again even if the shared item publishes further
// updates: root publishes are safe from any goroutine (NewDataReader coalesces
// and marshals through fyne.Do), and a rebuild already queued when Dispose
// runs is inert — the disposed guard inside applyRebuild re-checks on the UI
// goroutine, and Dispose itself also runs there, so the two cannot interleave.
// Like all Fyne UI mutations, Dispose must run on the UI goroutine.
func (rib *Ribbon) Dispose() {
	if !rib.disposed.CompareAndSwap(false, true) {
		return
	}
	logutil.Debug("ribbon", "ribbon disposed: listener stopped, subtree released")
	rib.StopListening()
	rib.disposeContent()
	// Note: We don't dispose the item itself as it might be shared
	// Just remove ourselves as a listener
}

// GetTabItem returns the Ribbon's container.TabItem (content: the group row
// in a horizontal scroll). The parent Tabs container holds this same pointer,
// so a root rename keeps the right title — but the visible tab header repaints
// only when the Tabs next refreshes; the Ribbon has no Tabs reference to force
// it. The TabItem stays valid across rebuilds (its content wraps the stable
// group container).
func (rib *Ribbon) GetTabItem() *container.TabItem {
	return &rib.tabItem
}
