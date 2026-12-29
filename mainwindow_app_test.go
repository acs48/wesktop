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
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// MainWindow revision suite (2026-12-28 session, backlog MainWindow arc
// MW1-MW8): the shell had ZERO tests before this arc. Red pins: the AddLeftTab
// name dropped by the icon branch (MW1), the missing nil-input guards whose
// absence defers a crash into Fyne paint time (MW4). Behavior pins: binding
// Set* syncs the bot-bar widgets through the v2.7.4 fyne.Do-marshalled
// trigger (MW6), and the ReplaceRibbonTab swap keeps surviving tabs in place.

func mainWindowHarness(t *testing.T) *MainWindow {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return NewMainWindow(a, "Test App")
}

// expectGuardPanics runs fn and requires a panic whose message carries the
// given guard marker — a runtime nil-deref (the pre-guard failure mode, which
// fires later and at the wrong site) must NOT satisfy it.
func expectGuardPanics(t *testing.T, marker string, fn func()) {
	t.Helper()
	var got any
	func() {
		defer func() { got = recover() }()
		fn()
	}()
	if got == nil {
		t.Fatalf("expected guard panic %q, got none", marker)
	}
	if s, ok := got.(string); !ok || !strings.Contains(s, marker) {
		t.Fatalf("expected guard panic %q, got %v", marker, got)
	}
}

// MW1 RED: an icon-bearing left tab currently drops the name (the icon branch
// builds the TabItem with "" text), contradicting the README example.
func TestMWAddLeftTabKeepsTextWithIcon(t *testing.T) {
	mw := mainWindowHarness(t)
	mw.AddLeftTab("Panel", theme.HomeIcon(), nil, widget.NewLabel("content"))

	items := mw.leftTabs.Items
	if len(items) != 1 {
		t.Fatalf("expected 1 left tab, got %d", len(items))
	}
	if items[0].Text != "Panel" {
		t.Fatalf("left tab lost its name under the icon branch: Text=%q, want %q",
			items[0].Text, "Panel")
	}
	if items[0].Icon == nil {
		t.Fatal("expected the icon to be kept alongside the text")
	}
}

// MW4 RED: nil inputs must fail fast at the call site with a documented guard
// panic, not append a poisoned tab that crashes inside Fyne at paint time.
func TestMWAddRibbonTabNilGuard(t *testing.T) {
	mw := mainWindowHarness(t)
	expectGuardPanics(t, "non-nil", func() { mw.AddRibbonTab(nil) })
	if len(mw.ribbon.Items) != 0 {
		t.Fatal("rejected nil tab must not be appended")
	}
}

func TestMWAddLeftTabNilContentGuard(t *testing.T) {
	mw := mainWindowHarness(t)
	expectGuardPanics(t, "non-nil", func() {
		mw.AddLeftTab("Panel", nil, nil, nil)
	})
	if len(mw.leftTabs.Items) != 0 {
		t.Fatal("rejected nil content tab must not be appended")
	}
}

// MW6 pin: the status bindings drive the bot-bar widgets — same-goroutine
// Set to widget sync through the constructor-registered bindings. The
// cross-goroutine fyne.Do marshalling half of the "any goroutine" contract is
// the real-driver/WASM class (AGENTS.md) and NOT observable under the
// inline-Do test driver.
func TestMWStatusMessageProgressBindingSync(t *testing.T) {
	mw := mainWindowHarness(t)

	mw.SetStatus("Ready")
	mw.SetMessage("working")
	mw.SetProgress(0.5)

	status, ok := mw.botBar.Objects[0].(*widget.Label)
	if !ok {
		t.Fatal("botBar[0] is not a bound Label")
	}
	if status.Text != "Ready" {
		t.Fatalf("SetStatus did not reach the bound label: %q", status.Text)
	}
	message, ok := mw.botBar.Objects[1].(*widget.Label)
	if !ok {
		t.Fatal("botBar[1] is not a bound Label")
	}
	if message.Text != "working" {
		t.Fatalf("SetMessage did not reach the bound label: %q", message.Text)
	}
	progress, ok := mw.botBar.Objects[2].(*widget.ProgressBar)
	if !ok {
		t.Fatal("botBar[2] is not a bound ProgressBar")
	}
	if progress.Value != 0.5 {
		t.Fatalf("SetProgress did not reach the bound bar: %v", progress.Value)
	}
}

// Pin: the ReplaceRibbonTab swap locates the old tab and keeps the others.
func TestMWReplaceRibbonTabSwapsInPlace(t *testing.T) {
	mw := mainWindowHarness(t)
	first := container.NewTabItem("A", widget.NewLabel("a"))
	second := container.NewTabItem("B", widget.NewLabel("b"))
	replacement := container.NewTabItem("A2", widget.NewLabel("a2"))

	mw.AddRibbonTab(first)
	mw.AddRibbonTab(second)
	mw.ReplaceRibbonTab(first, replacement)

	items := mw.ribbon.Items
	if len(items) != 2 || items[0] != replacement || items[1] != second {
		t.Fatalf("replace did not swap in place: %#v", items)
	}

	mw.ReplaceRibbonTab(container.NewTabItem("ghost", widget.NewLabel("g")),
		container.NewTabItem("x", widget.NewLabel("x")))
	if len(items) != 2 || items[0] != replacement || items[1] != second {
		t.Fatalf("replacing a missing tab must leave the tab set pointer-identical: %#v", items)
	}
	// (The churn difference — no SetItems/Refresh on a miss — is a repaint
	// effect, not assertion-observable under the on-demand-paint driver.)
}

// Pin: replacing with a tab that is already in the bar panics — a duplicate
// pointer would give two buttons over one TabItem and ghost on removal.
func TestMWReplaceRibbonTabDuplicateGuard(t *testing.T) {
	mw := mainWindowHarness(t)
	first := container.NewTabItem("A", widget.NewLabel("a"))
	second := container.NewTabItem("B", widget.NewLabel("b"))
	mw.AddRibbonTab(first)
	mw.AddRibbonTab(second)

	expectGuardPanics(t, "already in the ribbon", func() {
		mw.ReplaceRibbonTab(first, second)
	})
	items := mw.ribbon.Items
	if len(items) != 2 || items[0] != first || items[1] != second {
		t.Fatalf("a rejected replace must not touch the bar: %#v", items)
	}
}

// MW2/MW3 pin: the tab half of the handle — Select/RemoveLeftTab drive the
// private leftTabs through the TabItem identity; misses and nil removes are
// inert, a nil select fails fast.
func TestMWLeftTabSelectRemove(t *testing.T) {
	mw := mainWindowHarness(t)
	a := mw.AddLeftTab("A", nil, nil, widget.NewLabel("a"))
	b := mw.AddLeftTab("B", nil, nil, widget.NewLabel("b"))

	mw.SelectLeftTab(b.TabItem)
	if mw.leftTabs.Selected() != b.TabItem {
		t.Fatal("SelectLeftTab did not activate the tab")
	}
	mw.SelectLeftTab(container.NewTabItem("ghost", widget.NewLabel("g")))
	if mw.leftTabs.Selected() != b.TabItem {
		t.Fatal("selecting a non-present tab must be inert")
	}
	expectGuardPanics(t, "non-nil", func() { mw.SelectLeftTab(nil) })

	mw.RemoveLeftTab(a.TabItem)
	items := mw.leftTabs.Items
	if len(items) != 1 || items[0] != b.TabItem {
		t.Fatalf("RemoveLeftTab did not remove the tab: %#v", items)
	}
	mw.RemoveLeftTab(nil)
	if len(mw.leftTabs.Items) != 1 {
		t.Fatal("RemoveLeftTab(nil) must be inert")
	}
}

// Pin: the shell structure the frame promises — ribbon top, left tabs center,
// bot bar bottom; an empty-mini-widget left tab hides its sidebar rail.
func TestMWShellStructure(t *testing.T) {
	mw := mainWindowHarness(t)
	content := widget.NewLabel("center")
	handle := mw.AddLeftTab("Solo", nil, nil, content)

	if handle == nil {
		t.Fatal("AddLeftTab must return the management handle")
	}
	if handle.Sidebar == nil || handle.Split == nil || handle.TabItem == nil {
		t.Fatalf("incomplete handle: %#v", handle)
	}
	if handle.Split.Leading != fyne.CanvasObject(handle.Sidebar) {
		t.Fatal("the handle Split must carry the sidebar rail")
	}
	if handle.Split.Trailing != content {
		t.Fatal("the handle Split must carry the caller content")
	}
	if handle.Sidebar.Visible() {
		t.Fatal("a sidebar with no panels must start hidden")
	}
}

// Post-review pin: rail visibility follows the panel set through the handle —
// AddWidget shows a rail that started empty (the hidden-rail trap), removing
// the last panel hides it again.
func TestMWEmptyRailFollowsPanelSet(t *testing.T) {
	mw := mainWindowHarness(t)
	panel := NewMiniWidget("P", true, 24, widget.NewLabel("x"), false,
		true, nil, false, nil, false, nil, nil, false, nil, nil, mw.Window.Canvas())

	handle := mw.AddLeftTab("Empty", nil, nil, widget.NewLabel("center"))
	if handle.Sidebar.Visible() {
		t.Fatal("empty rail must start hidden")
	}

	handle.Sidebar.AddWidget(panel)
	if !handle.Sidebar.Visible() {
		t.Fatal("the first panel must show the rail (invisible-panel trap)")
	}

	handle.Sidebar.RemoveWidget(panel)
	if handle.Sidebar.Visible() {
		t.Fatal("removing the last panel must hide the rail again")
	}
}

// MW2 pin: the returned handle is the reachable management surface — the
// SideBar contract "detach before the caller disposes" must be executable
// through MainWindow (the arc that shipped AddWidget/RemoveWidget was
// unreachable through this frame before it).
func TestMWSidebarManageableThroughHandle(t *testing.T) {
	mw := mainWindowHarness(t)
	panel := NewMiniWidget("P", true, 24, widget.NewLabel("x"), false,
		true, nil, false, nil, false, nil, nil, false, nil, nil, mw.Window.Canvas())

	handle := mw.AddLeftTab("Ops", nil, nil, widget.NewLabel("center"))
	handle.Sidebar.AddWidget(panel)
	if !handle.Sidebar.contains(panel) {
		t.Fatal("AddWidget through the handle did not attach the panel")
	}
	if !handle.Sidebar.Visible() {
		t.Fatal("the first panel through the handle must show the rail")
	}

	handle.Sidebar.RemoveWidget(panel)
	if handle.Sidebar.contains(panel) {
		t.Fatal("RemoveWidget through the handle did not detach the panel")
	}
	if handle.Sidebar.Visible() {
		t.Fatal("the rail must hide again when emptied through the handle")
	}
	panel.Dispose()
}
