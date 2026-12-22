// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fyne.io/fyne/v2"
	"github.com/acs48/wesktop/dataconnector"
)

/*
ActionableMenu represents a Fyne menu that is backed by an ActionItem2.
It implements the DataListener interface to receive updates from its associated
ActionItem2 and automatically refreshes the menu when the action's state changes.

The ActionableMenu can be used for both:
  - Application main menus (fyne.MainMenu)
  - Popup menus (widget.PopUpMenu)

# Usage

ActionableMenu is created using NewActionableMenu2_1 (from a single ActionItem2)
or NewActionableMenu2_2 (from a slice of ActionItem2s).

Example:
```go
// Create from a slice of actions
menu := NewActionableMenu2_2(

	NewActionItem2("New", "Create new", true, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(i int) {}, nil),
	NewActionItem2("Open", "Open file", true, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, func(i int) {}, nil),

)

// Use as application menu
app.SetMainMenu(fyne.NewMainMenu(menu.Menu))

// Or as popup menu
popup := widget.NewPopUpMenu(menu.Menu, canvas)
popup.ShowAtPosition(pos, widget)
```

# Refresh Behavior

The menu keeps its item list current on every publish and rebuilds the native
menu bar only when the visible set changes:

  - A field-only property publish (rename/disable/state — the shared
    fyne.MenuItem is mutated in place) updates items live and does NOT rebuild
    the menu bar (M12a).
  - A membership property publish (hide/show — items are added to or removed
    from the list) refreshes the bar, because Fyne's menu bar snapshots the
    item list once and otherwise would keep showing a hidden item.
  - A structural publish (SetActions/AppendActions somewhere in the bound
    subtree — revision changed) rebuilds the item subtree so added children
    appear and removed ones disappear, then refreshes the bar.

Menu.Label (the menu-bar title) follows the wrapped item's name only when that
name is non-empty, so the unnamed NewActionableMenu2 wrapper never clobbers a
title the caller set (M12).
*/
type ActionableMenu struct {
	dataconnector.DataListenerBase

	mActionItem *ActionItem

	mActionableMenuItem *ActionableMenuItem

	// Menu represents the actual fyne menu
	Menu *fyne.Menu

	// lastRev caches the wrapped root's SubtreeRevision at the last structural
	// rebuild. NewDataReader skips the bar teardown (Menu.Refresh) on a
	// property-only publish and rebuilds the ami subtree only when this changes
	// (Arc 1: M13 structural propagation + M12a refresh gate).
	lastRev uint64

	// barRefreshes counts Menu.Refresh() calls (full native-bar rebuilds via
	// SetMainMenu). Test seam (see utility_menu_test.go) for the M12a gate —
	// property-only publishes must leave it unchanged.
	barRefreshes int

	// readerPasses counts NewDataReader invocations on this menu. Test seam (see
	// utility_menu_test.go) pinning that a single publish runs the reader exactly
	// once — rebuildStructure must detach the shared rootListener from the old
	// subtree or each retained item accumulates one am registration per rebuild.
	readerPasses int
}

/*
NewActionableMenu creates a new ActionableMenu2 from a single ActionItem2.

Parameters:
  - item: The ActionItem2 to use as the menu root

Returns a new ActionableMenu2 with the Menu field containing the built fyne.Menu.

Note: This creates a wrapper ActionItem2 with the provided item as its only sub-action.
*/
func NewActionableMenu(item *ActionItem) *ActionableMenu {
	am3 := &ActionableMenu{
		mActionItem: item,
		Menu:        fyne.NewMenu(""),
	}

	am3.mActionableMenuItem = NewActionableMenuItem(item, am3, am3)

	am3.Menu.Items = []*fyne.MenuItem{}

	item.AddListener(am3)

	// Seed the structural-revision baseline for the freshly built tree so the
	// first property-only publish correctly reads as "no rebuild" (Arc 1).
	am3.lastRev = item.SubtreeRevision()

	am3.NewDataReader()

	return am3
}

/*
NewActionableMenu2 creates a new ActionableMenu2 from a slice of ActionItem2s.

Parameters:
  - items: Slice of ActionItem2s to include in the menu

Returns a new ActionableMenu2 with the Menu field containing the built fyne.Menu.

This is the recommended way to create menus with multiple top-level items.
The wrapper item is unnamed, so Menu.Label (the menu-bar title) keeps
whatever the caller sets — publishes on bound items never clobber it (M12).
*/
func NewActionableMenu2(items ...*ActionItem) *ActionableMenu {
	item := NewActionItem("", "", false, false, []fyne.Resource{}, false, false, false, 0, nil, items)

	am := &ActionableMenu{
		mActionItem: item,
		Menu:        fyne.NewMenu(""),
	}

	am.mActionableMenuItem = NewActionableMenuItem(item, am, am)

	am.Menu.Items = []*fyne.MenuItem{}

	am.mActionItem.AddListener(am)

	// Seed the structural-revision baseline for the freshly built wrapper tree
	// so the first property-only publish reads as "no rebuild" (Arc 1).
	am.lastRev = am.mActionItem.SubtreeRevision()

	am.NewDataReader()

	return am
}

// NewDataReader implements the DataListener interface.
// Updates the menu from the current state of the associated ActionItem2.
// Returns false if the listener should be removed (not listening anymore).
//
// Arc 1 change detection: Menu.Refresh() (which rebuilds the whole native bar
// through SetMainMenu) is called only when the visible item SET changes, and the
// ami subtree is rebuilt only on a real structural change.
//   - Structural revision CHANGED (a SetActions/AppendActions ran in the bound
//     subtree): rebuild the ami subtree in place so appended children appear and
//     removed ones drop (M13), then republish the item list and Menu.Refresh().
//   - Revision UNCHANGED (property-only publish): re-collect the item list from
//     the existing ami set. If the membership is unchanged — a rename, Disable, or
//     SetState, which mutate the SHARED *fyne.MenuItem the submenu already wraps —
//     SKIP Menu.Refresh() (M12a: no bar teardown on a field-only write). If the
//     membership DID change — Hide/Show, which add or remove entries from
//     Menu.Items — still call Menu.Refresh(), because the native bar snapshots
//     Menu.Items once (menuBarItem.Child + widget.setMenu) and otherwise never
//     re-reads it, so a hidden item would linger. The popup path reads items at
//     open time, so the membership rebuild only matters for the persistent bar.
//
// THREADING (M4, still OPEN until Arc 2): everything here — fyne.MenuItem
// mutation and Menu.Refresh()/SetMainMenu — runs on the PUBLISHER's goroutine.
// Menu-bound publishes must stay UI-thread operations until the fyne.Do +
// pending-coalescing marshalling (the Ribbon R1/P0-6 pattern) lands in the menu
// arc.
func (am *ActionableMenu) NewDataReader() bool {
	if !am.IsListening() {
		return false
	}
	am.readerPasses++ // test seam — see ActionableMenu.readerPasses doc

	// The menu title follows the wrapped item's name — but never clobber a
	// user-set Menu.Label with the unnamed NewActionableMenu2 wrapper:
	// Menu.Label IS the menu-bar title (fyne.Menu.Refresh rebuilds the bar
	// from it), so the unguarded copy blanked every bar title on the first
	// publish (M12).
	if name := am.mActionItem.name; name != "" {
		am.Menu.Label = name
	}

	if am.mActionableMenuItem == nil {
		return true
	}

	// Capture the current item list BEFORE any change so we can tell whether the
	// visible MEMBERSHIP changed. This is the real test for whether the native bar
	// needs a rebuild — not the structural revision alone.
	oldItems := am.Menu.Items

	rev := am.mActionItem.SubtreeRevision()
	structural := rev != am.lastRev
	if structural {
		am.lastRev = rev
		am.mActionableMenuItem.rebuildStructure()
	}

	newItems := am.mActionableMenuItem.getItems()
	if len(newItems) > 0 {
		if newItems[0].IsSeparator {
			newItems = newItems[1:]
		}
	}
	if len(newItems) > 0 {
		if newItems[len(newItems)-1].IsSeparator {
			newItems = newItems[:len(newItems)-1]
		}
	}
	am.Menu.Items = newItems

	// The native menu bar snapshots Menu.Items once (menuBarItem.Child +
	// widget.setMenu), so it reflects a change to WHICH items are present only
	// after Menu.Refresh() rebuilds it through SetMainMenu. A structural change
	// always rebuilds the bar; a property-only publish rebuilds it only when the
	// membership actually changed (Hide/Show). Pure field mutations (rename,
	// disable, state icon) mutate the SHARED *fyne.MenuItem the submenu already
	// wraps and need no bar rebuild — skipping Menu.Refresh there is M12a.
	if structural || !menuItemsEqual(oldItems, newItems) {
		am.barRefreshes++ // test seam — see ActionableMenu.barRefreshes doc
		am.Menu.Refresh()
	}
	return true
}

// menuItemsEqual reports whether two menu-item lists are equivalent for the
// purposes of deciding a native-bar rebuild: same length, same separator
// positions, and the SAME *fyne.MenuItem pointers for the non-separator entries.
// Item pointers are shared and mutated in place (so rename/disable/state keep
// equality), while separators are freshly allocated by getItems on every pass
// and are compared by position only — never by identity.
func menuItemsEqual(a, b []*fyne.MenuItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].IsSeparator != b[i].IsSeparator {
			return false
		}
		if !a[i].IsSeparator && a[i] != b[i] {
			return false
		}
	}
	return true
}

// Dispose releases resources and stops listening for updates.
// Call this when the menu is no longer needed to prevent memory leaks.
func (am *ActionableMenu) Dispose() {
	am.StopListening()
	if am.mActionableMenuItem != nil {
		am.mActionableMenuItem.Dispose()
	}
}
