// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"

	"github.com/acs48/wesktop/dataconnector"
)

/*
ActionableMenuItem represents a menu item backed by an ActionItem. It
implements the DataListener interface so the fyne.MenuItem stays bound to the
action: property publishes (name, disabled, state icon, hidden) apply live,
and structural publishes (SetActions/AppendActions) reach it through the
shared menu listener's subtree rebuild.

The ActionableMenuItem builds a fyne.MenuItem; children get a populated
fyne.Menu ChildMenu (isContainer items show it as a submenu — flyout in the
Fyne bar/popups, a real native submenu on macOS; flattened non-container
groups keep it available for the GetMenu() pattern).

# Usage

ActionableMenuItem is created by NewActionableMenuItem (directly, or via the
NewActionableMenu / NewActionableMenu2 constructors).

# Refresh Behavior

An incoming publish marshals its Fyne work through fyne.Do with per-item
pending coalescing (see ActionableMenu for the threading contract); the
direct apply updates:
  - Label from the action name
  - Disabled from the action disabled flag
  - Icon from resources[state] — an out-of-range state (state < 0 or
    state >= len(resources), the ActionItem A5 domain violation) keeps the
    previous icon instead of crashing or clearing it (M6)
  - ChildMenu items from the sub-actions, populated at build and kept in sync
    across grow / shrink / hide / show (M1)

getItems() is a pure collect — the owning menu's full-tree apply walks the
amiset around every collection, so a collection never sees a stale child.
*/
type ActionableMenuItem struct {
	dataconnector.DataListenerBase

	mActionItem *ActionItem

	subActionableMenuItems []*ActionableMenuItem

	mItem *fyne.MenuItem

	// applyPending coalesces queued applies (M4, the P0-6/R1 pattern): set by
	// NewDataReader before fyne.Do (Swap), cleared at the TOP of applyPublish.
	applyPending atomic.Bool

	// fieldsChanged records that an apply visibly changed this item's shared
	// fyne.MenuItem (label/disabled/icon) — the bar repaint signal. Fyne's
	// persistent bar caches each submenu widget (menuBarItem.Child) whose item
	// widgets only re-read the fyne.MenuItem on their own Refresh (hover) or a
	// SetMainMenu rebuild, so a real field change MUST bubble a Menu.Refresh
	// (owner regression 2026-12-22: state icon never repainted); only no-op
	// publishes may skip it (M12a revised). UI-goroutine-only (set inside the
	// apply closure, consumed by the owning menu's applyPublish).
	fieldsChanged bool

	// childRefreshes counts ChildMenu.Refresh() calls from applyChildMenu.
	// Test seam (see utility_menu_test.go) pinning M1's refresh gate: the
	// FIRST populate of a just-created ChildMenu (oldItems nil) must NOT
	// refresh — a brand-new fyne.Menu has no snapshot consumer yet, and
	// fyne.Menu.Refresh is app-global (CurrentApp().Driver().AllWindows()):
	// firing it from a constructor panics before an app exists and does
	// cross-window work on the caller's goroutine otherwise.
	childRefreshes atomic.Int64

	// rootListener is the shared menu/root listener (an *ActionableMenu) that
	// the constructor's rootItem recursion registers on every bound item. It is
	// kept here so a structural rebuild (rebuildStructure) can re-register that
	// propagation listener on newly created children — without it an appended
	// subtree would stop reaching the menu after the first rebuild (M13).
	rootListener dataconnector.DataListener
}

// NewActionableMenuItem creates an ActionableMenuItem wrapping item.
//
// Parameters:
//   - item: The ActionItem to wrap as a menu item
//   - parentItem: Reserved for compatibility — threaded to children but not
//     stored by the current implementation (may be nil).
//   - rootItem: The shared propagation listener (typically the owning
//     *ActionableMenu). This is NOT unused: the constructor registers it on
//     this item AND on every descendant (the recursion passes it down), which
//     is exactly how a publish on any bound item reaches the whole menu.
//
// The returned item is registered as a listener on item (and rootItem is
// registered across the subtree); it syncs its fyne.MenuItem synchronously at
// the end of construction (no publish can land between build and sync under a
// caller-serialized mutation, and the initial state is complete without one).
func NewActionableMenuItem(item *ActionItem, parentItem dataconnector.DataListener, rootItem dataconnector.DataListener) *ActionableMenuItem {
	ami := &ActionableMenuItem{
		mActionItem:  item,
		rootListener: rootItem,
	}

	ami.mItem = fyne.NewMenuItem(item.name, nil)
	if len(ami.mActionItem.resources) > 0 {
		ami.mItem.Icon = ami.mActionItem.resources[0]
	}
	ami.mItem.Action = func() {
		if item.triggered != nil {
			ms := 0
			ms = item.GetState()
			item.triggered(ms)
		}
	}

	for _, o := range item.subActions {
		ami.subActionableMenuItems = append(ami.subActionableMenuItems, NewActionableMenuItem(o, ami, rootItem))
	}

	if len(ami.subActionableMenuItems) > 0 {
		ami.mItem.ChildMenu = fyne.NewMenu("")
	}

	item.AddListener(ami)
	item.AddListener(rootItem)

	// Constructor syncs DIRECTLY (P0-6 ordering): registration happened, the
	// very first data application runs synchronously so the built fyne.MenuItem
	// (and the ChildMenu — M1 populates it on this first apply) is complete
	// when the constructor returns, with no fyne.Do dependency.
	ami.applyPublish()

	return ami
}

// NewDataReader implements the DataListener interface.
//
// THREADING (M4, P0-6/R1 pattern): this runs on WHATEVER goroutine published
// NewDataAvaliable() (ActionItem setters are unguarded), so it keeps only the
// liveness answer synchronous for the publisher's dead-listener sweep and
// marshals ALL Fyne work (the fyne.MenuItem mutation) through fyne.Do — never
// DoAndWait (see the dataconnector package contract). The per-item
// applyPending flag COALESCES bursts: Swap before Do, cleared at the TOP of
// the closure, so a burst settles into one apply and anything landing after
// the clear re-enqueues. The closure re-checks IsListening so an apply queued
// before Dispose/StopListening is inert. Menu-bound publishes therefore never
// touch Fyne off-UI; see the ActionableMenu #Threading section for the
// coalescing/happens-before boundary that still applies to worker publishers.
func (ami *ActionableMenuItem) NewDataReader() bool {
	if !ami.IsListening() {
		return false
	}
	if !ami.applyPending.Swap(true) {
		fyne.Do(ami.applyPublish)
	}
	return ami.IsListening()
}

// applyPublish is the coalesced UI-goroutine half (inline under the test
// driver). It applies the live properties to the shared fyne.MenuItem and
// re-collects this item's ChildMenu (M1). A REAL visible change (label/
// disabled/icon) latches fieldsChanged — the bar repaint signal the persistent
// Fyne bar needs (see the fieldsChanged field doc). The flag is sticky-on /
// consume-cleared: the item's own coalesced apply and the owning menu's
// applyTree walk both run per publish (level-triggered, idempotent), so the
// FIRST applier latches the flag and only the menu walk consumes it —
// otherwise the second idempotent pass would clear the signal the menu needs.
func (ami *ActionableMenuItem) applyPublish() {
	ami.applyPending.Store(false) // clear at TOP: anything landing after re-enqueues
	if !ami.IsListening() {
		return // a queued apply meeting Dispose is inert
	}

	if ami.mItem.Label != ami.mActionItem.name {
		ami.mItem.Label = ami.mActionItem.name
		ami.fieldsChanged = true
	}
	if ami.mItem.Disabled != ami.mActionItem.disabled {
		ami.mItem.Disabled = ami.mActionItem.disabled
		ami.fieldsChanged = true
	}

	// M6: the ActionItem state domain is 0 <= state < len(resources); the
	// field is unguarded (caller-owned). An out-of-range state keeps the
	// previous icon — indexing resources[state] here would panic INSIDE the
	// publisher's pass (the crash would run in the SETTER's call stack and
	// take down any consumer publishing a bad state).
	if state := ami.mActionItem.state; state >= 0 && state < len(ami.mActionItem.resources) {
		if icon := ami.mActionItem.resources[state]; ami.mItem.Icon != icon {
			ami.mItem.Icon = icon
			ami.fieldsChanged = true
		}
	}

	ami.applyChildMenu()
}

// applyChildMenu repopulates this item's ChildMenu from the CURRENT child set
// (M1): the old code only ever tried to SHRINK the cap-0 constructor seed, so
// the slice was permanently empty — every isContainer submenu a user opened
// (and the README's GetMenu() pattern) was an empty shell. The list is now
// re-collected on every apply, so build, grow, shrink and hide/show membership
// all track. ChildMenu.Refresh() is called only when the visible set actually
// changed (the per-container mirror of the M12a gate): a fyne.Menu's display
// consumers (the native bar via SetMainMenu, a widget submenu via setMenu)
// snapshot the Items slice and never re-read it, so a membership change needs
// the refresh to become visible — but Menu.Refresh() only rebuilds windows
// whose MainMenu (or the system tray) actually contains THIS menu pointer, so
// for a nested submenu the call is a no-op unless the caller registered the
// ChildMenu themselves (the GetMenu()+SetMainMenu pattern this fixes).
// Field-only changes (rename/disable/state) mutate the SHARED *fyne.MenuItem
// entries and never trigger it.
func (ami *ActionableMenuItem) applyChildMenu() {
	if ami.mItem.ChildMenu == nil {
		return
	}
	var newItems []*fyne.MenuItem
	for _, o := range ami.subActionableMenuItems {
		newItems = append(newItems, o.getItems()...)
	}
	newItems = trimBoundarySeparators(newItems)

	oldItems := ami.mItem.ChildMenu.Items
	ami.mItem.ChildMenu.Items = newItems
	// oldItems != nil guard: the FIRST populate of the constructor's fresh
	// fyne.NewMenu("") is not a membership change — no consumer could have
	// snapshotted it yet, and Menu.Refresh is app-global (CurrentApp() panics
	// before an app exists; fired from a constructor it would also do
	// cross-window work on the caller's goroutine).
	if oldItems != nil && !menuItemsEqual(oldItems, newItems) {
		ami.childRefreshes.Add(1) // test seam — see ActionableMenuItem.childRefreshes
		ami.mItem.ChildMenu.Refresh()
	}
}

// trimBoundarySeparators drops a leading and a trailing separator from a
// collected item list (group flatten boundaries).
func trimBoundarySeparators(items []*fyne.MenuItem) []*fyne.MenuItem {
	if len(items) > 0 && items[0].IsSeparator {
		items = items[1:]
	}
	if len(items) > 0 && items[len(items)-1].IsSeparator {
		items = items[:len(items)-1]
	}
	return items
}

// rebuildStructure recreates this item's child ActionableMenuItem set from the
// CURRENT subActions of its ActionItem (Arc 1, M13): the frozen-at-construction
// child set is the whole reason appended children never appeared and removed
// ones lingered. Each stale child is detached (its shared rootListener removed
// from the whole outgoing subtree) and disposed (it stops listening to its
// ActionItem), then the current children are rebuilt and re-registered — the
// shared rootListener is threaded through so nested structural publishes keep
// reaching the menu. Detaching the rootListener FIRST is what keeps exactly one
// am registration per live item across rebuilds: the recreated constructors
// re-add it, and AddListener does NOT dedupe, so a detach-free rebuild would
// accumulate one am per rebuild on every retained item.
// The parent fyne.MenuItem keeps its identity; only its child set is refreshed.
// The ChildMenu container follows the constructor shape (present iff there are
// children) and is RE-POPULATED by the owning menu's post-rebuild applyTree
// walk (M1): the recreated children sync themselves in their constructors, then
// this item's applyChildMenu re-collects and membership-compares.
//
// THREADING (M4): runs inside the menu's applyPublish, on the UI goroutine.
func (ami *ActionableMenuItem) rebuildStructure() {
	for _, o := range ami.subActionableMenuItems {
		o.detachRootListener(ami.rootListener)
		o.Dispose()
	}
	ami.subActionableMenuItems = nil

	for _, o := range ami.mActionItem.subActions {
		ami.subActionableMenuItems = append(ami.subActionableMenuItems,
			NewActionableMenuItem(o, ami, ami.rootListener))
	}

	if len(ami.subActionableMenuItems) > 0 {
		if ami.mItem.ChildMenu == nil {
			ami.mItem.ChildMenu = fyne.NewMenu("")
		}
	} else {
		ami.mItem.ChildMenu = nil
	}
}

// detachRootListener removes the shared propagation listener from every ActionItem
// in this subtree. RemoveListener drops every matching registration, so a shared
// item reached from several parents is fully detached and each live edge re-adds
// exactly one on the rebuild. The ami's OWN listener on its item is removed
// separately by Dispose.
func (ami *ActionableMenuItem) detachRootListener(rootListener dataconnector.DataListener) {
	if rootListener != nil && ami.mActionItem != nil {
		ami.mActionItem.RemoveListener(rootListener)
	}
	for _, o := range ami.subActionableMenuItems {
		o.detachRootListener(rootListener)
	}
}

// applyTree post-order applies this item and every descendant (M4/M1),
// returning whether ANY node visibly changed a shared fyne.MenuItem field
// (label/disabled/icon) during this walk — the menu needs it to decide on a
// bar repaint (M12a revised). Used by the owning menu's applyPublish, which is
// the one listener every item in the bound subtree notifies, so ANY publish
// re-applies the whole tree — that is what keeps nested containers' ChildMenu
// membership current even when the publish landed on a grandchild (an
// intermediate container's own listener is not part of a grandchild's
// publisher). Children first, then self, so every collection sees freshly
// applied children. Cheap: property compares plus one collect per container;
// no Fyne refresh unless a visible set or field changed.
func (ami *ActionableMenuItem) applyTree() bool {
	changed := false
	for _, o := range ami.subActionableMenuItems {
		if o.applyTree() {
			changed = true
		}
	}
	ami.applyPublish()
	if ami.fieldsChanged {
		ami.fieldsChanged = false // consume the latch
		changed = true
	}
	return changed
}

// getItems returns the menu items for this item and its children, honouring
// hidden flags and the documented layout split: isContainer items render as
// ONE entry with their populated ChildMenu (submenu), non-container groups
// FLATTEN inline (separator + hoisted children — the same tree renders nested
// in the Ribbon, flat in menus; deliberate model asymmetry, see README).
//
// It is a PURE collect: membership reads the LIVE ActionItem fields (hidden),
// so it never sees a stale child structure. Field freshness of the collected
// shared *fyne.MenuItem entries is guaranteed by the caller context — the
// owning menu's applyTree (post-order) re-applies every descendant around
// every collection, and a coalesced queue drains child applies before the
// menu apply that collects them (child listeners register before the shared
// menu listener).
func (ami *ActionableMenuItem) getItems() (items []*fyne.MenuItem) {
	item := ami.mActionItem

	if item.hidden {
		return nil
	}

	if len(ami.subActionableMenuItems) == 0 {
		return []*fyne.MenuItem{ami.mItem}
	}

	if item.isContainer {
		return []*fyne.MenuItem{ami.mItem}
	}

	items = append(items, fyne.NewMenuItemSeparator())
	for _, o := range ami.subActionableMenuItems {
		items = append(items, o.getItems()...)
	}

	return
}

// GetMenu returns the child menu if this item has children (the README's
// standalone-submenu pattern: build an ActionableMenuItem over a group, hand
// the returned *fyne.Menu to SetMainMenu or a popup). It first queues an apply
// (NewDataReader), so the menu reflects every publish that has already been
// drained (before the next draw). NOTE (M4): under a real driver a publish
// made moments earlier in the SAME UI handler is queued, not yet applied —
// call after the event loop drained it, or refresh the consumers as usual.
//
// TRACKING SCOPE (standalone form): a bare ActionableMenuItem listens ONLY to
// its own item — its ChildMenu re-collects when the ROOT publishes (and each
// nested ami updates its own item on ITS publishes), but a deep publish does
// not bubble here. Full-subtree membership tracking is the ActionableMenu
// binding's job (its shared rootListener is registered on every item — the
// documented way to keep a live menu). The returned menu stays BOUND either
// way: further publishes keep it current, and an outliving consumer just
// stops being updated once Dispose was called.
func (ami *ActionableMenuItem) GetMenu() *fyne.Menu {
	if ami.mItem.ChildMenu != nil {
		ami.NewDataReader()
		return ami.mItem.ChildMenu
	}
	return nil
}

// Dispose releases resources and stops listening for updates.
// Call this when the menu item is no longer needed to prevent memory leaks.
// This recursively disposes all child menu items. Like ActionableMenu.Dispose
// this must run on the UI goroutine or be serialized with publishes.
func (ami *ActionableMenuItem) Dispose() {
	ami.StopListening()
	// Dispose all sub-items
	for _, o := range ami.subActionableMenuItems {
		o.Dispose()
	}
}
