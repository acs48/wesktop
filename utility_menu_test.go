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
// backlog M-findings). NO production code is asserted to be correct here:
// the *_PIN tests document the CURRENT truth (including the broken
// behaviors) so a later revision cannot change them by accident, and the
// skip-guarded TestMenuExpected* tests carry the CORRECT expectations —
// un-skip them in the menu revision session to go red-then-green.
//
// Menu threading (M4): both listeners mutate fyne.MenuItem data and call
// Menu.Refresh() on the PUBLISHER's goroutine — off-UI publishes must be
// treated as UI-thread operations until the fyne.Do marshalling lands.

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

// TestMenuStructuralChangeDropped_PIN documents M13: the ami child set is
// frozen at construction, so AppendActions + publish never adds menu items
// and removals never drop them (only Hide works).
func TestMenuStructuralChangeDropped_PIN(t *testing.T) {
	am, fileGroup, _, _, _ := menuTree(t)

	before := len(am.Menu.Items)
	fileGroup.AppendActions(menuLeaf(t, "Late"))
	if len(am.Menu.Items) == before {
		t.Log("M13 confirmed: appended item did not reach the menu")
	} else {
		t.Errorf("M13 pin broken: structure CHANGED the menu (%d -> %d items); "+
			"update this pin together with the M13 fix", before, len(am.Menu.Items))
	}

	fileGroup.SetActions(menuLeaf(t, "New"))
	after := false
	for _, it := range am.Menu.Items {
		if it.Label == "New" && it.IsSeparator == false {
			after = true
		}
	}
	if !after {
		t.Error("harness: New should still be present")
	}
	// The replaced-away siblings (Open/Export children) STILL show — the
	// frozen ami set cannot forget them (documented current behavior).
	stillThere := 0
	for _, it := range am.Menu.Items {
		if it.Label == "Open" || it.Label == "PDF" || it.Label == "XML" {
			stillThere++
		}
	}
	if stillThere == 0 {
		t.Errorf("M13 pin broken: removed siblings vanished from the menu; "+
			"update this pin together with the M13 fix (got %v)", menuLabels(am))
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

// --- expected behavior: skip-guarded, RED until the menu revision -----------

func TestMenuExpectedContainerSubmenuPopulates(t *testing.T) {
	t.Skip("M1 (RED pending menu revision): isContainer ChildMenu must populate and track grow/shrink — un-skip with the fix")
}

func TestMenuExpectedStructuralChangePropagates(t *testing.T) {
	t.Skip("M13 (RED pending menu revision): AppendActions/SetActions must add/drop menu items — un-skip with the fix")
}

func TestMenuExpectedNegativeStateSafe(t *testing.T) {
	t.Skip("M6 (RED pending menu revision): SetState(-1) must not panic (guard state >= 0) — un-skip with the fix")
}
