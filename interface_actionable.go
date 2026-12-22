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

	// structRev counts STRUCTURAL writes to this item's own sub-action list and
	// is bumped by SetActions and AppendActions BEFORE they publish, so any
	// listener can tell a structural publish from a property-only one by
	// comparing the tree-wide SubtreeRevision across a publish. It counts
	// WRITES, not content: a same-content SetActions rewrite still bumps. The
	// property setters (SetName, SetDescription, SetState, Hide, Disable,
	// Minimize) never touch it. AppendActions bumps by one; SetActions (the only
	// removal path — subActions is unexported) folds the outgoing children's
	// subtree revisions into the bump, which keeps the tree-wide SubtreeRevision
	// STRICTLY INCREASING on every structural write and prevents a removal from
	// cancelling the bump and hiding a rebuild (see StructuralRevision).
	// Renderers use it to skip rebuilds on property-only root publishes (see
	// Ribbon.applyRebuild and the ActionableMenu reader). Zero on a freshly built
	// tree; overflow wrap is astronomically unlikely and harmless (consumers test
	// equality across a publish, and the value only ever grows between rebuilds).
	structRev uint64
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
//
// This is a STRUCTURAL write: it bumps the item's structural revision (see
// StructuralRevision) before publishing, so renderers can tell it apart from a
// property-only publish. The bump counts the write, not its content — calling
// SetActions with the same children still advances the revision.
//
// Because SetActions is the ONLY way a child can ever leave the tree (subActions
// is unexported; AppendActions only adds), it absorbs the outgoing children's
// recursive subtree revisions into this item's bump (see StructuralRevision).
// That keeps the tree-wide SubtreeRevision strictly INCREASING on every
// structural write, so a consumer comparing the sum across a publish can never
// see it return to a previously cached value — a removal that drops children
// carrying prior revisions is always detected and rebuilt.
func (ai *ActionItem) SetActions(subActions ...*ActionItem) {
	// Sum the outgoing children's subtree revisions BEFORE replacing them.
	var outgoing uint64
	for _, c := range ai.subActions {
		if c != nil {
			outgoing += c.SubtreeRevision()
		}
	}
	ai.subActions = subActions
	ai.structRev += outgoing + 1
	ai.NewDataAvaliable()
}

// AppendActions appends sub-actions to the ActionItem2 and notifies listeners.
// IMPORTANT: After modifying the structure, the root item's NewDataAvailable()
// should be called to trigger a full ribbon/menu rebuild.
//
// Like SetActions this is a STRUCTURAL write: it bumps the item's structural
// revision (see StructuralRevision) before publishing. AppendActions never
// removes children, so a plain bump is enough to keep the tree-wide
// SubtreeRevision strictly increasing (nothing leaves the tree to cancel it).
func (ai *ActionItem) AppendActions(subActions ...*ActionItem) {
	ai.subActions = append(ai.subActions, subActions...)
	ai.structRev++
	ai.NewDataAvaliable()
}

// StructuralRevision returns this item's structural-revision counter.
//
// The counter is bumped by SetActions and AppendActions only — before their
// publish — and never by the property setters (SetName, SetDescription,
// SetState, Hide, Disable, Minimize). It counts WRITES, not content: a
// same-content SetActions rewrite still bumps it. A listener handed a publish
// can therefore distinguish a structural change from a property-only one by
// comparing the value before and after, without diffing the child pointers
// (which stay equal across a deep mutation, so they are not a usable signal).
//
// The counter is kept MONOTONIC across the tree: because SetActions is the only
// operation that removes children, it folds the outgoing children's subtree
// revisions into its own bump, so the tree-wide SubtreeRevision can only ever
// increase on a structural write and can never return to a previously observed
// value (a naive +1 would let a removal cancel the bump and hide the change).
//
// This is additive on the otherwise-frozen ActionItem API: it exposes an
// internal signal already in use by the Ribbon and ActionableMenu renderers to
// skip rebuilds on property-only root publishes. Read it on the goroutine that
// owns tree mutation (ActionItem fields are unguarded by design — see the
// threading contract).
func (ai *ActionItem) StructuralRevision() uint64 {
	return ai.structRev
}

// SubtreeRevision returns the sum of StructuralRevision over this item and
// every descendant in its sub-action tree.
//
// A render-roots-once consumer (the Ribbon listens to the root; the
// ActionableMenu wrapper listens across the whole bound subtree) compares this
// single number across a publish: unchanged means the publish was property-only
// anywhere in the tree and no structural rebuild is needed; changed means some
// SetActions/AppendActions touched some node, so the structure must be rebuilt.
// The sum is allocation-free (a plain tree walk). Shared subtrees are counted
// once per edge, which is fine — consumers only test equality across a single
// publish, and mutation of the tree must be serialized by the caller anyway.
//
// Domain note (A5): the item's state field must satisfy
// 0 <= state < len(resources); ActionItem itself does not enforce it, and
// consumers are responsible for clamping before indexing resources[state].
func (ai *ActionItem) SubtreeRevision() uint64 {
	sum := ai.structRev
	for _, sub := range ai.subActions {
		if sub != nil {
			sum += sub.SubtreeRevision()
		}
	}
	return sum
}
