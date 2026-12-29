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

// Actionable is the small interface binding an object to an ActionItem tree
// and a canvas: GetActions returns the tree root, GetCanvas the canvas for
// popups/tooltips. It lets caller code expose a managed action surface
// generically; inside wesktop the (not-yet-wired, P2-2) RibbonTabConfig.Menu
// field is its declared consumer slot.
//
// Example:
//
//	type MyManager struct {
//	    window fyne.Window
//	    rootAction *ActionItem
//	}
//
//	func (m *MyManager) GetActions() *ActionItem {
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
ActionItem is the tree node of the action model: a name, description, per-state
resources (icons), flag bits (showName/isContainer/disabled/hidden/minimized),
a state index, a triggered callback and a child list. It embeds
DataPublisherBase, so every setter notifies registered listeners (widgets and
menus) and dead listeners are swept automatically.

# Usage

Create with NewActionItem (or build the tree bottom-up and hand it to a
Ribbon / ActionableMenu / FlexButton / MiniWidget — every bound listener
updates itself on any publish).

  - Call AddListener(listener DataListener) to register a listener
  - Call NewDataAvaliable() (legacy spelling) to notify after raw field writes

# Refresh protocol

 1. AUTO-REFRESH: the setters (SetName, SetDescription, SetState, Hide,
    Disable, Minimize, SetActions, AppendActions) publish on the item
    themselves — no manual notify needed for any of them.
 2. WHO SEES WHAT: a publish reaches the listeners REGISTERED ON THAT ITEM.
    There is no parent link and no bubbling (deliberate: callbacks-without-
    locks, no cycle risk) — the caller owns any root re-publish a
    render-roots-once consumer needs. The Ribbon listens to the ROOT only, so
    after SetActions/AppendActions on any item, call rootItem.NewDataAvaliable()
    too for the full ribbon rebuild. The ActionableMenu registers itself on
    EVERY item of its bound subtree, so a publish anywhere inside reaches it
    directly (the root re-publish is harmless there).
 3. PROPERTY vs STRUCTURE: structural writes bump the item's structural
    revision (SetActions/AppendActions only) before publishing; consumers
    compare the tree-wide SubtreeRevision across a publish to tell a
    structural change from a property-only one (see StructuralRevision).

# Contract notes

  - Tree shape: the structure MUST be an acyclic tree. AppendActions/
    SetActions accept an ancestor or the item itself without a guard — a cycle
    recurses to a stack overflow (builder or consumer walk). Shared SUBTREES
    (the same node under two parents) are legal and useful; cycles are misuse.
  - State domain (A5): state must satisfy 0 <= state < len(resources) (the
    icon index). ActionItem does not enforce it; consumers must guard before
    indexing — the menu path keeps the previous icon on an out-of-range state
    instead of panicking (M6), and FlexButton/Ribbon degrade per their own
    documented behavior.
  - Threading: publishes never call callbacks off the publisher's goroutine
    and never touch Fyne objects off the UI goroutine — consumers marshal their
    Fyne work through fyne.Do (the deliberate no-locks-in-publisher design:
    the registry locks, callbacks never run under a lock). The FIELDS are not
    synchronized: mutate the tree from one thread (or own a lock). Worker
    publishers note: coalescing means only the publish that ENQUEUED an apply
    carries the happens-before edge to it — a continuous worker stream that
    needs strict finality should wrap mutate+publish in one fyne.Do, or hold
    its lock across mutate+publish; a single worker publish at a quiet moment
    is the simple supported shape.
  - Root-level flags (A7): on a tree root, hidden/disabled/minimized do not
    act on the rendering CHROME — the Ribbon reads only the root's name for
    its tab title, and a menu's wrapper item is never rendered itself. Widgets
    still honor flags on the items they are bound to; root flags are app
    state, not rendered state.
  - isContainer + triggered together: submenu-open REPLACES activation
    everywhere — the Ribbon checks isContainer before the trigger, and Fyne's
    menu items open the submenu instead of firing Action (the callback stays
    reachable only where no submenu opens).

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

// NewActionItem creates a new ActionItem instance.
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
// Returns a new ActionItem instance.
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
// The state is the icon index into resources: the domain is
// 0 <= state < len(resources). ActionItem does NOT enforce it; bound
// consumers are responsible for guarding — the menu path keeps the previous
// icon on an out-of-range state (M6), FlexButton/Ribbon degrade per their own
// documented behavior rather than crashing. GetState still reports the raw
// value.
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
// Call this when you need to change the structure of child actions. It
// publishes on this item (its own listeners — including any menu listening
// across the subtree — update automatically); the Ribbon renders from the
// root, so also call rootItem.NewDataAvaliable() for its full rebuild.
// Replacing with zero args yields a nil child list (the Ribbon's "root itself
// as one group" shape); an explicitly non-nil empty list renders nothing.
//
// This is a STRUCTURAL write: it bumps the item's structural revision (see
// StructuralRevision) before publishing, so renderers can tell it apart from a
// property-only publish. The bump counts the write, not its content — calling
// SetActions with the same children still advances the revision.
//
// The new children must not be this item or one of its ancestors — the tree
// must stay acyclic (no guard; a cycle overflows the builder/consumer walk).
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

// AppendActions appends sub-actions and notifies listeners (auto-publish —
// no manual NewDataAvaliable() needed for this item's own listeners). A
// render-roots-once consumer bound to a higher root — the Ribbon — additionally
// wants rootItem.NewDataAvaliable() so its full rebuild fires.
//
// Like SetActions this is a STRUCTURAL write: it bumps the item's structural
// revision (see StructuralRevision) before publishing. AppendActions never
// removes children, so a plain bump is enough to keep the tree-wide
// SubtreeRevision strictly increasing (nothing leaves the tree to cancel it).
//
// The appended items must not be this item or one of its ancestors — the tree
// must stay acyclic (no guard; a cycle overflows the builder/consumer walk).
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
