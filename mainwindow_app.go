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

// MainWindow represents a generic main window with standard UI layout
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

	// User-provided callbacks
	onStatusChanged   func()
	onMessageChanged  func()
	onProgressChanged func()
}

// MainWindowConfig holds configuration for creating a main window
type MainWindowConfig struct {
	Title      string
	RibbonTabs []RibbonTabConfig // Top menu tabs (no content switching)
	LeftTabs   []LeftTabConfig   // Left side tabs with content
}

// RibbonTabConfig holds configuration for a ribbon tab (menu only)
type RibbonTabConfig struct {
	Name   string
	Menu   Actionable
	Width  float32
	Height float32
	Status binding.String
}

// LeftTabConfig holds configuration for a left-side tab with content
type LeftTabConfig struct {
	Name            string
	Icon            fyne.Resource // Optional icon
	LeftMiniWidgets []*MiniWidget
	RightContent    fyne.CanvasObject
}

// NewMainWindow creates a new generic main window with configuration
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

	// Create bot bar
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

// AddRibbonTab adds a ribbon tab to the top menu (doesn't affect content)
func (m *MainWindow) AddRibbonTab(tab *container.TabItem) {
	m.ribbon.Append(tab)
}

// RemoveRibbonTab removes a ribbon tab from the top menu.
func (m *MainWindow) RemoveRibbonTab(tab *container.TabItem) {
	m.ribbon.Remove(tab)
}

// ReplaceRibbonTab replaces an existing ribbon tab with a new one in the top menu.
func (m *MainWindow) ReplaceRibbonTab(oldTab, newTab *container.TabItem) {
	items := m.ribbon.Items
	for i, itm := range items {
		if itm == oldTab {
			items[i] = newTab
			break
		}
	}
	m.ribbon.SetItems(items)
}

// AddLeftTab adds a left-side tab with content
func (m *MainWindow) AddLeftTab(name string, icon fyne.Resource, leftMiniWidgets []*MiniWidget, rightContent fyne.CanvasObject) {
	leftSidebar := NewSideBar(leftMiniWidgets...)
	if len(leftMiniWidgets) == 0 {
		leftSidebar.Hide()
	}

	// Create main horizontal layout
	mainLayout := container.NewHSplit(
		leftSidebar,
		rightContent,
	)

	if icon == nil {
		tab := container.NewTabItem(name, mainLayout)
		m.leftTabs.Append(tab)
	} else {
		tab := container.NewTabItemWithIcon("", icon, mainLayout)
		m.leftTabs.Append(tab)
	}

}

// SetStatus updates the status string
func (m *MainWindow) SetStatus(text string) {
	_ = m.StatusString.Set(text)
}

// SetMessage updates the message string
func (m *MainWindow) SetMessage(text string) {
	_ = m.MessageString.Set(text)
}

// SetProgress updates the progress fraction
func (m *MainWindow) SetProgress(frac float64) {
	_ = m.ProgressFrac.Set(frac)
}

// FixedWidthLayout is a custom layout that constrains width while allowing height to expand
type FixedWidthLayout struct {
	width float32
}

// MinSize returns the fixed width and the tallest child's minimum height.
func (f *FixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}
	maxHeight := float32(0)
	for _, o := range objects {
		size := o.MinSize()
		if size.Height > maxHeight {
			maxHeight = size.Height
		}
	}
	return fyne.NewSize(f.width, maxHeight)
}

// Layout gives every child the fixed width (height capped at the container)
// and stacks them at the container origin.
func (f *FixedWidthLayout) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	for _, o := range objects {
		size := o.MinSize()
		size.Width = f.width
		if size.Height > containerSize.Height {
			size.Height = containerSize.Height
		}
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}

// ShowAndRun shows the window and runs the application
func (m *MainWindow) ShowAndRun() {
	m.Window.ShowAndRun()
}

// DataChanged refreshes the bottom status bar after a bound data change.
func (m *MainWindow) DataChanged() {
	m.botBar.Refresh()
}
