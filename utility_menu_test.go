// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// ActionableMenu / ActionableMenuItem audit harness (2026-12-21 phase 1 —
// backlog M-findings; Arc 1 landed the structural-revision fix).
// The *_PIN tests document the CURRENT truth (including the still-open broken
// behaviors M1/M6) so a later revision cannot change them by accident; the
// TestMenuExpected* tests carry the CORRECT expectations. M13 (structural
// propagation) is FIXED in Arc 1 — TestMenuExpectedStructuralChangePropagates
// is un-skipped and TestMenuStructuralChangeDropped_PIN was replaced by
// TestMenuRebuildOnStructure_PIN; M12a (no bar refresh on property writes) is
// FIXED (TestMenuPropertyOnlyNoBarRefresh). M1/M6 stay skip-guarded for Arc 2.
//
// Menu threading (M4): both listeners mutate fyne.MenuItem data and (on a real
// structural change) call Menu.Refresh() on the PUBLISHER's goroutine —
// off-UI publishes must be treated as UI-thread operations until the fyne.Do
// marshalling lands (Arc 2).

func menuLeaf(t *testing.T, name string) *ActionItem {
	t.Helper()
	return NewActionItem(name, name+" description", false, false,
		[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0,
		func(int) {}, nil)
}

// menuTree: wrapper menu over [File(group of leaves + nested Export group),
// Edit(leaf)]. Returns the menu and the shared items.
func menuTree(t *testing.T) (*ActionableMenu, *ActionItem, *ActionItem, *ActionItem, *ActionItem) {
	t.Helper()
	newItem := menuLeaf(t, "New")
	openItem := menuLeaf(t, "Open")
	pdf := menuLeaf(t, "PDF")
	xml := menuLeaf(t, "XML")
	export := NewActionItem("Export", "export group", false, false,
		[]fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil,
		[]*ActionItem{pdf, xml})
	fileGroup := NewActionItem("File", "file group", false, false,
		[]fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, nil,
		[]*ActionItem{newItem, openItem, export})
	editLeaf := menuLeaf(t, "Edit")

	am := NewActionableMenu2(fileGroup, editLeaf)
	return am, fileGroup, newItem, openItem, export
}

func menuLabels(am *ActionableMenu) []string {
	var out []string
	for _, it := range am.Menu.Items {
		if it.IsSeparator {
			out = append(out, "|")
			continue
		}
		out = append(out, it.Label)
	}
	return out
}

func TestMenuTopLevelBuiltFromTree(t *testing.T) {
	am, _, _, _, _ := menuTree(t)

	// Non-container groups flatten inline (the documented menu model):
	// File's children are hoisted with a separator, Export's children too.
	got := strings.Join(menuLabels(am), ",")
	want := "New,Open,PDF,XML,|,Edit"
	if !strings.Contains(got, "New") || !strings.Contains(got, "XML") || !strings.Contains(got, "Edit") {
		t.Errorf("menu items = [%s], want the flattened tree items New/Open/PDF/XML/Edit (got %q)", got, want)
	}
	for _, it := range am.Menu.Items {
		if it.Label == "File" || it.Label == "Export" {
			t.Errorf("non-container group %q was not flattened inline (got [%s])", it.Label, got)
		}
	}
}

func TestMenuPropertyLiveUpdate(t *testing.T) {
	am, _, _, openItem, _ := menuTree(t)

	var item *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if it.Label == "Open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("harness: Open item not found in menu")
	}

	openItem.SetName("Open doc")
	if item.Label != "Open doc" {
		t.Errorf("rename did not propagate: label = %q", item.Label)
	}
	openItem.Disable(true)
	if !item.Disabled {
		t.Error("Disable(true) did not propagate to MenuItem.Disabled")
	}
	openItem.Disable(false)
	if item.Disabled {
		t.Error("Disable(false) did not propagate")
	}
}

func TestMenuHideRemovesAndRestoresItem(t *testing.T) {
	am, _, newItem, _, _ := menuTree(t)

	hasNew := func() bool {
		for _, it := range am.Menu.Items {
			if it.Label == "New" {
				return true
			}
		}
		return false
	}
	if !hasNew() {
		t.Fatal("harness: New missing from the fresh menu")
	}
	newItem.Hide(true)
	if hasNew() {
		t.Error("Hide(true) did not remove the item from Menu.Items")
	}
	newItem.Hide(false)
	if !hasNew() {
		t.Error("Hide(false) did not restore the item")
	}
}

func TestMenuActionUsesLiveState(t *testing.T) {
	called := -7
	leaf := NewActionItem("Toggle", "toggle", false, false,
		[]fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()},
		false, false, false, 0, func(s int) { called = s }, nil)
	am := NewActionableMenu2(leaf)

	leaf.SetState(1)
	for _, it := range am.Menu.Items {
		if it.Label == "Toggle" && it.Action != nil {
			it.Action()
		}
	}
	if called != 1 {
		t.Errorf("Action fired with state %d, want the live state 1", called)
	}
}

// --- current-truth pins for the audit findings (see backlog) ---------------

// TestMenuRebuildOnStructure_PIN (Arc 1, replaces the M13
// TestMenuStructuralChangeDropped_PIN tripwire): the structural-revision gate
// rebuilds the ami subtree in place, so a structural publish produces a FRESH
// fyne.MenuItem for a surviving child (proving the ami set was rebuilt, not just
// re-collected) while a property-only publish keeps the same pointer. The old M13
// pin (frozen set) is retired with the fix.
func TestMenuRebuildOnStructure_PIN(t *testing.T) {
	am, fileGroup, newItem, _, _ := menuTree(t)

	// The live fyne.MenuItem that "New" maps to today (shared pointer).
	var before *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "New" {
			before = it
		}
	}
	if before == nil {
		t.Fatal("harness: New missing from the fresh menu")
	}

	// Property-only publish: the shared item persists (same pointer), just its
	// data refreshes in place.
	newItem.SetName("New") // no-op rename keeps the label stable
	same := false
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "New" {
			same = it == before
		}
	}
	if !same {
		t.Error("property-only publish rebuilt the item subtree; want the same pointer")
	}

	// Structural publish: the subtree is rebuilt, so "New" is a fresh pointer.
	fileGroup.AppendActions(menuLeaf(t, "Later"))
	after := (*fyne.MenuItem)(nil)
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "New" {
			after = it
		}
	}
	if after == nil {
		t.Fatal("structural rebuild dropped the surviving child New")
	}
	if after == before {
		t.Error("structural publish did not rebuild the ami subtree: New kept the " +
			"same fyne.MenuItem pointer; rebuildStructure was skipped")
	}
	if !containsMenuLabel(am.Menu.Items, "Later") {
		t.Error("appended child did not appear after the structural rebuild")
	}
}

// TestMenuContainerSubmenuEmpty_PIN documents M1: isContainer children get a
// ChildMenu that is NEVER populated (the len<cap guard can never pass on the
// cap-0 seed) — the submenu a user sees is always empty.
func TestMenuContainerSubmenuEmpty_PIN(t *testing.T) {
	child := menuLeaf(t, "Child")
	cont := NewActionItem("Tools", "tools", false, true,
		[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
		[]*ActionItem{child})
	am := NewActionableMenu2(cont)

	var contItem *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if it.Label == "Tools" {
			contItem = it
		}
	}
	if contItem == nil {
		t.Fatal("harness: isContainer item missing from the menu")
	}
	if contItem.ChildMenu == nil {
		t.Fatal("M1 pin broken: isContainer item has no ChildMenu at all")
	}
	child.SetName("Renamed child") // any publish: the fill path still can't run
	if len(contItem.ChildMenu.Items) != 0 {
		t.Errorf("M1 pin broken: ChildMenu now has %d items — the fill guard was "+
			"fixed; un-skip TestMenuExpectedContainerSubmenuPopulates", len(contItem.ChildMenu.Items))
	}
}

// TestMenuNegativeStatePanics_PIN documents M6: a negative state indexes
// resources[state] unguarded and panics INSIDE the publisher's pass.
func TestMenuNegativeStatePanics_PIN(t *testing.T) {
	leaf := menuLeaf(t, "Leaf")
	NewActionableMenu2(leaf)

	defer func() {
		r := recover()
		if r == nil {
			t.Error("M6 pin broken: SetState(-1) no longer panics; un-skip "+
				"TestMenuExpectedNegativeStateSafe", r)
			return
		}
		t.Logf("M6 confirmed: %v", r)
	}()
	leaf.SetState(-1)
}

// TestMenuLabelStickyAfterPublish (M12 fix, red before the guard):
// NewActionableMenu2's wrapper is always name "" — NewDataReader must not
// clobber a user-set Menu.Label with it. The bar titles ARE Menu.Label
// (fyne.Menu.Refresh rebuilds the whole bar — menu.go:24 / glfw buildMenu),
// so the clobber was the live "File/View titles vanish" bug. The
// single-item NewActionableMenu keeps following non-empty renames (the
// guard preserves that documented behavior).
func TestMenuLabelStickyAfterPublish(t *testing.T) {
	am, _, _, openItem, _ := menuTree(t)
	am.Menu.Label = "File"

	openItem.SetName("Open doc")
	openItem.Disable(true)
	openItem.SetState(0)
	if got := am.Menu.Label; got != "File" {
		t.Errorf("Menu.Label after bound publishes = %q, want the user-set %q to survive", got, "File")
	}

	single := menuLeaf(t, "Tools")
	am2 := NewActionableMenu(single)
	single.SetName("Tools2")
	if got := am2.Menu.Label; got != "Tools2" {
		t.Errorf("single-item Menu.Label after rename = %q, want %q", got, "Tools2")
	}
}

// TestMenuPropertyOnlyNoBarRefresh (M12a, Arc 1): a property-only publish must
// NOT call Menu.Refresh() — that rebuilds the entire native bar through
// SetMainMenu (the M12 title-wipe family), so doing it on a no-op property write
// is pure churn. The barRefreshes seam counts Menu.Refresh calls: it stays flat
// across property publishes while the shared items still update live, and moves
// once a real structural change forces a rebuild.
func TestMenuPropertyOnlyNoBarRefresh(t *testing.T) {
	am, fileGroup, _, openItem, _ := menuTree(t)

	base := am.barRefreshes

	var open *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "Open" {
			open = it
		}
	}
	if open == nil {
		t.Fatal("harness: Open item not found")
	}

	openItem.SetName("Open doc")
	openItem.Disable(true)
	openItem.SetState(0)
	if got := am.barRefreshes - base; got != 0 {
		t.Errorf("property-only publishes triggered %d bar refreshes, want 0 (M12a)", got)
	}
	// The item still tracks the properties live through the shared pointer.
	if open.Label != "Open doc" || !open.Disabled {
		t.Errorf("item did not refresh live: label=%q disabled=%v", open.Label, open.Disabled)
	}

	fileGroup.AppendActions(menuLeaf(t, "Late"))
	if got := am.barRefreshes - base; got != 1 {
		t.Errorf("structural publish triggered %d bar refreshes, want exactly 1", got)
	}
}

// TestMenuHideTriggersBarRefresh (regression, native menu bar): the persistent
// menu-bar submenu is built ONCE by Fyne (menuBarItem.Child + widget.NewMenu/
// setMenu snapshot the *fyne.Menu.Items), so a membership change — Hide/Show —
// is invisible to the bar until Menu.Refresh() rebuilds it via SetMainMenu. The
// M12a skip must therefore still refresh when the item set changes, even though
// Hide is a property write that leaves the structural revision untouched. Rename/
// disable/state mutate the SHARED *fyne.MenuItem the submenu already wraps, so
// they stay on the skip path (TestMenuPropertyOnlyNoBarRefresh); Hide does not,
// so it must bump barRefreshes (the seam that stands in for SetMainMenu).
func TestMenuHideTriggersBarRefresh(t *testing.T) {
	am, _, newItem, _, _ := menuTree(t)

	hasNew := func() bool { return containsMenuLabel(am.Menu.Items, "New") }
	if !hasNew() {
		t.Fatal("harness: New missing from the fresh menu")
	}

	base := am.barRefreshes

	newItem.Hide(true)
	if hasNew() {
		t.Error("Hide(true) did not drop New from Menu.Items")
	}
	if got := am.barRefreshes - base; got != 1 {
		t.Errorf("Hide(true) triggered %d bar refreshes, want 1 — the native bar "+
			"caches its submenu items and needs Menu.Refresh to drop a hidden item", got)
	}

	newItem.Hide(false)
	if !hasNew() {
		t.Error("Hide(false) did not restore New")
	}
	if got := am.barRefreshes - base; got != 2 {
		t.Errorf("Hide(false) total refreshes = %d, want 2 (membership change both ways)", got)
	}
}

// TestMenuDisposeFreezesUpdates (pin): Dispose stops the whole ami tree —
// later publishes sweep the dead listeners and freeze the menu data.
func TestMenuDisposeFreezesUpdates(t *testing.T) {
	am, _, _, openItem, _ := menuTree(t)
	var item *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if it.Label == "Open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("harness: Open item not found")
	}

	am.Dispose()
	openItem.SetName("Renamed after dispose")
	if item.Label != "Open" {
		t.Errorf("disposed menu kept updating: label = %q", item.Label)
	}
}

func containsMenuLabel(items []*fyne.MenuItem, label string) bool {
	for _, it := range items {
		if !it.IsSeparator && it.Label == label {
			return true
		}
	}
	return false
}

// TestMenuNoListenerRegistrationGrowthAcrossRebuilds (Arc 1): rebuildStructure
// recreates the ami child set on every structural publish. If it does not detach
// the shared rootListener (am) from the OLD subtree first, the recreated
// constructor re-adds one more am to each retained item, so a single property
// publish runs the menu reader once per accumulated registration (AddListener
// does not dedupe). This pins that one publish = one reader pass regardless of
// how many structural rebuilds preceded it.
func TestMenuNoListenerRegistrationGrowthAcrossRebuilds(t *testing.T) {
	am, fileGroup, _, openItem, _ := menuTree(t)

	for i := 0; i < 3; i++ {
		fileGroup.SetActions(fileGroup.subActions...) // structural rebuild, same children
	}

	before := am.readerPasses
	openItem.SetName("Open doc") // ONE property publish on a retained child
	if got := am.readerPasses - before; got != 1 {
		t.Errorf("one property publish ran the menu reader %d times, want 1 — "+
			"rebuildStructure accumulated am registrations on the retained item", got)
	}
}

// --- expected behavior: skip-guarded, RED until the menu revision -----------

func TestMenuExpectedContainerSubmenuPopulates(t *testing.T) {
	t.Skip("M1 (RED pending menu revision): isContainer ChildMenu must populate and track grow/shrink — un-skip with the fix")
}

// TestMenuRemovalNetZeroPropagates (RED before the Arc-1 cancellation fix):
// dropping a menu child that itself carries prior structural revisions must
// still rebuild the menu. A naive ++ bump on SetActions lets the removed child's
// own subtree revision cancel the +1, returning the wrapper root's
// SubtreeRevision to the cached value and skipping the rebuild, so the removed
// children ghost in the menu. SetActions absorbing the outgoing child revisions
// keeps the sum monotonic and makes the removal visible.
func TestMenuRemovalNetZeroPropagates(t *testing.T) {
	pdf := menuLeaf(t, "PDF")
	export := NewActionItem("Export", "export group", false, false,
		[]fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil,
		[]*ActionItem{pdf})
	export.AppendActions(menuLeaf(t, "XML")) // export.structRev = 1 (carries a prior write)
	fileGroup := NewActionItem("File", "file group", false, false,
		[]fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, nil,
		[]*ActionItem{menuLeaf(t, "New"), export})
	am := NewActionableMenu2(fileGroup)

	if !containsMenuLabel(am.Menu.Items, "XML") {
		t.Fatal("harness: Export's XML child missing from the fresh menu")
	}

	fileGroup.SetActions(menuLeaf(t, "Renamed")) // drop New + the rev-carrying export

	if containsMenuLabel(am.Menu.Items, "PDF") || containsMenuLabel(am.Menu.Items, "XML") {
		t.Errorf("net-zero removal did not propagate: removed Export children still in menu: %v", menuLabels(am))
	}
	if !containsMenuLabel(am.Menu.Items, "Renamed") {
		t.Errorf("replacement child missing after net-zero removal: %v", menuLabels(am))
	}
}

func TestMenuExpectedStructuralChangePropagates(t *testing.T) {
	am, fileGroup, _, _, _ := menuTree(t)

	// Append: a child added after construction must reach the flattened menu.
	fileGroup.AppendActions(menuLeaf(t, "Late"))
	if !containsMenuLabel(am.Menu.Items, "Late") {
		t.Errorf("appended child did not reach the menu: items = %v", menuLabels(am))
	}

	// Replace: dropped siblings must disappear, the survivor and the other
	// top-level group stay. (NewActionableMenu2 wrapper publishes on fileGroup;
	// the menu is a listener across the bound subtree, so it sees the bump.)
	fileGroup.SetActions(menuLeaf(t, "Renamed"))
	if containsMenuLabel(am.Menu.Items, "Open") ||
		containsMenuLabel(am.Menu.Items, "PDF") ||
		containsMenuLabel(am.Menu.Items, "XML") {
		t.Errorf("replaced-away siblings still in the menu: items = %v", menuLabels(am))
	}
	if !containsMenuLabel(am.Menu.Items, "Renamed") {
		t.Errorf("replacement child not in the menu: items = %v", menuLabels(am))
	}
	if !containsMenuLabel(am.Menu.Items, "Edit") {
		t.Errorf("untouched top-level group vanished: items = %v", menuLabels(am))
	}
}

func TestMenuExpectedNegativeStateSafe(t *testing.T) {
	t.Skip("M6 (RED pending menu revision): SetState(-1) must not panic (guard state >= 0) — un-skip with the fix")
}
