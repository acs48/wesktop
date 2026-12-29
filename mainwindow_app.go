// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// MainWindow is a ready-made application shell: a top ribbon tab bar, a
// content area whose tabs each pair a SideBar mini-widget rail with the
// caller's content, and a bottom status/message/progress bar. The user only
// adds content — the frame layout itself is fixed.
//
// # Model
//
// The top bar holds ribbon tabs: pass a Ribbon's TabItem to AddRibbonTab
// (NewRibbonFromActionItem(...).GetTabItem()). Each left tab created by
// AddLeftTab builds a SideBar from the caller's MiniWidgets beside the given
// content and returns a LeftTab handle — the rail, the divider offset and the
// tab are only reachable through it.
//
// The bottom bar is driven by the three exported bindings: StatusString and
// MessageString are live labels, ProgressFrac a ProgressBar (values outside
// 0..1 clamp at paint). The Ribbon's toolTipper is a status-bar pattern:
// hand it mw.StatusString and hovered action descriptions appear in the bar.
//
// # Ownership
//
// MainWindow never disposes anything the caller puts in it. Ribbon widgets,
// tab contents and MiniWidgets stay caller-owned: dispose them per their own
// contracts, and detach a MiniWidget from its SideBar (LeftTab.Sidebar.
// RemoveWidget) BEFORE disposing it. The shell itself owns no teardown; the
// bindings and their bound widgets share the MainWindow's lifetime.
//
// # Threading
//
// The shell is a plain Fyne composite: all structural methods
// (AddRibbonTab/RemoveRibbonTab/ReplaceRibbonTab/AddLeftTab/ShowAndRun) are
// UI-goroutine-only. SetStatus/SetMessage/SetProgress are safe from ANY
// goroutine: a binding trigger marshals the widget refresh through fyne.Do
// (verified fyne v2.7.4).
type MainWindow struct {
	Window fyne.Window

	// Main layout components
	ribbon   *container.AppTabs // Top menu ribbon (doesn't affect content)
	leftTabs *container.AppTabs // Left side tabs for content switching
	botBar   *fyne.Container

	// Status bar components
	StatusString  binding.String
	MessageString binding.String
	ProgressFrac  binding.Float
}

// MainWindowConfig holds configuration for creating a main window.
//
// Deprecated: no constructor consumes this config yet — it is reserved for
// the planned NewMainWindowFromConfig (backlog P2-2). Until that lands,
// compose the shell with AddRibbonTab/AddLeftTab.
type MainWindowConfig struct {
	Title      string
	RibbonTabs []RibbonTabConfig // Top menu tabs (no content switching)
	LeftTabs   []LeftTabConfig   // Left side tabs with content
}

// RibbonTabConfig holds configuration for a ribbon tab (menu only).
//
// Deprecated: consumed by no constructor yet (see MainWindowConfig, P2-2).
type RibbonTabConfig struct {
	Name   string
	Menu   Actionable
	Width  float32
	Height float32
	Status binding.String
}

// LeftTabConfig holds configuration for a left-side tab with content.
//
// Deprecated: consumed by no constructor yet (see MainWindowConfig, P2-2).
type LeftTabConfig struct {
	Name            string
	Icon            fyne.Resource // Optional icon
	LeftMiniWidgets []*MiniWidget
	RightContent    fyne.CanvasObject
}

// LeftTab is the management handle returned by AddLeftTab. The shell builds a
// SideBar rail and a Split divider inside every left tab; without this handle
// they were unreachable for the widget's lifetime.
//
// The fields are live references into the tab: manage panels through
// Sidebar (AddWidget/RemoveWidget/Rebuild/EnableMoveWidget — UI goroutine),
// retune the divider through Split.SetOffset (0..1 — a bare Offset field
// write only applies on the next relayout, use SetOffset from a handler), and
// select or remove the tab by passing TabItem to MainWindow.SelectLeftTab or
// RemoveLeftTab. MiniWidgets stay caller-owned: detach a panel from the
// Sidebar BEFORE disposing it.
type LeftTab struct {
	TabItem *container.TabItem // tab identity — for SelectLeftTab/RemoveLeftTab
	Sidebar *SideBar           // the mini-widget rail (leading side of Split)
	Split   *container.Split   // the draggable rail/content divider (HSplit)
}

// NewMainWindow creates the shell: top ribbon tabs, left content tabs and the
// bottom status bar on a new window of app a (title sets the window caption).
// The window starts with empty tab bars; fill them with AddRibbonTab and
// AddLeftTab. UI goroutine only.
func NewMainWindow(a fyne.App, title string) *MainWindow {
	mw := &MainWindow{}

	mw.Window = a.NewWindow(title)

	// Initialize status bindings
	mw.StatusString = binding.NewString()
	mw.MessageString = binding.NewString()
	mw.ProgressFrac = binding.NewFloat()

	// Create top tabs for content switching
	mw.ribbon = container.NewAppTabs()
	mw.ribbon.SetTabLocation(container.TabLocationTop)

	// Create left tabs for content switching
	mw.leftTabs = container.NewAppTabs()
	mw.leftTabs.SetTabLocation(container.TabLocationLeading)

	// Create bot bar: the status label holds the expanding slot, the message
	// and the progress bar keep their MinSize flush right.
	mw.botBar = container.New(
		&ExpandingFirstUnpaddedHBox{},
		widget.NewLabelWithData(mw.StatusString),
		widget.NewLabelWithData(mw.MessageString),
		widget.NewProgressBarWithData(mw.ProgressFrac),
	)

	// Create main layout: top ribbon + left tabs + bottom bar
	mw.Window.SetContent(
		container.NewBorder(
			mw.ribbon, mw.botBar, nil, nil, mw.leftTabs,
		),
	)

	return mw
}

// AddRibbonTab adds a ribbon tab to the top menu (doesn't affect content).
// Pass a Ribbon's GetTabItem() (or any TabItem). Panics on a nil tab; the UI
// goroutine only. Tabs are never deduped — appending the same pointer twice
// yields two buttons over one TabItem. The tab content stays caller-owned —
// MainWindow never disposes it, not even on RemoveRibbonTab.
func (m *MainWindow) AddRibbonTab(tab *container.TabItem) {
	if tab == nil {
		panic("wesktop: AddRibbonTab requires a non-nil tab")
	}
	m.ribbon.Append(tab)
}

// RemoveRibbonTab removes a ribbon tab from the top menu. The removed tab and
// its content (e.g. a Ribbon widget) are the caller's to dispose; the shell
// touches nothing. UI goroutine only.
func (m *MainWindow) RemoveRibbonTab(tab *container.TabItem) {
	m.ribbon.Remove(tab)
}

// ReplaceRibbonTab swaps an existing ribbon tab for a new one in place,
// keeping the tab position; an oldTab present twice is replaced at its first
// occurrence. A miss (oldTab not present) is inert. Panics on a nil
// oldTab/newTab or when newTab is already in the bar (a duplicate pointer
// would give two buttons over one TabItem and ghost on removal); the UI
// goroutine only. The outgoing tab stays caller-owned.
func (m *MainWindow) ReplaceRibbonTab(oldTab, newTab *container.TabItem) {
	if oldTab == nil || newTab == nil {
		panic("wesktop: ReplaceRibbonTab requires non-nil tabs")
	}
	items := make([]*container.TabItem, len(m.ribbon.Items))
	copy(items, m.ribbon.Items)
	for _, itm := range items {
		if itm == newTab {
			panic("wesktop: ReplaceRibbonTab newTab is already in the ribbon")
		}
	}
	for i, itm := range items {
		if itm == oldTab {
			items[i] = newTab
			m.ribbon.SetItems(items)
			return
		}
	}
}

// AddLeftTab adds a left-side tab: a SideBar rail built from leftMiniWidgets
// split against rightContent, filed under name (and icon when non-nil — the
// tab then shows icon AND text). Rail visibility follows the panel set: an
// empty rail starts hidden, the first Sidebar.AddWidget shows it and removing
// the last panel hides it again.
//
// Returns the LeftTab handle — the ONLY way to reach the rail, the divider
// (Split.SetOffset, defaults 0.5) and the tab afterwards. Panics on a nil
// rightContent; nil panels inside leftMiniWidgets are skipped by the SideBar.
// UI goroutine only. The MiniWidgets and rightContent stay caller-owned:
// detach panels via handle.Sidebar.RemoveWidget before disposing them.
func (m *MainWindow) AddLeftTab(name string, icon fyne.Resource, leftMiniWidgets []*MiniWidget, rightContent fyne.CanvasObject) *LeftTab {
	if rightContent == nil {
		panic("wesktop: AddLeftTab requires non-nil content")
	}

	leftSidebar := NewSideBar(leftMiniWidgets...)

	// Create main horizontal layout
	mainLayout := container.NewHSplit(
		leftSidebar,
		rightContent,
	)

	var tab *container.TabItem
	if icon == nil {
		tab = container.NewTabItem(name, mainLayout)
	} else {
		tab = container.NewTabItemWithIcon(name, icon, mainLayout)
	}
	m.leftTabs.Append(tab)

	return &LeftTab{TabItem: tab, Sidebar: leftSidebar, Split: mainLayout}
}

// SelectLeftTab makes the given left tab active (its content fills the
// content area). A tab not present is inert; panics on nil. UI goroutine only.
func (m *MainWindow) SelectLeftTab(tab *container.TabItem) {
	if tab == nil {
		panic("wesktop: SelectLeftTab requires a non-nil tab")
	}
	m.leftTabs.Select(tab)
}

// RemoveLeftTab removes a left tab (rail and content) from the shell. A nil
// tab is inert. The tab, its MiniWidgets and its content stay caller-owned —
// detach panels via the handle's Sidebar.RemoveWidget before disposing them.
// UI goroutine only.
func (m *MainWindow) RemoveLeftTab(tab *container.TabItem) {
	m.leftTabs.Remove(tab)
}

// SetStatus updates the status string. Safe from any goroutine (the binding
// marshals the label refresh through fyne.Do).
func (m *MainWindow) SetStatus(text string) {
	_ = m.StatusString.Set(text)
}

// SetMessage updates the message string. Safe from any goroutine (the
// binding marshals the label refresh through fyne.Do).
func (m *MainWindow) SetMessage(text string) {
	_ = m.MessageString.Set(text)
}

// SetProgress updates the progress fraction (the bar spans 0..1; values
// outside clamp at paint). Safe from any goroutine (the binding marshals the
// bar refresh through fyne.Do).
func (m *MainWindow) SetProgress(frac float64) {
	_ = m.ProgressFrac.Set(frac)
}

// ShowAndRun shows the window and runs the application. Call it instead of
// Window.ShowAndRun() — it is the same thing, kept for the shell idiom.
func (m *MainWindow) ShowAndRun() {
	m.Window.ShowAndRun()
}
