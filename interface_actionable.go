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

// Actionable is an interface for objects that provide actions and a Fyne canvas.
// Implementations of this interface can be used with BuildTabItemRibbon2 and other
// ribbon-related functions.
//
// Example:
//
//	type MyManager struct {
//	    window fyne.Window
//	    rootAction *ActionItem2
//	}
//
//	func (m *MyManager) GetActions() *ActionItem2 {
//	    return m.rootAction
//	}
//
//	func (m *MyManager) GetCanvas() fyne.Canvas {
//	    return m.window.Canvas()
//	}
type Actionable interface {
	GetActions() *ActionItem
	GetCanvas() fyne.Canvas
}

/*
ActionItem is an enhanced version of ActionItem that embeds DataPublisherBase.
This allows it to notify all registered listeners when its data changes.

The embedded DataPublisherBase provides:
  - listeners []DataListener - slice of registered listeners
  - NewDataAvailable() - notifies all listeners and cleans up dead ones

# Usage

To create and use an ActionItem:

  - Call AddListener(listener DataListener) to register a listener
  - Call NewDataAvailable() to notify all listeners after modifying the ActionItem

# Important: Refresh Behavior

The ActionItem uses a publisher-listener pattern for reactive UI updates:

 1. AUTO-REFRESH: Changes to simple properties (state, hidden, disabled, minimized)
    automatically propagate to all listeners through the NewDataAvailable() call
    made by setter methods (SetState, Hide, Disable, Minimize).

 2. MANUAL REFRESH REQUIRED: When you change the STRUCTURE of actions (adding/removing
    sub-actions), you MUST manually call NewDataAvailable() on the ROOT item to trigger
    a full rebuild of the ribbon/menu. This is because structural changes require
    recreating the UI elements.

    Example:
    ```go
    // Adding a new sub-action
    rootItem.AppendActions newItem)
    rootItem.NewDataAvailable()  // REQUIRED - triggers full ribbon rebuild

    // Changing a state property
    item.SetState(2)  // Auto-refreshes - no need to call NewDataAvailable()
    ```

 3. HIERARCHICAL PROPAGATION: When NewDataAvailable() is called on a parent item,
    all listeners (including nested ActionableMenuItem2 objects) are notified and
    will refresh themselves by calling NewDataReader().

# Layer Structure

ActionItem supports a hierarchical structure with automatic UI rendering:

  - Layer 1: Root level (ribbon tabs, full ribbon)
  - Layer 2: MiniWidgets within ribbon
  - Layer 3: Horizontal layout of buttons/sub-groups
  - Layer 4: Vertical subgroup (up to max elements)
  - Layer 5: Horizontal subgroup
  - Layer 6+: Popup menus

The isContainer flag can force an item to always render as a container with a popup menu.
*/
type ActionItem struct {
	dataconnector.DataPublisherBase // Embed for publishing changes to listeners

	// Core fields
	name        string          // Display name
	description string          // Description (optional)
	showName    bool            // Whether to show the name
	isContainer bool            // If true, always render as container with popup menu
	resources   []fyne.Resource // Icons for the item
	triggered   func(int)       // Callback when item is activated
	subActions  []*ActionItem   // Child actions
	minimized   bool            // Minimized state
	disabled    bool            // Disabled state
	hidden      bool            // Hidden state
	state       int             // State value (for stateful items like toggles)
}

// NewActionItem creates a new ActionItem2 instance.
//
// Parameters:
//   - name: Display name for the action
//   - description: Description text (optional)
//   - showName: Whether to display the name in UI
//   - isContainer: If true, always render as container with popup menu
//   - resources: Slice of icons (use different resources for different states)
//   - disabled: Initial disabled state
//   - hidden: Initial hidden state
//   - minimized: Initial minimized state
//   - state: Initial state value
//   - triggered: Callback function when action is triggered
//   - subActions: Child actions (nil for leaf actions)
//
// Returns a new ActionItem2 instance.
func NewActionItem(name, description string, showName, isContainer bool, resources []fyne.Resource, disabled bool, hidden bool, minimized bool, state int, triggered func(int), subActions []*ActionItem) *ActionItem {
	ai := &ActionItem{
		name:        name,
		description: description,
		showName:    showName,
		isContainer: isContainer,
		resources:   resources,
		triggered:   triggered,
		subActions:  subActions,
		minimized:   minimized,
		disabled:    disabled,
		hidden:      hidden,
		state:       state,
	}

	return ai
}

// SetName sets the name and notifies listeners.
func (ai *ActionItem) SetName(name string) {
	ai.name = name
	ai.NewDataAvaliable()
}

// GetName returns the name.
func (ai *ActionItem) GetName() string {
	return ai.name
}

// SetDescription sets the description and notifies listeners.
func (ai *ActionItem) SetDescription(desc string) {
	ai.description = desc
	ai.NewDataAvaliable()
}

// GetDescription returns the description.
func (ai *ActionItem) GetDescription() string {
	return ai.description
}

// Hide sets the hidden state and notifies listeners.
func (ai *ActionItem) Hide(hidden bool) {
	ai.hidden = hidden
	ai.NewDataAvaliable()
}

// IsHidden returns the hidden state.
func (ai *ActionItem) IsHidden() bool {
	return ai.hidden
}

// Disable sets the disabled state and notifies listeners.
func (ai *ActionItem) Disable(disabled bool) {
	ai.disabled = disabled
	ai.NewDataAvaliable()
}

// IsDisabled returns the disabled state.
func (ai *ActionItem) IsDisabled() bool {
	return ai.disabled
}

// Minimize sets the minimized state and notifies listeners.
func (ai *ActionItem) Minimize(minimized bool) {
	ai.minimized = minimized
	ai.NewDataAvaliable()
}

// IsMinimized returns the minimized state.
func (ai *ActionItem) IsMinimized() bool {
	return ai.minimized
}

// SetState sets the state and notifies listeners.
// The state is typically used to select which icon/resource to display.
func (ai *ActionItem) SetState(state int) {
	ai.state = state
	ai.NewDataAvaliable()
}

// GetState returns the current state.
func (ai *ActionItem) GetState() int {
	return ai.state
}

// SetTriggered sets the triggered callback function.
// Note: This does not trigger a refresh as callbacks don't affect display.
func (ai *ActionItem) SetTriggered(triggered func(int)) {
	ai.triggered = triggered
}

// SetActions sets the sub-actions and notifies listeners.
// Call this when you need to change the structure of child actions.
func (ai *ActionItem) SetActions(subActions ...*ActionItem) {
	ai.subActions = subActions
	ai.NewDataAvaliable()
}

// AppendActions appends sub-actions to the ActionItem2 and notifies listeners.
// IMPORTANT: After modifying the structure, the root item's NewDataAvailable()
// should be called to trigger a full ribbon/menu rebuild.
func (ai *ActionItem) AppendActions(subActions ...*ActionItem) {
	ai.subActions = append(ai.subActions, subActions...)
	ai.NewDataAvaliable()
}
