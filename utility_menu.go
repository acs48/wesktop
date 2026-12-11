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
ActionableMenuItem represents a menu item that is backed by an ActionItem2.
It implements the DataListener interface to receive updates from its associated
ActionItem2 and automatically refreshes when the action's state changes.

The ActionableMenuItem builds a fyne.MenuItem and can have child menu items
for nested ActionItem2 structures.

# Usage

ActionableMenuItem is typically created by NewActionableMenuItem2 or
NewActionableMenu2_1/NewActionableMenu2_2. You should not create them directly.

# Refresh Behavior

When NewDataReader() is called (by the publisher during NewDataAvailable()),
the menu item updates:
  - Label from action name
  - Disabled state from action disabled flag
  - Icon from action resources (based on current state)
  - Child menu items from sub-actions

For structural changes in sub-actions, NewDataReader() recursively calls
NewDataReader() on all children before collecting items, ensuring fresh data.
*/
type ActionableMenuItem struct {
	dataconnector.DataListenerBase

	mActionItem *ActionItem

	subActionableMenuItems []*ActionableMenuItem

	mItem *fyne.MenuItem
}

/*
NewActionableMenuItem creates a new ActionableMenuItem2 from an ActionItem2.

Parameters:
  - item: The ActionItem2 to wrap as a menu item
  - parentItem: Optional parent listener for propagation (typically nil)
  - rootItem: Optional root listener for propagation (typically nil)

Returns a new ActionableMenuItem2 that is registered as a listener to the item.

Note: The parentItem and rootItem parameters are kept for compatibility but
only the item itself is used as a listener in the current implementation.
*/
func NewActionableMenuItem(item *ActionItem, parentItem dataconnector.DataListener, rootItem dataconnector.DataListener) *ActionableMenuItem {
	ami := &ActionableMenuItem{
		mActionItem: item,
	}

	ami.mItem = fyne.NewMenuItem(item.name, nil)
	if len(ami.mActionItem.resources) > 0 {
		ami.mItem.Icon = ami.mActionItem.resources[0]
	}
	ami.mItem.Action = func() {
		if item.triggered != nil {
			ms := 0
			ms = item.GetState()
			item.triggered(ms)
		}
	}

	for _, o := range item.subActions {
		ami.subActionableMenuItems = append(ami.subActionableMenuItems, NewActionableMenuItem(o, ami, rootItem))
	}

	if len(ami.subActionableMenuItems) > 0 {
		ami.mItem.ChildMenu = fyne.NewMenu("")
		ami.mItem.ChildMenu.Items = []*fyne.MenuItem{}
	}

	item.AddListener(ami)
	item.AddListener(rootItem)

	ami.NewDataReader()

	return ami
}

// NewDataReader implements the DataListener interface.
// Updates the menu item from the current state of the associated ActionItem2.
// Returns false if the listener should be removed (not listening anymore).
func (ami *ActionableMenuItem) NewDataReader() bool {
	if !ami.IsListening() {
		return false
	}

	ami.mItem.Label = ami.mActionItem.name
	ami.mItem.Disabled = ami.mActionItem.disabled

	state := ami.mActionItem.state
	if len(ami.mActionItem.resources) > state {
		ami.mItem.Icon = ami.mActionItem.resources[state]
	}

	if ami.mItem.ChildMenu != nil {
		var newItems []*fyne.MenuItem
		for _, o := range ami.subActionableMenuItems {
			newItems = append(newItems, o.getItems()...)
		}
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
		if len(newItems) < cap(ami.mItem.ChildMenu.Items) {
			ami.mItem.ChildMenu.Items = ami.mItem.ChildMenu.Items[:len(newItems)]
			copy(ami.mItem.ChildMenu.Items, newItems)
			ami.mItem.ChildMenu.Refresh()
		}
	}
	return true
}

// getItems returns the menu items for this ActionableMenuItem2 and its children.
// Includes separator handling for nested structures.
func (ami *ActionableMenuItem) getItems() (items []*fyne.MenuItem) {
	item := ami.mActionItem

	hidden := item.hidden
	if hidden {
		return nil
	}

	hasMore := len(ami.subActionableMenuItems) > 0

	if !hasMore {
		items = append(items, ami.mItem)
		return
	}

	if item.isContainer {
		items = append(items, ami.mItem)
		return
	}

	items = append(items, fyne.NewMenuItemSeparator())
	for _, o := range ami.subActionableMenuItems {
		// Ensure sub-item is fresh before collecting
		o.NewDataReader()
		items = append(items, o.getItems()...)
	}

	return
}

// GetMenu returns the child menu if this item has children.
// Calls NewDataReader() to ensure the menu is up to date.
func (ami *ActionableMenuItem) GetMenu() *fyne.Menu {
	if ami.mItem.ChildMenu != nil {
		ami.NewDataReader()
		return ami.mItem.ChildMenu
	}
	return nil
}

// Dispose releases resources and stops listening for updates.
// Call this when the menu item is no longer needed to prevent memory leaks.
// This recursively disposes all child menu items.
func (ami *ActionableMenuItem) Dispose() {
	ami.StopListening()
	// Dispose all sub-items
	for _, o := range ami.subActionableMenuItems {
		o.Dispose()
	}
}
