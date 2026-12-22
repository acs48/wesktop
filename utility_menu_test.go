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
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ActionableMenu / ActionableMenuItem audit harness (2026-12-21 phase 1 —
// backlog M-findings; Arc 1 landed the structural-revision fix, Arc 2 landed
// the menu hardening).
// The *_PIN tests document the CURRENT truth so a later revision cannot change
// it by accident; the TestMenuExpected* tests carry the CORRECT expectations.
// FIXED: M13 + M12a (Arc 1 — TestMenuExpectedStructuralChangePropagates,
// TestMenuHideTriggersBarRefresh); M12a REVISED 2026-12-22 (owner state-icon
// regression — TestMenuVisibleFieldChangeRefreshesBar: the persistent bar
// caches its submenu so VISIBLE field changes must repaint, only no-op
// publishes skip); M1
// (TestMenuExpectedContainerSubmenuPopulates — the M1-empty pin retired per its
// tripwire message); M6 (TestMenuExpectedNegativeStateSafe — the panic pin
// retired per its tripwire message); M2 (TestMenuWrapperSingleRegistration);
// M12b (TestMenuOpenPopupSurvivesRebuild); M4 threading (both readers now
// marshal through fyne.Do — TestMenuWorkerGoroutinePublishApplies pins the
// semantics; the real marshalling is WASM/native-verified, the test driver
// runs fyne.Do INLINE on the calling goroutine).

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

// TestMenuWrapperSingleRegistration (M2): the constructors used to register am
// on the wrapper/root TWICE (once inside NewActionableMenuItem via the rootItem
// recursion, once explicitly), so a publish on that item ran the full menu
// reader — collect + bar decision — twice. The recursion IS the propagation
// mechanism, so the explicit registration is the duplicate. One publish must
// run the reader exactly once.
func TestMenuWrapperSingleRegistration(t *testing.T) {
	root := menuLeaf(t, "Root")
	am := NewActionableMenu(root)

	before := am.readerPasses.Load()
	root.SetName("Root2") // wrapper/root publish: single-item form publishes the root itself
	if got := am.readerPasses.Load() - before; got != 1 {
		t.Errorf("wrapper publish ran the menu reader %d times, want 1 (M2 duplicate registration)", got)
	}

	multi := menuLeaf(t, "Other")
	am2 := NewActionableMenu2(root, multi)
	before = am2.readerPasses.Load()
	root.SetName("Root3")
	if got := am2.readerPasses.Load() - before; got != 1 {
		t.Errorf("root publish on a menu2 ran the reader %d times, want 1", got)
	}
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

// TestMenuVisibleFieldChangeRefreshesBar (M12a REVISED 2026-12-22, owner
// regression "Cycle Mute state never changes the icon"): the Arc-1 premise
// that field writes on the SHARED *fyne.MenuItem are visible without a bar
// rebuild is FALSE for the persistent bar. Fyne's menuBarItem.Child() caches
// the submenu widget.Menu for the bar's lifetime (dismiss only hides it) and
// the menuItem widgets snapshot Icon/Label into canvas objects — they
// re-read the fyne.MenuItem only on their OWN Refresh (hover, one item) or
// when Menu.Refresh() -> SetMainMenu rebuilds the whole bar. So the bar must
// refresh when a VISIBLE field actually changed; only publishes that change
// nothing (the pure re-publish path the benchmark prices) may skip it.
// Membership (Hide/Show) and structure refresh as before.
func TestMenuVisibleFieldChangeRefreshesBar(t *testing.T) {
	am, fileGroup, _, openItem, _ := menuTree(t)

	var open *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "Open" {
			open = it
		}
	}
	if open == nil {
		t.Fatal("harness: Open item not found")
	}

	base := am.barRefreshes.Load()

	// Nothing changed: no rebuild (the M12a win for no-op publishes).
	openItem.NewDataAvaliable()
	openItem.SetName("Open") // same name
	if got := am.barRefreshes.Load() - base; got != 0 {
		t.Errorf("no-op publishes triggered %d bar refreshes, want 0", got)
	}

	// Real field changes: each repaints the bar exactly once.
	openItem.SetName("Open doc")
	if got := am.barRefreshes.Load() - base; got != 1 {
		t.Errorf("rename triggered %d bar refreshes, want 1 (the cached bar "+
			"submenu only re-reads fields on a SetMainMenu rebuild)", got)
	}
	openItem.Disable(true)
	if got := am.barRefreshes.Load() - base; got != 2 {
		t.Errorf("Disable triggered %d refreshes, want 2", got)
	}
	if open.Label != "Open doc" || !open.Disabled {
		t.Errorf("shared item not updated: label=%q disabled=%v", open.Label, open.Disabled)
	}

	// State follows the icon only INSIDE the domain; out-of-range keeps the
	// previous icon and must therefore NOT churn the bar.
	tog := NewActionItem("Tog", "tog", false, false,
		[]fyne.Resource{theme.VolumeUpIcon(), theme.VolumeMuteIcon()}, false, false, false, 0, func(int) {}, nil)
	am2 := NewActionableMenu2(tog)
	b2 := am2.barRefreshes.Load()
	tog.SetState(1)
	if got := am2.barRefreshes.Load() - b2; got != 1 {
		t.Errorf("state change triggered %d refreshes, want 1 (icon swap must repaint)", got)
	}
	tog.SetState(1) // same state: no-op
	tog.SetState(9) // out of domain: icon kept
	if got := am2.barRefreshes.Load() - b2; got != 1 {
		t.Errorf("no-op/out-of-range state writes triggered extra refreshes (%d total), want 1", got)
	}
	tog.SetState(0)
	if got := am2.barRefreshes.Load() - b2; got != 2 {
		t.Errorf("second icon change total = %d, want 2", got)
	}

	fileGroup.AppendActions(menuLeaf(t, "Late"))
	if got := am.barRefreshes.Load() - base; got != 3 {
		t.Errorf("structural publish total refreshes = %d, want 3 (rename+disable+structure)", got)
	}
}

// TestMenuHideTriggersBarRefresh (regression, native menu bar): the persistent
// menu-bar submenu is built ONCE by Fyne (menuBarItem.Child + widget.NewMenu/
// setMenu snapshot the *fyne.Menu.Items), so a membership change — Hide/Show —
// is invisible to the bar until Menu.Refresh() rebuilds it via SetMainMenu. The
// no-op skip must therefore still refresh when the item set changes, even
// though Hide is a property write that leaves the structural revision
// untouched. Rename/disable/state-icon changes are the same class (the cached
// submenu also fails to re-read those fields — see
// TestMenuVisibleFieldChangeRefreshesBar); this test pins the membership half.
func TestMenuHideTriggersBarRefresh(t *testing.T) {
	am, _, newItem, _, _ := menuTree(t)

	hasNew := func() bool { return containsMenuLabel(am.Menu.Items, "New") }
	if !hasNew() {
		t.Fatal("harness: New missing from the fresh menu")
	}

	base := am.barRefreshes.Load()

	newItem.Hide(true)
	if hasNew() {
		t.Error("Hide(true) did not drop New from Menu.Items")
	}
	if got := am.barRefreshes.Load() - base; got != 1 {
		t.Errorf("Hide(true) triggered %d bar refreshes, want 1 — the native bar "+
			"caches its submenu items and needs Menu.Refresh to drop a hidden item", got)
	}

	newItem.Hide(false)
	if !hasNew() {
		t.Error("Hide(false) did not restore New")
	}
	if got := am.barRefreshes.Load() - base; got != 2 {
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

	before := am.readerPasses.Load()
	openItem.SetName("Open doc") // ONE property publish on a retained child
	if got := am.readerPasses.Load() - before; got != 1 {
		t.Errorf("one property publish ran the menu reader %d times, want 1 - "+
			"rebuildStructure accumulated am registrations on the retained item", got)
	}
}

// --- expected behavior: green with the Arc-2 menu revision ------------------

// TestMenuExpectedContainerSubmenuPopulates (M1, un-skipped with the fix — the
// TestMenuContainerSubmenuEmpty_PIN retired per its tripwire message):
// an isContainer item's fyne MenuItem.ChildMenu must populate at first build
// and track grow, shrink and membership across publishes. This is what makes
// flyout submenus (Fyne bar/popup) and macOS native submenus work, and what
// the README's GetMenu() pattern always advertised.
func TestMenuExpectedContainerSubmenuPopulates(t *testing.T) {
	childA := menuLeaf(t, "A")
	childB := menuLeaf(t, "B")
	cont := NewActionItem("Tools", "tools", false, true,
		[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
		[]*ActionItem{childA, childB})
	am := NewActionableMenu2(cont)

	// The structural rebuild replaces the fyne.MenuItem of surviving children
	// with fresh instances (TestMenuRebuildOnStructure_PIN), so the container
	// item must be RE-LOCATED after every structural write; membership and
	// property steps keep the same pointer and are checked against it.
	findCont := func() *fyne.MenuItem {
		for _, it := range am.Menu.Items {
			if !it.IsSeparator && it.Label == "Tools" {
				return it
			}
		}
		t.Fatal("harness: isContainer item missing from the menu")
		return nil
	}
	subLabels := func(contItem *fyne.MenuItem) string {
		if contItem.ChildMenu == nil {
			t.Fatal("isContainer item must carry a ChildMenu")
		}
		var out []string
		for _, it := range contItem.ChildMenu.Items {
			if it.IsSeparator {
				out = append(out, "|")
				continue
			}
			out = append(out, it.Label)
		}
		return strings.Join(out, ",")
	}

	contItem := findCont()
	if got := subLabels(contItem); got != "A,B" {
		t.Errorf("ChildMenu at first build = [%s], want [A,B] (M1: the old len<cap guard left it permanently empty)", got)
	}

	// Grow: a structural append must reach the ChildMenu (fresh item after the
	// rebuild — re-locate, then check).
	cont.AppendActions(menuLeaf(t, "C"))
	contItem = findCont()
	if got := subLabels(contItem); got != "A,B,C" {
		t.Errorf("ChildMenu after AppendActions = [%s], want [A,B,C]", got)
	}

	// Shrink: dropping a child must leave it out (again a fresh item).
	cont.SetActions(childA, childB)
	contItem = findCont()
	if got := subLabels(contItem); got != "A,B" {
		t.Errorf("ChildMenu after SetActions shrink = [%s], want [A,B]", got)
	}

	// Membership: Hide/Show on a child tracks WITHOUT a structural write (the
	// shared menu listener re-collects every container's ChildMenu).
	childB.Hide(true)
	if got := subLabels(contItem); got != "A" {
		t.Errorf("ChildMenu after Hide(B) = [%s], want [A] (pointer must stay stable across a property write)", got)
	}
	childB.Hide(false)
	if got := subLabels(contItem); got != "A,B" {
		t.Errorf("ChildMenu after Show(B) = [%s], want [A,B]", got)
	}

	// Shared-pointer identity: a rename reaches the ChildMenu item live (the
	// ChildMenu wraps the SAME *fyne.MenuItem the rest of the menu uses).
	childA.SetName("A2")
	if contItem.ChildMenu.Items[0].Label != "A2" {
		t.Errorf("ChildMenu item label = %q, want the live rename A2", contItem.ChildMenu.Items[0].Label)
	}

	// The README pattern: NewActionableMenuItem(root, nil, nil) + GetMenu()
	// must return a POPULATED menu (it always advertised this; M1 made it a
	// permanently empty shell).
	ami := NewActionableMenuItem(cont, nil, nil)
	t.Cleanup(ami.Dispose)
	if m := ami.GetMenu(); m == nil || len(m.Items) == 0 {
		t.Errorf("GetMenu() returned %v — must be populated for a group with children", m)
	}
}

// TestMenuExpectedNegativeStateSafe (M6, un-skipped with the fix — the
// TestMenuNegativeStatePanics_PIN retired per its tripwire message): a state
// outside [0, len(resources)) must NOT panic inside the publisher's pass
// (the crash would run in the SETTER's call stack and take down any consumer
// publishing a bad state). Out-of-range keeps the previous icon.
func TestMenuExpectedNegativeStateSafe(t *testing.T) {
	iconA, iconB := theme.VolumeUpIcon(), theme.VolumeMuteIcon()
	leaf := NewActionItem("Tog", "tog", false, false,
		[]fyne.Resource{iconA, iconB}, false, false, false, 0, func(int) {}, nil)
	am := NewActionableMenu2(leaf)

	var item *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "Tog" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("harness: Tog item not found")
	}
	if item.Icon != iconA {
		t.Fatalf("harness: initial icon = %v, want iconA", item.Icon)
	}

	leaf.SetState(1) // in range: icon follows
	if item.Icon != iconB {
		t.Fatalf("icon after SetState(1) = %v, want iconB", item.Icon)
	}

	leaf.SetState(-1) // negative: no panic, icon keeps the previous one
	if item.Icon != iconB {
		t.Errorf("icon after SetState(-1) = %v, want the previous iconB (degrade, do not crash)", item.Icon)
	}

	leaf.SetState(9) // beyond the end: same degrade
	if item.Icon != iconB {
		t.Errorf("icon after SetState(9) = %v, want the previous iconB", item.Icon)
	}

	leaf.SetState(0) // recovery still works
	if item.Icon != iconA {
		t.Errorf("icon after SetState(0) = %v, want iconA", item.Icon)
	}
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

// TestMenuWorkerGoroutinePublishApplies (M4): a publish on a menu-bound item
// from a BACKGROUND goroutine must apply the update and stay race-clean. The
// readers keep the liveness answer synchronous and marshal all Fyne work
// through fyne.Do (never DoAndWait) with per-listener pending coalescing.
//
// SEMANTICS PIN ONLY (AGENTS test-driver contract): the test driver runs
// fyne.Do INLINE on the calling goroutine, so this proves WHAT is applied and
// that the -race detector sees no unsynchronised Fyne-object access through
// our path; the marshalling itself is verified natively (example_menu worker
// button) — it cannot be unit-pinned.
func TestMenuWorkerGoroutinePublishApplies(t *testing.T) {
	am, _, _, openItem, _ := menuTree(t)
	kid := menuLeaf(t, "Kid") // built on the test goroutine (menuLeaf uses t.Helper)

	var item *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "Open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("harness: Open item not found")
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		openItem.SetName("Open from worker") // property publish from a worker
		openItem.AppendActions(kid)          // structural publish from a worker
	}()
	<-done // happens-before edge: everything the worker applied is visible here

	if item.Label != "Open from worker" {
		t.Errorf("worker property publish not applied: label = %q", item.Label)
	}
	if !containsMenuLabel(am.Menu.Items, "Kid") {
		t.Errorf("worker structural publish not applied: items = %v", menuLabels(am))
	}
}

// TestMenuDisposeInertsQueuedApply (M4 guard): a publish whose reader passed
// the synchronous liveness check but whose queued apply meets a disposed
// listener must be inert (the stop-listening re-check inside the closure) and
// must not resurrect updates on the dead tree. Under the test driver the
// re-check is directly callable: a manual NewDataReader after Dispose must
// report false and leave the data frozen.
func TestMenuDisposeInertsQueuedApply(t *testing.T) {
	am, _, _, openItem, _ := menuTree(t)
	var item *fyne.MenuItem
	for _, it := range am.Menu.Items {
		if !it.IsSeparator && it.Label == "Open" {
			item = it
		}
	}
	if item == nil {
		t.Fatal("harness: Open item not found")
	}

	am.Dispose()
	if am.NewDataReader() {
		t.Error("NewDataReader on a disposed menu must report false")
	}
	before := am.barRefreshes.Load()
	openItem.SetName("after dispose")
	if item.Label != "Open" {
		t.Errorf("disposed menu resurrected an update: label = %q", item.Label)
	}
	if am.barRefreshes.Load() != before {
		t.Error("post-dispose publish refreshed the bar of a disposed menu")
	}
}

// TestMenuOpenPopupSurvivesRebuild (M12b): a widget.PopUpMenu built from
// am.Menu snapshots the item list at open (widget.setMenu copies the slice);
// a structural publish while it is open must neither orphan a second overlay
// nor disturb the open one (Menu.Refresh only rebuilds windows whose MainMenu
// contains the menu — a popup overlay is not one). This is the menu-side of
// the Ribbon R2 lesson: wesktop hides the popups it owns (Ribbon.livePopup,
// pinned by TestR12RebuildDismissesOpenSubmenu); a caller-owned popup is the
// caller's to dismiss and stays valid (its shared *fyne.MenuItem items keep
// working; membership shown is the snapshot from open time).
func TestMenuOpenPopupSurvivesRebuild(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	t.Cleanup(win.Close)

	am, fileGroup, _, openItem, _ := menuTree(t)

	popup := widget.NewPopUpMenu(am.Menu, win.Canvas())
	popup.ShowAtPosition(fyne.NewPos(4, 4))
	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("harness: overlays after open = %d, want 1", n)
	}

	fileGroup.AppendActions(menuLeaf(t, "Late")) // structural rebuild under the open popup
	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Errorf("structural rebuild left %d overlays, want the single open popup (no churn, no orphan)", n)
	}
	if !popup.Visible() {
		t.Error("the rebuild dismissed the caller's open popup; the menu must not touch overlays it does not own")
	}

	openItem.SetName("Open doc") // property publish under the open popup
	if n := len(win.Canvas().Overlays().List()); n != 1 {
		t.Errorf("property publish left %d overlays, want 1", n)
	}

	popup.Dismiss()
	if n := len(win.Canvas().Overlays().List()); n != 0 {
		t.Errorf("dismiss left %d overlays, want 0 (no leaked overlay)", n)
	}
	am.Dispose() // disposing the menu with its popup dismissed must not panic
}

// TestMenuChildRefreshGating (review fix, red→green): the FIRST populate of a
// just-created ChildMenu is not a membership CHANGE — a fresh fyne.Menu has no
// snapshot consumer, and fyne.Menu.Refresh is app-global work
// (CurrentApp().Driver().AllWindows()): fired from a constructor it panics
// before an app exists and scans/refreshes other windows otherwise. The old
// code never reached a constructor-time ChildMenu refresh (the len<cap guard
// could not pass); the M1 repopulate must not resurrect it. Subsequent
// membership changes DO refresh the bound child menu.
func TestMenuChildRefreshGating(t *testing.T) {
	childA := menuLeaf(t, "A")
	childB := menuLeaf(t, "B")
	cont := NewActionItem("Tools", "tools", false, true,
		[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
		[]*ActionItem{childA, childB})
	am := NewActionableMenu2(cont)
	defer am.Dispose()

	var sumChildRefreshes func(ami *ActionableMenuItem) int64
	sumChildRefreshes = func(ami *ActionableMenuItem) int64 {
		n := ami.childRefreshes.Load()
		for _, o := range ami.subActionableMenuItems {
			n += sumChildRefreshes(o)
		}
		return n
	}
	if n := sumChildRefreshes(am.mActionableMenuItem); n != 0 {
		t.Errorf("menu construction refreshed ChildMenus %d times, want 0 "+
			"(first populate of a fresh ChildMenu must not call the app-global Menu.Refresh)", n)
	}

	// Membership change of a BOUND child menu still refreshes it exactly once.
	childB.Hide(true)
	if n := sumChildRefreshes(am.mActionableMenuItem); n != 1 {
		t.Errorf("Hide inside the container refreshed ChildMenus %d times, want 1", n)
	}
	childB.Hide(false)
	if n := sumChildRefreshes(am.mActionableMenuItem); n != 2 {
		t.Errorf("Show inside the container refreshed ChildMenus %d times, want 2 total", n)
	}
	// Property-only writes never refresh the child menu.
	childA.SetName("A2")
	childA.SetState(1)
	if n := sumChildRefreshes(am.mActionableMenuItem); n != 2 {
		t.Errorf("property writes refreshed ChildMenus (total %d, want 2)", n)
	}
}

// TestMenuBenchTreeMatchesPinnedShape (review F8): the benchmarks price the
// File flatten; the functional pins assert the same flatten. These two tree
// builders are twins — this cross-check trips if either changes the VISIBLE
// STRUCTURE (labels + separator positions) so the benchmarks cannot silently
// stop pricing the shape the tests pin.
func TestMenuBenchTreeMatchesPinnedShape(t *testing.T) {
	am, _, _, _, _ := menuTree(t)
	bench, _, _, _ := menuBenchTree(t)

	pin := strings.Join(menuLabels(am), ",")
	b := strings.Join(menuLabels(bench), ",")
	if !strings.HasPrefix(pin, b) || (len(pin) > len(b) && pin[len(b)] != ',') {
		t.Errorf("bench tree shape diverged from the pinned tree:\n bench = [%s]\n  pin = [%s] (pin must start with the bench flatten)", b, pin)
	}
}

// --- benchmarks: the two publish paths, priced honestly ---------------------
//
// TEST-DRIVER TAX (M4): since Arc 2 every publish marshals its apply through
// fyne.Do, and on an UN-migrated app the legacy fyne.Do path runs a
// main-goroutine thread check (EnsureNotMain -> runtime.Stack, ~4-8 us) per
// call — two calls per menu publish (leaf reader + menu reader). With default
// flags this dominates the numbers. Benchmark under `-tags=migrated_fynedo`
// for the real per-apply cost: property-only ~0.7-0.9 us / 24 allocs (AT the
// Arc-1 ~0.8-1.0 us / 31 allocs level — the M1 tree re-apply walk is paid
// back by reusing the root collect for Menu.Items, review F6); structural
// rebuild ~8.7-9.7 us / 74 allocs (vs Arc-1 ~7.1-7.4 us / 85 — honest +~10-25%
// time for the full-tree re-apply, fewer allocs than Arc 1). The marshalling
// itself costs a real app a queue post, not a stack unwind; FlexButton/
// MiniWidget/Ribbon publish paths pay the same guard and it disappears for
// apps declaring the fyneDo migration in their FyneApp.toml.

// treeHelper accepts *testing.T and *testing.B so the pin tree and the bench
// tree can be cross-checked by a test (review F8: twins must not silently
// diverge in shape).
type treeHelper interface{ Helper() }

// menuBenchTree: a wrapper over File(3 leaves incl. Export(2 leaves)) —
// the flattened bar shape the examples actually build. TestMenuBenchTreeMatchesPinnedShape
// pins it against the functional-pin tree.
func menuBenchTree(t treeHelper) (*ActionableMenu, *ActionItem, *ActionItem, []*ActionItem) {
	t.Helper()
	newItem := NewActionItem("New", "new", false, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(int) {}, nil)
	openItem := NewActionItem("Open", "open", false, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, func(int) {}, nil)
	pdf := NewActionItem("PDF", "pdf", false, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(int) {}, nil)
	xml := NewActionItem("XML", "xml", false, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(int) {}, nil)
	export := NewActionItem("Export", "export", false, false, []fyne.Resource{theme.MediaRecordIcon()}, false, false, false, 0, nil,
		[]*ActionItem{pdf, xml})
	children := []*ActionItem{newItem, openItem, export}
	fileGroup := NewActionItem("File", "file", false, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, nil, children)
	am := NewActionableMenu2(fileGroup)
	return am, fileGroup, openItem, children
}

// BenchmarkMenuPublishPropertyOnly prices a no-op publish on a menu-bound item
// (data unchanged): the reader re-collects the item list but must NOT rebuild
// the ami tree nor refresh the bar (M12a revised gate — only a VISIBLE change
// or membership/structure triggers a rebuild). The residual cost is the
// re-collect walk.
func BenchmarkMenuPublishPropertyOnly(b *testing.B) {
	am, _, openItem, _ := menuBenchTree(b)
	defer am.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		openItem.NewDataAvaliable() // no-op publish: gate skips rebuild + bar
	}
}

// BenchmarkMenuRebuild prices the structural path: full ami subtree teardown +
// rebuild + Menu.Items re-collect + bar refresh per structural write.
func BenchmarkMenuRebuild(b *testing.B) {
	am, fileGroup, _, children := menuBenchTree(b)
	defer am.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fileGroup.SetActions(children...) // structural same-content rewrite: full rebuild
	}
}
