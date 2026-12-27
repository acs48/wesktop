// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"

	"github.com/acs48/wesktop/dataconnector"
)

// ListableSearchable is the data-model contract behind a
// ListableSearchableWidget: the model owns the list data, the search
// filtering and the selection; the widget renders them and routes user
// interaction back into the model.
//
// # Publish protocol (required)
//
// The interface embeds dataconnector.DataPublisher: the model MUST call
// NewDataAvaliable() whenever anything the widget displays changes â€” item
// content, the number of items (including the result of StartSearch or
// ClearSearch) and selection changes made model-side. The widget re-reads
// the model on every publish and does nothing between publishes, so a
// mutation without a publish is invisible. Publishing is SAFE FROM ANY
// GOROUTINE: the widget marshals its own update through fyne.Do and
// coalesces bursts (see ListableSearchableWidget.NewDataReader).
//
// # List rendering pattern
//
// ListLen, CreateListItem and UpdateListItem are the standard Fyne List
// callbacks: CreateListItem builds an empty TEMPLATE (it needs no data â€”
// only the CanvasObject constructors) once per recycled visible slot, and
// UpdateListItem writes row i's actual data into a template. The model owns
// the item objects the widget thereby creates; the widget never disposes
// them (see ListableSearchableWidget.Dispose).
//
// # Selection
//
// GetSelected returns the index of the selected row, or -1 when nothing is
// selected. Ids out of the current range â€” typically a stale selection past
// a narrowed search result â€” are tolerated: the widget renders the list as
// unselected and restores the id once it is back in range. OnSelectedItem
// fires when the USER selects a row; the widget never re-fires it to echo a
// model-side selection change â€” the model pushes its selection through the
// publish, the widget only displays it.
//
// # Optional actions menu and canvas
//
// GetListableSearchableActions may return the *ActionItem ROOT of the
// actions shown in the moreButton popup menu, or nil for no menu. The root
// returned at construction is bound for the widget's lifetime: the widget
// tracks SetActions/AppendActions on it (the menu rebuilds on structural
// publishes), but replacing the ROOT item itself is not tracked â€” return a
// stable root, or build a new widget. GetCanvas is queried at popup-open
// time (the canvas may change after construction); returning nil suppresses
// the popup with a one-time warning.
type ListableSearchable interface {
	dataconnector.DataPublisher

	// ListLen returns the number of items currently visible (after any
	// active search filter).
	ListLen() int
	// CreateListItem builds an empty list-item template â€” no data needed,
	// just the CanvasObject constructors for UpdateListItem to fill.
	CreateListItem() fyne.CanvasObject
	// UpdateListItem writes the data of row i into a template built by
	// CreateListItem.
	UpdateListItem(int, fyne.CanvasObject)

	// GetSelected returns the selected row index, or -1 when nothing is
	// selected. A stale id outside the current ListLen reads as unselected.
	GetSelected() int
	// OnSelectedItem is invoked when the user selects row i.
	OnSelectedItem(int)

	// GetListableSearchableActions returns the actions tree for the
	// moreButton popup, or nil for no popup. The root must be stable for
	// the widget's lifetime (its CHILDREN may change via
	// SetActions/AppendActions â€” the widget tracks that).
	GetListableSearchableActions() *ActionItem
	// GetCanvas returns the canvas the moreButton popup opens on; it is
	// queried at tap time and may change after construction.
	GetCanvas() fyne.Canvas
	// ClearSearch restores the unfiltered list. Must update the model and
	// publish.
	ClearSearch()
	// StartSearch filters the list by query. Must update the model and
	// publish.
	StartSearch(string)
}

// ListableSearchableWidget is a Fyne widget that renders any
// ListableSearchable model as a search bar (Search and Clear buttons, plus
// an optional moreButton actions menu) above a selectable list.
//
// Use NewListableSearchableWidget to build one. The widget stays in sync by
// listening to the model: every model publish refreshes the list and â€” only
// when it actually changed â€” the selection.
//
// # Threading
//
// Model publishes are safe from ANY goroutine (the whole point of binding a
// DataPublisher): NewDataReader keeps only the liveness answer synchronous
// and marshals the entire apply through fyne.Do with applyPending
// coalescing, so a burst settles into a single refresh (the
// FlexButton/MiniWidget P0-6, Ribbon R1 pattern). Like every Fyne widget,
// everything else (Dispose included) must run on the UI goroutine.
//
// # Ownership
//
// The model owns its data and the list-item objects its CreateListItem
// templates produce. The widget owns its menu generation and the single
// moreButton popup it tracks: call Dispose() when the widget is detached
// for good â€” it stops listening (on the model AND on the actions root),
// disposes the ActionableMenu that listens on the shared ActionItems, and
// hides any open popup. A disposed widget never applies again even if the
// model keeps publishing.
//
// # Popups
//
// The moreButton opens one widget.PopUpMenu per tap on the canvas returned
// by GetCanvas(); the widget tracks it (the Ribbon livePopup pattern): the
// next show, a structural actions change and Dispose all hide the tracked
// popup before replacing or releasing its menu generation.
type ListableSearchableWidget struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	list ListableSearchable

	disposed     atomic.Bool // set by Dispose; a disposed widget never applies
	applyPending atomic.Bool // coalesces queued applies; see NewDataReader

	// moreButton menu state â€” UI-goroutine-only (constructor, tap dispatch
	// and the marshalled watcher apply share it):
	moreActions    *ActionItem     // stable actions root captured at construction
	moreMenu       *ActionableMenu // current menu generation (nil: no actions)
	menuWatcher    *lswMenuWatcher // structural-change watcher bound to moreActions
	livePopup      *widget.PopUpMenu
	warnedNoCanvas atomic.Bool // warn-once guard for a nil GetCanvas()

	// appliedSel is the selection CURRENTLY displayed on listView and gates
	// the selection sync (LS2: re-selecting every publish re-fires
	// OnSelectedItem through List.Select). -1: none. selectionSyncing
	// suppresses the OnSelected echo while syncSelection drives the List.
	// UI-goroutine-only (OnSelected forwarder, syncSelection).
	appliedSel       int
	selectionSyncing bool

	mainContainer *fyne.Container
	searchEdit    *widget.Entry
	moreButton    *widget.Button
	searchButton  *widget.Button
	clearButton   *widget.Button
	listView      *widget.List
}

// NewListableSearchableWidget builds the widget around iList. A nil iList
// yields an empty, fully inert widget (no-panic contract, the nil-tail
// parity of the other wesktop widgets).
//
// The listener registrations (on the model and on the actions root) happen
// at the END of the build, so a publish concurrent with construction can
// never interleave an apply with the widget assembly (P0-6), and the
// constructor syncs directly at the end â€” model data and selection present
// at construction are visible immediately, without waiting for a publish.
func NewListableSearchableWidget(iList ListableSearchable) *ListableSearchableWidget {
	t := &ListableSearchableWidget{appliedSel: -1}
	t.ExtendBaseWidget(t)

	t.searchEdit = widget.NewEntry()
	t.searchEdit.SetPlaceHolder("Search")

	t.listView = widget.NewList(
		func() int {
			if t.list == nil {
				return 0
			}
			return t.list.ListLen()
		},
		func() fyne.CanvasObject {
			if t.list == nil {
				return container.NewWithoutLayout()
			}
			return t.list.CreateListItem()
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if t.list == nil {
				return
			}
			t.list.UpdateListItem(i, o)
		},
	)

	t.listView.OnSelected = func(id widget.ListItemID) {
		if t.selectionSyncing {
			return // programmatic sync never echoes into the model (LS2)
		}
		t.appliedSel = id
		if t.list != nil {
			t.list.OnSelectedItem(id)
		}
	}

	t.moreButton = widget.NewButtonWithIcon("", theme.MoreVerticalIcon(), func() {
		t.showSubmenu()
	})
	t.moreButton.Hide()

	t.searchButton = widget.NewButtonWithIcon("", theme.SearchIcon(), func() {
		// StartSearch must update the model and publish (interface
		// contract) â€” the publish drives the refresh.
		if t.list != nil {
			t.list.StartSearch(t.searchEdit.Text)
		}
	})

	t.clearButton = widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		t.searchEdit.SetText("")
		if t.list != nil {
			t.list.ClearSearch()
		}
	})

	toolBrContainer := container.New(&ExpandingFirstUnpaddedHBox{})
	toolBrContainer.Add(t.searchEdit)
	toolBrContainer.Add(t.moreButton)
	toolBrContainer.Add(t.searchButton)
	toolBrContainer.Add(t.clearButton)

	t.mainContainer = container.New(&ExpandingLastUnpaddedVBox{})
	t.mainContainer.Add(toolBrContainer)
	t.mainContainer.Add(t.listView)

	if iList != nil {
		t.list = iList
		if mActionItem := iList.GetListableSearchableActions(); mActionItem != nil {
			t.moreActions = mActionItem
			t.rebuildMoreMenu()
			t.moreButton.Show()
			t.menuWatcher = &lswMenuWatcher{widget: t, item: mActionItem, lastRev: mActionItem.StructuralRevision()}
		}
	}

	if iList != nil {
		iList.AddListener(t)
		if t.menuWatcher != nil {
			t.moreActions.AddListener(t.menuWatcher)
		}
	}

	t.Refresh() // direct constructor sync (P0-6 parity): built data is complete without a publish
	return t
}

// CreateRenderer implements the fyne.Widget interface.
func (t *ListableSearchableWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mainContainer)
}

// NewDataReader implements the dataconnector.DataListener interface. It runs
// on WHATEVER goroutine published NewDataAvaliable() (the model may publish
// from a worker), so the apply is marshalled through fyne.Do â€” never
// DoAndWait, see the dataconnector package contract. The liveness answer
// stays synchronous for the publisher's dead-listener sweep, and the queued
// closure re-checks disposal, so an apply enqueued before Dispose is inert
// (the P0-6/R1/F6 pattern). Rapid publishes COALESCE (applyPending, Swap
// before Do, cleared at the TOP of the closure): a burst settles into one
// refresh.
func (t *ListableSearchableWidget) NewDataReader() bool {
	if t == nil {
		return false
	}
	if !t.IsListening() {
		return false
	}
	if t.disposed.Load() {
		logutil.Debug("listablesearchable", "notification received after Dispose â€” apply skipped")
		return false
	}
	if !t.applyPending.Swap(true) {
		fyne.Do(t.applyPublish)
	}
	return t.IsListening()
}

// applyPublish is the coalesced UI-goroutine half of a model publish.
func (t *ListableSearchableWidget) applyPublish() {
	t.applyPending.Store(false) // clear at TOP: anything landing after this re-enqueues
	if t.disposed.Load() || !t.IsListening() {
		return
	}
	t.Refresh()
}

// Refresh repaints the widget and syncs the selection from the model.
// Besides repainting the renderer (BaseWidget) it refreshes its own content
// container and itself: Fyne v2.7.4 containers repaint NOTHING upward, so
// the pair forces ancestor reflow after content changes (the Ribbon R7
// lesson; detached-safe no-ops). It never touches the model beyond
// GetSelected/ListLen â€” refresh must be side-effect-free.
func (t *ListableSearchableWidget) Refresh() {
	if t.disposed.Load() {
		return
	}
	t.syncSelection()
	t.BaseWidget.Refresh()
	canvas.Refresh(t.mainContainer)
	canvas.Refresh(t)
}

// syncSelection gates the selection sync on a REAL change (LS2): fyne
// v2.7.4 List.Select fires OnSelected whenever the id differs from the
// current one, so the old unconditional UnselectAll+Select re-fired the
// model's OnSelectedItem on EVERY publish (and theme repaint). The model's
// id is first normalized â€” out-of-range (a stale selection past a narrowed
// search filter) reads as unselected and is restored when back in range â€”
// and the programmatic Select runs with selectionSyncing set so the
// OnSelected forwarder swallows it instead of echoing into the model.
func (t *ListableSearchableWidget) syncSelection() {
	want := -1
	if t.list != nil {
		if id := t.list.GetSelected(); id >= 0 && id < t.list.ListLen() {
			want = id
		}
	}
	if want == t.appliedSel {
		return
	}
	t.appliedSel = want
	t.selectionSyncing = true
	t.listView.UnselectAll()
	if want >= 0 {
		t.listView.Select(want)
	}
	t.selectionSyncing = false
}

// rebuildMoreMenu disposes the current menu generation and builds a fresh
// ActionableMenu over the actions root's CURRENT children. A structural
// rebuild replaces the *fyne.MenuItem pointers of the whole generation, so
// any popup still showing the outgoing menu is hidden first (the Ribbon R2/
// R12 lesson: a rebuild never leaves a live popup over a disposed menu).
// UI-goroutine-only (constructor, and the watcher's apply behind fyne.Do).
func (t *ListableSearchableWidget) rebuildMoreMenu() {
	if t.moreMenu != nil {
		t.moreMenu.Dispose()
	}
	if t.livePopup != nil {
		t.livePopup.Hide()
		t.livePopup = nil
	}
	t.moreMenu = NewActionableMenu2(t.moreActions.subActions...)
	logutil.Debug("listablesearchable", "more-menu rebuilt: %d top-level action(s)", len(t.moreActions.subActions))
}

// showSubmenu opens the moreButton popup on the model's CURRENT canvas
// (queried at tap time â€” it may change after construction), replacing the
// popup the widget still tracks so taps never stack overlays. A nil canvas
// with actions present is a model contract violation: logged once, the tap
// is an inert no-op (never panic inside a tap handler). UI-goroutine-only.
func (t *ListableSearchableWidget) showSubmenu() {
	if t.disposed.Load() || t.moreMenu == nil || t.list == nil {
		return
	}
	c := t.list.GetCanvas()
	if c == nil {
		if !t.warnedNoCanvas.Swap(true) {
			logutil.Warn("listablesearchable", "GetListableSearchableActions is set but GetCanvas() returned nil â€” moreButton popup suppressed (warned once)")
		}
		return
	}
	if t.livePopup != nil {
		t.livePopup.Hide()
	}
	p := widget.NewPopUpMenu(t.moreMenu.Menu, c)
	t.livePopup = p
	dismiss := p.OnDismiss // set by NewPopUpMenu â€” hides the popup
	p.OnDismiss = func() {
		if t.livePopup == p {
			t.livePopup = nil
		}
		if dismiss != nil {
			dismiss()
		}
	}
	p.ShowAtRelativePosition(fyne.NewPos(t.moreButton.Size().Width, 0), t.moreButton)
}

// Dispose releases the widget's resources and stops it listening â€” on the
// model AND on the actions root â€” and disposes the ActionableMenu whose
// items stay registered on the shared ActionItems otherwise for the app
// lifetime (the L1 leak this arc closes). It hides any open popup before
// releasing the menu behind it. Safe to call multiple times (atomic CAS);
// a disposed widget never applies again, even if the model keeps publishing:
// publishes answer dead synchronously and an apply already queued when
// Dispose runs is inert â€” the guards inside applyPublish re-check on the UI
// goroutine, and Dispose itself must run on the UI goroutine (or otherwise
// be serialized with publishes, the Ribbon/ActionableMenu Dispose contract),
// so the two cannot interleave.
//
// The model keeps its own data and the list-item objects; Dispose does not
// touch them.
func (t *ListableSearchableWidget) Dispose() {
	if !t.disposed.CompareAndSwap(false, true) {
		return
	}
	logutil.Debug("listablesearchable", "widget disposed: listeners stopped, menu released")
	t.StopListening()
	if t.menuWatcher != nil {
		t.menuWatcher.StopListening()
	}
	if t.livePopup != nil {
		t.livePopup.Hide()
		t.livePopup = nil
	}
	if t.moreMenu != nil {
		t.moreMenu.Dispose()
		t.moreMenu = nil
	}
}

// lswMenuWatcher tracks the STRUCTURAL revision of the actions root item so
// top-level SetActions/AppendActions rebuild the moreButton menu (LS5): the
// ActionableMenu listens on the CHILDREN it wraps, but the ROOT they hang
// off is not part of that bound tree, so a root-level structural publish
// would otherwise stay invisible forever. Property-only publishes on the
// root need no work â€” the unnamed menu2 wrapper renders no root chrome, and
// the bound children carry their own property publishes. The same
// coalescing pattern as every other wesktop listener (M4/R1).
type lswMenuWatcher struct {
	dataconnector.DataListenerBase

	widget  *ListableSearchableWidget
	item    *ActionItem
	lastRev uint64
	pending atomic.Bool
}

func (w *lswMenuWatcher) NewDataReader() bool {
	if !w.IsListening() || w.widget.disposed.Load() {
		return false
	}
	if !w.pending.Swap(true) {
		fyne.Do(w.apply)
	}
	return w.IsListening()
}

func (w *lswMenuWatcher) apply() {
	w.pending.Store(false) // clear at TOP: anything landing after this re-enqueues
	if !w.IsListening() || w.widget.disposed.Load() {
		return
	}
	rev := w.item.StructuralRevision()
	if rev == w.lastRev {
		return // property-only root publish: nothing the menu renders changed
	}
	w.lastRev = rev
	w.widget.rebuildMoreMenu()
}
