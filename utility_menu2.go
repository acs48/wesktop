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

When NewDataReader() is called (by the publisher during NewDataAvailable()),
the menu updates all its items by calling getItems() on the root ActionableMenuItem2.
This recursively refreshes all child items, ensuring the menu reflects the current state.
*/
type ActionableMenu struct {
	dataconnector.DataListenerBase

	mActionItem *ActionItem

	mActionableMenuItem *ActionableMenuItem

	// Menu represents the actual fyne menu
	Menu *fyne.Menu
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

	am.NewDataReader()

	return am
}

// NewDataReader implements the DataListener interface.
// Updates the menu from the current state of the associated ActionItem2.
// Returns false if the listener should be removed (not listening anymore).
func (am *ActionableMenu) NewDataReader() bool {
	if !am.IsListening() {
		return false
	}

	// The menu title follows the wrapped item's name — but never clobber a
	// user-set Menu.Label with the unnamed NewActionableMenu2 wrapper:
	// Menu.Label IS the menu-bar title (fyne.Menu.Refresh rebuilds the bar
	// from it), so the unguarded copy blanked every bar title on the first
	// publish (M12).
	if name := am.mActionItem.name; name != "" {
		am.Menu.Label = name
	}

	if am.mActionableMenuItem != nil {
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
		am.Menu.Refresh()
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
