// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"
	"github.com/acs48/wesktop/dataconnector"
)

/*
Ribbon is a simplified ribbon-style toolbar widget that automatically structures
itself based on the hierarchy of an ActionItem2.

The Ribbon uses container.NewHScroll for overflow handling instead of complex
custom renderers, and embeds DataListenerBase for simplified lifecycle management.

# Architecture

The Ribbon follows a publisher-listener pattern:
  - It registers as a listener to the root ActionItem2
  - When NewDataAvailable() is called on the root, the Ribbon rebuilds its entire content
  - This ensures the UI always reflects the current state of the action hierarchy

# Layer Structure

The Ribbon renders ActionItem2 hierarchies with automatic layout decisions:

  - Layer 1: Top-level items rendered as MiniWidgets in a horizontal layout
  - Layer 2: Container items rendered as vertical subgroups within MiniWidgets
  - Layer 3: Horizontal layout of buttons/sub-groups (up to 'lines' items)
  - Layer 4: Vertical subgroup (up to 'cols' items) with popup for overflow
  - Layer 5+: Always rendered as popup menus

The 'lines' and 'cols' parameters control when items switch to popup menus:
  - If sub-actions exceed 'lines', use popup menu
  - If sub-actions exceed 'cols' at layer 4, use popup menu

# Usage

To create a Ribbon:

```go
// Create action hierarchy
rootItem := NewActionItem2("File", "File operations", false, false,

	[]fyne.Resource{theme.FileApplicationIcon()}, false, false, false, 0, nil, []*ActionItem2{
		NewActionItem2("New", "Create new", true, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(i int) {}, nil),
		NewActionItem2("Open", "Open file", true, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, func(i int) {}, nil),
	})

// Create ribbon
ribbon := NewRibbonFromActionItem(rootItem, 60, 20, 2, 2, nil, window)

// Add to UI
window.SetContent(container.NewBorder(ribbon, nil, nil, nil, mainContent))
```

# Dynamic Updates

  - Property changes (state, hidden, disabled): Automatically propagate via setter methods
  - Structural changes (add/remove actions): Call rootItem.NewDataAvailable() for full rebuild
  - When done: Call ribbon.Dispose() to release resources and stop listening
*/
type Ribbon struct {
	widget.BaseWidget

	dataconnector.DataListenerBase
	item     *ActionItem
	disposed atomic.Bool // set by Dispose; a disposed ribbon never rebuilds

	maxSize, headerSize float32
	lines, cols         int

	container *fyne.Container

	menus []*ActionableMenu // submenu trees built by buildContent, disposed on content teardown

	tabItem container.TabItem

	toolTipper binding.String
	window     fyne.Window
}

// NewRibbonFromActionItem creates a new Ribbon widget from an ActionItem2.
//
// Parameters:
//   - item: The root ActionItem2 containing all ribbon actions
//   - maxSize: Maximum height of the ribbon content area
//   - headerSize: Height of button headers
//   - lines: Maximum number of items before switching to popup menu (vertical threshold)
//   - cols: Maximum number of items before switching to popup menu (horizontal threshold)
//   - toolTipper: Optional binding.String for tooltips (nil for popup tooltips)
//   - w: The Fyne window for canvas access
//
// Returns a new Ribbon instance.
func NewRibbonFromActionItem(item *ActionItem, maxSize, headerSize float32, lines, cols int, toolTipper binding.String, w fyne.Window) *Ribbon {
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
		item.AddListener(rib)
		name = item.name
	} else {
		logutil.Debug("ribbon", "nil root ActionItem: ribbon starts empty and inert")
	}

	rib.buildContent()

	rib.tabItem = *container.NewTabItem(name, container.NewHScroll(rib.container))

	return rib
}

// CreateRenderer implements the fyne.Widget interface.
func (rib *Ribbon) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(rib.container)
}

// buildContent reconstructs the ribbon content from the current ActionItem2 state.
// The previously built subtree is disposed first: Fyne v2.7 never disposes
// widgets on removal, and every rebuild would otherwise leave the old
// MiniWidget/FlexButton trees and their ActionableMenu submenus registered
// as listeners on the shared ActionItem forever.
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

// disposeContent disposes the live ribbon content subtree, disposes the
// submenu menu trees built with it (their menu items register as listeners on
// the shared ActionItems but the menus themselves live only in OnTapped
// closures, outside the container), and empties the content container.
func (rib *Ribbon) disposeContent() {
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

// NewDataReader implements the DataListener interface.
// Called when the publisher (ActionItem2) has new data available.
// Returns false if the listener should be removed (not listening anymore).
func (rib *Ribbon) NewDataReader() bool {
	if rib.item == nil {
		rib.StopListening()
		return false
	}
	if rib.disposed.Load() {
		logutil.Debug("ribbon", "notification received after Dispose — rebuild skipped")
		return false
	}

	rib.buildContent()
	rib.tabItem.Text = rib.item.name

	return rib.IsListening()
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
			sPopup := widget.NewPopUpMenu(sMenu, rib.window.Canvas())
			sPopup.ShowAtRelativePosition(fyne.NewPos(0, nb.Size().Height), nb)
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
		height := rib.maxSize/float32(len(item.subActions)) - theme.Padding()*float32(len(item.subActions)-1)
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
			sPopup := widget.NewPopUpMenu(sMenu, rib.window.Canvas())
			sPopup.ShowAtRelativePosition(fyne.NewPos(nb.Size().Width, 0.), nb)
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
			sPopup := widget.NewPopUpMenu(sMenu, rib.window.Canvas())
			sPopup.ShowAtRelativePosition(fyne.NewPos(nb.Size().Width, 0.), nb)
		}
		return nb
	}
}

// Dispose releases resources and stops listening for updates.
// It disposes the live content subtree and its submenu menus; call it when
// the ribbon is no longer needed to prevent listener and tooltip-countdown
// leaks. It is safe to call multiple times, and a disposed Ribbon never
// rebuilds again even if the shared item publishes further updates. Like all
// Fyne UI mutations it must run on the UI goroutine, with no ActionItem
// notification (and thus no Ribbon rebuild) able to run concurrently: there
// is no lock between the disposed check in NewDataReader and the teardown
// here.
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

func (rib *Ribbon) GetTabItem() *container.TabItem {
	return &rib.tabItem
}
