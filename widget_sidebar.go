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
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"
)

// sideBarHooks remembers a MiniWidget's own button callbacks and move-button
// visibility so AddWidget can chain through them and RemoveWidget can restore
// them. SideBar never invents caller behavior — while attached it only wraps
// the hooks and may override move-button visibility, and it unwraps both on
// detach so the widget returns to exactly the caller's wiring.
type sideBarHooks struct {
	onMinimize  func(bool)
	onMoveUp    func(*MiniWidget)
	onMoveDown  func(*MiniWidget)
	moveVisible bool // moveUpBtn visibility captured at attach (move buttons toggle together)
}

// SideBar is a Fyne compatible composite that stacks MiniWidget panels
// vertically as a collapsible sidebar (the left rail in MainWindow's
// AddLeftTab). Consecutive minimized panels collapse into one shared header
// strip; every expanded panel gets its own region separated from the next by a
// draggable vertical split, so the user can resize the region above a group of
// minimized headers.
//
// Data model: SideBar holds an ordered list of caller-owned MiniWidgets.
// Grouping derives entirely from each MiniWidget's current visible/minimized
// state at rebuild time — a panel that is hidden is skipped, consecutive
// minimized panels group together, and an expanded panel always closes its
// group. Rebuilding is driven by the widget callbacks SideBar installs:
// tapping a panel's minimize button reorders the tree, and the move-up/down
// buttons reorder the model and rebuild. A MODEL-driven change (a bound
// refresher minimizing or hiding a panel via publish) does NOT notify the
// SideBar, because MiniWidget only chains its OnMinimize button callback; call
// Rebuild after such a change to resync the tree.
//
// Split positions: user-dragged divider offsets persist across rebuilds, keyed
// by the expanded MiniWidget that terminates the region above each divider.
// Minimizing/restoring an unrelated panel keeps a divider where the user left
// it; a divider whose region-terminating panel disappears is dropped, and a
// newly created divider starts at Fyne's default (0.5).
//
// Move buttons: EnableMoveWidget is the sidebar-wide authority for the
// move-up/down button visibility while a panel is attached (it overrides the
// per-MiniWidget showMove choice). AddWidget also installs its own move/
// minimize wrappers — a caller's OnMinimize/OnMoveUp/OnMoveDown are preserved
// and fired first, then the sidebar acts; RemoveWidget restores them. A
// MiniWidget belongs to exactly one SideBar at a time, and it is caller-owned:
// SideBar never disposes a MiniWidget or its content. Detach (RemoveWidget)
// before disposing a panel for good.
//
// Threading: SideBar is UI-goroutine only. It registers no dataconnector
// listener of its own, and every method (AddWidget, RemoveWidget,
// EnableMoveWidget, Rebuild, Refresh, and the reorder callbacks) must run on
// the UI goroutine — the Fyne tree mutation and canvas invalidation are not
// safe from a publisher's goroutine. A bound MiniWidget marshals its own apply
// onto the UI goroutine, so drive model changes through the item and then call
// Rebuild from the UI goroutine.
//
// Visibility policy: the rail exists only to show panels — a SideBar starts
// hidden when built empty, AddWidget shows it when the model leaves empty, and
// RemoveWidget hides it again when the last panel detaches. An explicit
// caller Show/Hide holds until the next model change (a manually hidden rail
// re-shows itself with the next AddWidget — see the MainWindow left-tab
// contract).
type SideBar struct {
	widget.BaseWidget

	mContent *fyne.Container
	mObjects []*MiniWidget

	hooks map[*MiniWidget]sideBarHooks // per-widget originals; see sideBarHooks

	offsets            map[*MiniWidget]float64 // persisted divider offsets, keyed by region terminator
	curSplits          []*container.Split      // splits built by the latest rebuild (for the next offset capture)
	curKeys            []*MiniWidget           // region-terminator key for each split in curSplits
	moveWidgetDisabled bool
	fullRefresh        bool

	// rebuilds counts structural tree rebuilds; invalidations counts
	// canvas-invalidation requests routed through invalidate. Test seams (see
	// widget_sidebar_test.go) for the refresh contract — repaint effects are
	// not assertion-observable under the on-demand-paint test driver
	// (AGENTS.md repaint discipline).
	rebuilds      atomic.Int64
	invalidations atomic.Int64
}

// NewSideBar creates a sidebar pre-populated with widgets (they may be empty,
// added later with AddWidget — an empty sidebar starts hidden, see the
// visibility policy). The widgets stay caller-owned; see the SideBar
// type doc for the ownership and threading contract.
func NewSideBar(widgets ...*MiniWidget) *SideBar {
	sb := &SideBar{
		mContent: container.NewStack(),
		hooks:    make(map[*MiniWidget]sideBarHooks),
		offsets:  make(map[*MiniWidget]float64),
	}
	sb.ExtendBaseWidget(sb)
	sb.AddWidget(widgets...)
	if len(sb.mObjects) == 0 {
		sb.Hide() // the rail exists only to show panels (MW-arc policy)
	}
	return sb
}

// CreateRenderer implements fyne.Widget — the sidebar renders its content
// stack (the nested split tree built by the last rebuild).
func (sb *SideBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(sb.mContent)
}

// MinSize returns the layout-driven minimum size of the sidebar content.
func (sb *SideBar) MinSize() fyne.Size {
	return sb.mContent.MinSize()
}

// AddWidget appends MiniWidgets to the sidebar. nil entries are skipped and
// duplicates (a widget already in the model) are ignored, so re-adding is
// inert and cannot chain the callbacks twice. For each newly attached widget
// SideBar saves its OnMinimize/OnMoveUp/OnMoveDown, wraps them so the caller's
// callback fires first and the sidebar then reorders/rebuilds, and applies the
// current EnableMoveWidget visibility. When the model goes from empty to
// non-empty the rail shows itself (visibility follows the panel set — an
// explicit caller Hide holds only until the next model change). Triggers a
// structural rebuild. UI goroutine only.
func (sb *SideBar) AddWidget(widgets ...*MiniWidget) {
	added := false
	for _, o := range widgets {
		if o == nil {
			continue
		}
		if sb.contains(o) {
			logutil.Debug("sidebar", "duplicate widget %q ignored in AddWidget", o.headerLabel.GetText())
			continue
		}
		sb.hooks[o] = sideBarHooks{onMinimize: o.OnMinimize, onMoveUp: o.OnMoveUp, onMoveDown: o.OnMoveDown, moveVisible: o.moveUpBtn.Visible()}
		sb.mObjects = append(sb.mObjects, o)
		sb.installHooks(o)
		sb.syncMoveButtons(o)
		added = true
	}
	if !added {
		return
	}
	logutil.Debug("sidebar", "AddWidget: model size %d", len(sb.mObjects))
	if !sb.Visible() {
		sb.Show() // visibility follows the panel set: an attached rail shows
		logutil.Debug("sidebar", "rail shown with %d panels", len(sb.mObjects))
	}
	sb.fullRefresh = true
	sb.Refresh()
}

// RemoveWidget detaches MiniWidgets from the sidebar. Each widget's
// OnMinimize/OnMoveUp/OnMoveDown are unwrapped back to the originals it had
// when attached, so tapping its buttons afterwards no longer reaches the
// sidebar. Removal does NOT dispose the widget or its content (MiniWidgets are
// caller-owned). Widgets not present in the sidebar are ignored. Removing the
// last panel hides the rail again (visibility follows the panel set).
// Triggers a structural rebuild. UI goroutine only.
func (sb *SideBar) RemoveWidget(widgets ...*MiniWidget) {
	removed := false
	for _, o := range widgets {
		if o == nil {
			continue
		}
		h, ok := sb.hooks[o]
		if !ok {
			continue
		}
		o.OnMinimize = h.onMinimize
		o.OnMoveUp = h.onMoveUp
		o.OnMoveDown = h.onMoveDown
		if h.moveVisible {
			o.moveUpBtn.Show()
			o.moveDownBtn.Show()
		} else {
			o.moveUpBtn.Hide()
			o.moveDownBtn.Hide()
		}
		canvas.Refresh(o) // header reflow repaint on the restored visibility edge (4ad4fca)
		delete(sb.hooks, o)
		delete(sb.offsets, o)
		sb.drop(o)
		removed = true
	}
	if !removed {
		return
	}
	logutil.Debug("sidebar", "RemoveWidget: model size %d", len(sb.mObjects))
	if len(sb.mObjects) == 0 {
		sb.Hide() // an empty rail is a gutter, not content
		logutil.Debug("sidebar", "rail hidden (last panel detached)")
	}
	sb.fullRefresh = true
	sb.Refresh()
}

// EnableMoveWidget shows or hides every attached panel's move-up/down buttons
// (the sidebar-wide authority for them while attached) and invalidates the tree
// so the header reflow repaints. It is a visibility toggle only — it does not
// rebuild the grouping. UI goroutine only.
func (sb *SideBar) EnableMoveWidget(enable bool) {
	sb.moveWidgetDisabled = !enable
	for _, o := range sb.mObjects {
		sb.syncMoveButtons(o)
		canvas.Refresh(o) // v2.7.4 Show dirties nothing: force the header reflow to paint (4ad4fca)
	}
	sb.Refresh()
}

// Rebuild forces a structural rebuild of the sidebar tree from the current
// model state. Call it after a MODEL-driven minimize/hide (a bound refresher
// publish) that changed a panel without going through the button callbacks, so
// the grouping catches up. UI goroutine only.
func (sb *SideBar) Rebuild() {
	sb.fullRefresh = true
	sb.Refresh()
}

// Refresh repaints the sidebar and, when a structural change is pending,
// rebuilds the nested split tree first. A plain Refresh (no pending change)
// still invalidates so a lost repaint does not stick; it does NOT rebuild.
// Always route invalidation through canvas.Refresh (detached-safe), never
// mContent.Refresh (which dereferences CurrentApp and panics pre-app). UI
// goroutine only.
func (sb *SideBar) Refresh() {
	if sb.fullRefresh {
		sb.fullRefresh = false
		sb.rebuilds.Add(1)
		sb.rebuildContent()
	}
	sb.invalidate()
}

// invalidate routes every repaint request through one detached-safe funnel
// (also the invalidations test seam): invalidate the content stack region and
// the widget so ancestors repaint and reflow. Container Add/RemoveAll repaint
// nothing upward (R7 lesson), so the rebuild path relies on this.
func (sb *SideBar) invalidate() {
	sb.invalidations.Add(1)
	canvas.Refresh(sb.mContent)
	canvas.Refresh(sb)
}

// installHooks wraps the widget's callbacks to fire the saved caller callback
// first, then the sidebar action.
func (sb *SideBar) installHooks(o *MiniWidget) {
	h := sb.hooks[o]
	o.OnMinimize = func(b bool) {
		if h.onMinimize != nil {
			h.onMinimize(b)
		}
		sb.onMinimize(b)
	}
	o.OnMoveUp = func(mw *MiniWidget) {
		if h.onMoveUp != nil {
			h.onMoveUp(mw)
		}
		sb.moveUpChild(mw)
	}
	o.OnMoveDown = func(mw *MiniWidget) {
		if h.onMoveDown != nil {
			h.onMoveDown(mw)
		}
		sb.moveDownChild(mw)
	}
}

func (sb *SideBar) syncMoveButtons(o *MiniWidget) {
	if sb.moveWidgetDisabled {
		o.moveUpBtn.Hide()
		o.moveDownBtn.Hide()
	} else {
		o.moveUpBtn.Show()
		o.moveDownBtn.Show()
	}
}

func (sb *SideBar) contains(o *MiniWidget) bool {
	for _, x := range sb.mObjects {
		if x == o {
			return true
		}
	}
	return false
}

func (sb *SideBar) drop(o *MiniWidget) {
	for i, x := range sb.mObjects {
		if x == o {
			sb.mObjects = append(sb.mObjects[:i], sb.mObjects[i+1:]...)
			return
		}
	}
}

func (sb *SideBar) moveUpChild(mw *MiniWidget) {
	i := sb.indexOf(mw)
	if i > 0 {
		sb.mObjects[i-1], sb.mObjects[i] = sb.mObjects[i], sb.mObjects[i-1]
		logutil.Debug("sidebar", "move up %q to index %d", mw.headerLabel.GetText(), i-1)
		sb.fullRefresh = true
		sb.Refresh()
	}
}

func (sb *SideBar) moveDownChild(mw *MiniWidget) {
	i := sb.indexOf(mw)
	if i >= 0 && i < len(sb.mObjects)-1 {
		sb.mObjects[i+1], sb.mObjects[i] = sb.mObjects[i], sb.mObjects[i+1]
		logutil.Debug("sidebar", "move down %q to index %d", mw.headerLabel.GetText(), i+1)
		sb.fullRefresh = true
		sb.Refresh()
	}
}

func (sb *SideBar) indexOf(mw *MiniWidget) int {
	for i, o := range sb.mObjects {
		if o == mw {
			return i
		}
	}
	return -1
}

func (sb *SideBar) onMinimize(minimized bool) {
	logutil.Debug("sidebar", "rebuild on minimize toggle (minimized=%v)", minimized)
	sb.fullRefresh = true
	sb.Refresh()
}

// rebuildContent tears down the nested split tree and rebuilds it from the
// live model, carrying the user's divider offsets across the rebuild.
func (sb *SideBar) rebuildContent() {
	// Persist the latest live offset of each current divider before discarding
	// the tree it belongs to.
	for i, sp := range sb.curSplits {
		sb.offsets[sb.curKeys[i]] = sp.Offset
	}
	sb.curSplits = nil
	sb.curKeys = nil

	sb.mContent.RemoveAll()

	visible := make([]*MiniWidget, 0, len(sb.mObjects))
	for _, o := range sb.mObjects {
		if o.Visible() {
			visible = append(visible, o)
		}
	}

	groups := groupPanels(visible)
	if tree := sb.buildTree(groups); tree != nil {
		sb.mContent.Add(tree)
	}

	// Authoritative cleanup: the capture loop above re-added the previous
	// build's divider keys, which can include panels just removed. Prune any
	// offset whose panel is no longer in the model so a removed divider-
	// terminator does not leak its (possibly disposed) MiniWidget against GC or
	// hand a re-added panel a stale offset. Entries for still-attached panels
	// (minimized, or temporarily non-terminating) are kept so restore carries
	// the user's position.
	for k := range sb.offsets {
		if !sb.contains(k) {
			delete(sb.offsets, k)
		}
	}
}

// groupPanels splits the visible panels into regions: a region is a run of
// minimized panels closed by the first expanded panel (or a trailing run of
// minimized panels with no expander). An expanded panel always terminates its
// group, so a group ends minimized iff the whole group is minimized.
func groupPanels(visible []*MiniWidget) [][]*MiniWidget {
	groups := make([][]*MiniWidget, 0)
	cur := make([]*MiniWidget, 0)
	for _, o := range visible {
		cur = append(cur, o)
		if !o.IsMinimized() {
			groups = append(groups, cur)
			cur = make([]*MiniWidget, 0)
		}
	}
	if len(cur) > 0 {
		groups = append(groups, cur)
	}
	return groups
}

// buildTree wires the regions bottom-to-top into the nested split structure.
// The bottom region gets a plain header stack when fully minimized and is glued
// (non-draggable) to the region above it via ExpandingFirstPaddedVBox, so the
// minimized strip sits pinned at the bottom; every other boundary is a
// draggable VSplit. The top region (single group case) fills the whole bar.
func (sb *SideBar) buildTree(groups [][]*MiniWidget) fyne.CanvasObject {
	n := len(groups)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return groupBox(groups[0])
	}

	btm := fyne.CanvasObject(groupBox(groups[n-1]))
	lastAllMin := groupAllMin(groups[n-1])
	for i := n - 2; i >= 0; i-- {
		top := fyne.CanvasObject(groupBox(groups[i]))
		if i == n-2 && lastAllMin {
			btm = container.New(&ExpandingFirstPaddedVBox{}, top, btm)
		} else {
			split := container.NewVSplit(top, btm)
			if off, ok := sb.offsets[regionTerminator(groups[i])]; ok {
				split.SetOffset(off)
			}
			sb.curSplits = append(sb.curSplits, split)
			sb.curKeys = append(sb.curKeys, regionTerminator(groups[i]))
			btm = split
		}
	}
	return btm
}

// groupBox lays a single region out: a plain VBox of headers when the whole
// region is minimized, otherwise an ExpandingLastPaddedVBox so the trailing
// expanded panel fills the region below the minimized headers above it.
func groupBox(g []*MiniWidget) *fyne.Container {
	var box *fyne.Container
	if groupAllMin(g) {
		box = container.NewVBox()
	} else {
		box = container.New(&ExpandingLastPaddedVBox{})
	}
	for _, o := range g {
		box.Add(o)
	}
	return box
}

// groupAllMin reports whether the region is fully minimized. A group ends
// minimized exactly when all of its panels are minimized (only trailing panels
// in a group can be minimized).
func groupAllMin(g []*MiniWidget) bool {
	return len(g) > 0 && g[len(g)-1].IsMinimized()
}

// regionTerminator is the identity key for the divider below a region: the
// expanded panel that closes it. It persists across rebuilds so a dragged
// divider keeps its position for the same region.
func regionTerminator(g []*MiniWidget) *MiniWidget {
	return g[len(g)-1]
}
