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
ActionableMenu turns an ActionItem hierarchy into a plain *fyne.Menu that
stays bound to the items: every bound publish keeps the fyne.MenuItem data,
the item list, and every container's ChildMenu current. It serves both roles:

  - Application main menu: hand Menu to fyne.NewMainMenu + w.SetMainMenu
    (OS-native bar on macOS; Fyne's in-window bar on Windows/Linux AND on
    WASM — verified v2.7.4, the glfw driver builds the bar overlay in the
    browser too; mobile has none). On macOS, populated ChildMenus become real
    native submenus.
  - In-canvas popup: widget.NewPopUpMenu(menu.Menu, canvas) — the pattern the
    Ribbon and FlexButton submenus use.

# Usage

Create it with NewActionableMenu (one root ActionItem) or NewActionableMenu2
(slice of top-level items behind an unnamed wrapper).

```go
menu := NewActionableMenu2(newItem, openItem) // ActionItems from your tree
menu.Menu.Label = "File"                      // the bar title (wrappers keep it)
window.SetMainMenu(fyne.NewMainMenu(menu.Menu))

// or as a popup
popup := widget.NewPopUpMenu(menu.Menu, canvas)
popup.ShowAtPosition(pos)
```

# Refresh Behavior

The menu keeps its item list current on every publish and rebuilds the native
menu bar only when something VISIBLE changes:

  - A publish that changes nothing (a pure re-publish of unchanged data) does
    NOT rebuild the bar (the M12a churn win).
  - A membership property publish (hide/show — items are added to or removed
    from the list) refreshes the bar, because Fyne's menu bar snapshots the
    item list once and otherwise would keep showing a hidden item.
  - A visible-field publish (rename, disable, or a state icon swap) ALSO
    refreshes the bar (M12a REVISED 2026-12-22): the bar caches each submenu
    widget for its lifetime (dismiss only hides it) and the cached item
    widgets re-read the shared fyne.MenuItem only on their own Refresh (hover)
    or a SetMainMenu rebuild — so a bare field write on the shared pointer is
    NOT visible on the persistent bar otherwise. (It IS live for an on-demand
    popup, which reads items at open; but the bar needs the repaint.)
  - A structural publish (SetActions/AppendActions somewhere in the bound
    subtree — revision changed) rebuilds the item subtree so added children
    appear and removed ones disappear, then refreshes the bar. The fyne.MenuItem
    of a SURVIVING child is replaced by a fresh instance on a structural
    rebuild (identity is only kept for the menu root), so don't cache child
    item pointers across structural edits.

Nested menus: an isContainer item renders as ONE entry whose ChildMenu is
populated at build and tracked across grow/shrink/hide/show (M1);
non-container groups FLATTEN inline (separator + hoisted children) — the same
tree renders nested in the Ribbon, flat in menus; that asymmetry is the
documented model, not a bug. An item that is both isContainer and triggered
opens its submenu instead of firing triggered (Fyne's own desktop menu-item
tap does this; it matches the Ribbon's switch order — submenu-open replaces
activation everywhere).

Menu.Label (the menu-bar title) follows the wrapped item's name only when that
name is non-empty, so the unnamed NewActionableMenu2 wrapper never clobbers a
title the caller set (M12).

# Threading

Publishes on menu-bound items never touch Fyne objects off the UI goroutine:
the listeners keep only the liveness answer synchronous and marshal ALL Fyne
work — MenuItem mutation, subtree rebuild, Menu.Items re-collect,
Menu.Refresh()/SetMainMenu — through fyne.Do (never DoAndWait; see the
dataconnector contract) with per-listener pending coalescing, and an apply
queued before Dispose is inert.

HONEST BOUNDARY (review F2): the coalesced apply reads the ActionItem's
UNGUARDED fields on the UI goroutine, while a worker publisher writes them.
Only the publish that actually enqueued the apply carries a happens-before
edge to it; a publish SWALLOWED by coalescing (a previous apply still queued)
has none — so a worker burst can end on a value the apply read torn or stale
(self-heals on the next publish, but the LAST publish of a burst can lag
until some later publish). The ActionItem tree fields are not synchronized by
design. From a worker: single publishes at a quiet moment are fine (and the
supported shape); a continuous stream that needs strict finality should wrap
its mutate+publish in one fyne.Do (everything then serializes on the UI
goroutine) or hold its own lock across mutate+publish against other writers
and avoid overlapping publishes.

# Open popups and rebuilds (M12b — fyne v2.7.4 truth, verified in sources)

A widget.PopUpMenu snapshots the *fyne.Menu item list at open
(widget.setMenu copies the slice; nested submenu widgets build lazily from
ChildMenu) and shares the *fyne.MenuItem pointers from then on. So while a
popup is open: field publishes reach it live on its next repaint (shared
pointers), membership/structure changes it shows do NOT re-snapshot until it
is reopened, and Menu.Refresh() never touches it (it only rebuilds windows
whose MainMenu contains the menu — fyne.Menu.Refresh scans MainMenu items
only). For the BAR, a rebuild while its submenu is open tears the whole bar
overlay down (glfw buildMenu -> setMenuOverlay(nil)) — the open menu visibly
closes; that churn is inherent to SetMainMenu, which is why publishes that
change NOTHING visible skip Menu.Refresh (M12a). wesktop hides the popups it
owns: the Ribbon's tracked submenu popup is hidden across every structural
rebuild and on Dispose (Ribbon.livePopup), so a rebuild never leaves a popup
over its disposed menu generation. A popup YOU opened from Menu is yours to
dismiss; our rebuilds never orphan or duplicate it.

# Ownership

The ActionableMenu owns its ActionableMenuItem tree; call Dispose to stop
listening recursively (the shared ActionItems themselves stay the caller's).
Dispose must run on the UI goroutine, or otherwise be serialized with
publishes (the same contract the Ribbon documents): a Dispose racing an
in-flight rebuild would range the child slice while rebuildStructure writes
it and could re-register children the dispose walk already passed. A
*fyne.Menu handed out (Menu, or an ActionableMenuItem.GetMenu) stays bound
and live until Dispose, then freezes at its last state.
*/
type ActionableMenu struct {
	dataconnector.DataListenerBase

	mActionItem *ActionItem

	mActionableMenuItem *ActionableMenuItem

	// Menu represents the actual fyne menu
	Menu *fyne.Menu

	// lastRev caches the wrapped root's SubtreeRevision at the last structural
	// rebuild, so applyPublish rebuilds the ami subtree only on a real
	// structural change (Arc 1: M13). UI-goroutine-only (written in
	// applyPublish, seeded in the constructors).
	lastRev uint64

	// applyPending coalesces queued applies (M4, the P0-6/R1 pattern): set by
	// NewDataReader before fyne.Do (Swap), cleared at the TOP of applyPublish.
	applyPending atomic.Bool

	// barRefreshes counts Menu.Refresh() calls (full native-bar rebuilds via
	// SetMainMenu). Test seam (see utility_menu_test.go) for the refresh gate —
	// no-op publishes must leave it unchanged; visible field / membership /
	// structural changes must each move it. Atomic because M4 makes NewDataReader
	// run on any goroutine: the seams must stay race-clean.
	barRefreshes atomic.Int64

	// readerPasses counts NewDataReader invocations on this menu (the listener
	// registration count). Test seam (see utility_menu_test.go) pinning that a
	// single publish runs the reader exactly once — rebuildStructure must detach
	// the shared rootListener from the old subtree (or the constructors'
	// registration would accumulate) and the constructors must register the menu
	// listener only once (M2). Atomic for the same M4 reason.
	readerPasses atomic.Int64
}

// NewActionableMenu creates an ActionableMenu from a single ActionItem used as
// the menu ROOT: its non-empty name follows into Menu.Label (the bar title) on
// every publish, and the menu shows the item itself (leaf) or, for a group,
// its children under the standard flatten/containment rules.
//
// The menu listener registration is exactly ONE per bound item: the
// NewActionableMenuItem rootItem recursion already registers am on the root
// AND every descendant — that recursion IS the propagation mechanism (an
// older note claiming it unused was false) — so no extra AddListener here
// (M2: the duplicate made every root publish run the full reader twice).
// The initial data application runs synchronously at the end of construction
// (P0-6 pattern — no fyne.Do needed before the menu is handed out).
func NewActionableMenu(item *ActionItem) *ActionableMenu {
	am3 := &ActionableMenu{
		mActionItem: item,
		Menu:        fyne.NewMenu(""),
	}

	am3.mActionableMenuItem = NewActionableMenuItem(item, am3, am3)

	am3.Menu.Items = []*fyne.MenuItem{}

	// Seed the structural-revision baseline for the freshly built tree so the
	// first property-only publish correctly reads as "no rebuild" (Arc 1).
	am3.lastRev = item.SubtreeRevision()

	am3.applyPublish()

	return am3
}

// NewActionableMenu2 creates an ActionableMenu from a slice of ActionItems —
// the recommended way to build a multi-top-level-item menu. It wraps them in
// an unnamed internal root item; the wrapper is unnamed on purpose, so
// Menu.Label (the menu-bar title) keeps whatever the caller sets — publishes
// on bound items never clobber it (M12).
//
// Like NewActionableMenu it registers the menu listener exactly once per bound
// item (the rootItem recursion is the propagation; M2 removed the duplicate
// explicit registration) and syncs the built menu synchronously at the end of
// construction.
func NewActionableMenu2(items ...*ActionItem) *ActionableMenu {
	item := NewActionItem("", "", false, false, []fyne.Resource{}, false, false, false, 0, nil, items)

	am := &ActionableMenu{
		mActionItem: item,
		Menu:        fyne.NewMenu(""),
	}

	am.mActionableMenuItem = NewActionableMenuItem(item, am, am)

	am.Menu.Items = []*fyne.MenuItem{}

	// Seed the structural-revision baseline for the freshly built wrapper tree
	// so the first property-only publish reads as "no rebuild" (Arc 1).
	am.lastRev = am.mActionItem.SubtreeRevision()

	am.applyPublish()

	return am
}

// NewDataReader implements the DataListener interface.
//
// THREADING (M4, P0-6/R1 pattern): this runs on WHATEVER goroutine published
// NewDataAvaliable() (ActionItem setters are unguarded), so only the liveness
// answer stays synchronous (the publisher's dead-listener sweep); ALL Fyne
// work — fyne.MenuItem mutation, the ami subtree rebuild, Menu.Items
// re-collect, Menu.Refresh()/SetMainMenu — is marshalled through fyne.Do,
// never DoAndWait (see the dataconnector package contract). The applyPending
// flag COALESCES bursts (Swap before Do, cleared at the TOP of applyPublish):
// a burst of publishes settles into one apply, and the closure re-checks
// IsListening so an apply queued before Dispose is inert. Menu-bound
// publishes therefore never touch Fyne off-UI; see the ActionableMenu
// #Threading section for the coalescing/happens-before boundary that still
// applies to worker publishers (the ActionItem fields are unsynchronized).
//
// Arc 1 change detection (applied inside applyPublish): Menu.Refresh() (which
// rebuilds the whole native bar through SetMainMenu) is called only when the
// visible item SET changes, and the ami subtree is rebuilt only on a real
// structural change.
//   - Structural revision CHANGED (a SetActions/AppendActions ran in the bound
//     subtree): rebuild the ami subtree in place so appended children appear and
//     removed ones drop (M13), re-apply the tree, then republish the item list
//     and Menu.Refresh().
//
// Revision-UNCHANGED publishes (property writes) re-apply the tree and
// re-collect the item list, then refresh the bar only when something VISIBLE
// changed (M12a REVISED 2026-12-22): a real field change (a rename, Disable, or
// an in-domain SetState that swaps the icon — latched by the apply walk as
// fieldsChanged) or a membership change (Hide/Show, which add/remove entries).
// The bar caches its submenu widget for its lifetime, so the cached item
// widgets re-read the shared *fyne.MenuItem only on their own Refresh (hover)
// or a SetMainMenu rebuild — a field write on the shared pointer is NOT
// otherwise visible on the persistent bar. A publish that changes nothing
// visible (pure re-publish) skips Menu.Refresh() — the M12a churn win.
func (am *ActionableMenu) NewDataReader() bool {
	if !am.IsListening() {
		return false
	}
	am.readerPasses.Add(1) // test seam — see ActionableMenu.readerPasses doc
	if !am.applyPending.Swap(true) {
		fyne.Do(am.applyPublish)
	}
	return am.IsListening()
}

// applyPublish is the coalesced UI-goroutine half of a menu publish (inline
// under the test driver).
func (am *ActionableMenu) applyPublish() {
	am.applyPending.Store(false) // clear at TOP: anything landing after re-enqueues
	if !am.IsListening() {
		return // an apply queued before Dispose/StopListening is inert
	}

	// The menu title follows the wrapped item's name — but never clobber a
	// user-set Menu.Label with the unnamed NewActionableMenu2 wrapper:
	// Menu.Label IS the menu-bar title (fyne.Menu.Refresh rebuilds the bar
	// from it), so the unguarded copy blanked every bar title on the first
	// publish (M12).
	if name := am.mActionItem.name; name != "" {
		am.Menu.Label = name
	}

	if am.mActionableMenuItem == nil {
		return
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

	// Re-apply the whole bound tree (M1): am is registered on every item of
	// the subtree, so this runs on EVERY publish and keeps each container's
	// ChildMenu membership current — including containers that sit between the
	// published item and the root (a grandchild publish never reaches the
	// intermediate container's own listener, only this shared one). The return
	// value reports a VISIBLE field change (label/disabled/icon) anywhere in
	// the tree — the bar repaint signal (M12a revised).
	fieldsChanged := am.mActionableMenuItem.applyTree()

	// The root ami's applyTree step just computed exactly
	// trimBoundarySeparators(root.getItems()) into its own ChildMenu.Items
	// (both constructors give the root a ChildMenu): reuse that collect
	// instead of recomputing the identical list (review F6). Safe to share the
	// slice — applyChildMenu and this path only ever REPLACE Items wholesale
	// (never mutate in place), so menuItemsEqual on either side keeps
	// comparing stable pointer lists. The fresh-collect branch only runs for a
	// bare-leaf root (ChildMenu nil: NewActionableMenu over a childless item).
	rootAmi := am.mActionableMenuItem
	var newItems []*fyne.MenuItem
	if rootAmi.mItem.ChildMenu != nil {
		newItems = rootAmi.mItem.ChildMenu.Items
	} else {
		newItems = trimBoundarySeparators(rootAmi.getItems())
	}
	am.Menu.Items = newItems

	// The native menu bar caches its submenu widget for the bar's lifetime
	// (menuBarItem.Child; dismiss only hides it), and the cached menuItem
	// widgets snapshot Icon/Label and only re-read the shared *fyne.MenuItem on
	// their own Refresh (hover) or a SetMainMenu rebuild. So a rebuild (Menu.Refresh)
	// is required whenever anything VISIBLE changed: structure, membership
	// (Hide/Show), or a field (rename/disable/icon). Only publishes that change
	// nothing visible skip it — the pure re-publish path the property-only
	// benchmark prices (M12a REVISED 2026-12-22: the old "shared pointer is
	// visible live" premise was false for the persistent bar — the owner's
	// state-icon regression).
	if structural || fieldsChanged || !menuItemsEqual(oldItems, newItems) {
		am.barRefreshes.Add(1) // test seam — see ActionableMenu.barRefreshes doc
		am.Menu.Refresh()
	}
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
// Must run on the UI goroutine, or be serialized with publishes (the Ribbon
// Dispose contract) — see the ActionableMenu Ownership doc.
func (am *ActionableMenu) Dispose() {
	am.StopListening()
	if am.mActionableMenuItem != nil {
		am.mActionableMenuItem.Dispose()
	}
}
