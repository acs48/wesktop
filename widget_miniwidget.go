// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"

	"github.com/acs48/wesktop/dataconnector"
)

// MiniWidgetRefresher is the data view a bound MiniWidget keeps in sync: a
// publisher (normally an *ActionItem) whose property changes update the
// existing widgets in place — GetName retitles the header, IsDisabled dims the
// whole block behind the disabled veil and disables the header buttons,
// IsHidden collapses the widget, and IsMinimized/Minimize drive the
// content-area collapse (the minimize button WRITES back through
// Minimize(bool), which publishes the shared state to every other
// listener). Implementers embed
// dataconnector.DataPublisherBase and call NewDataAvaliable() after every
// property change. Setters may run on any goroutine — MiniWidget marshals each
// refresh onto the UI goroutine itself (see NewDataReader), so implementations
// need no UI locking.
type MiniWidgetRefresher interface {
	dataconnector.DataPublisher

	GetName() string
	SetName(string)

	IsDisabled() bool
	Disable(bool)

	IsMinimized() bool
	Minimize(bool)

	IsHidden() bool
	Hide(bool)
}

// miniWidgetDisabledVeil is the translucent overlay painted over the whole
// MiniWidget (header + caller content) while disabled — the dimming channel
// for caller content, which Fyne v2.7.4 offers no generic way to disable.
// The overlay is an mwInputBlocker: on show it is the topmost object of the
// widget and swallows pointer interaction, so a disabled MiniWidget is inert
// across the whole block, not just dimmed.
var miniWidgetDisabledVeil = color.NRGBA{R: 128, G: 128, B: 128, A: 0x55}

// mwInputBlocker is the disabled veil: a canvas.Rectangle that no-op
// IMPLEMENTS the pointer-interaction interfaces. Fyne hit-tests the render
// tree front-to-back and dispatches to the FIRST object matching the
// interface for the gesture, so while the veil is shown (topmost stack child)
// taps/hovers/drags terminate on it and never reach the dimmed tree below —
// the general input block Fyne has no disable-container for. Scrolling is
// deliberately NOT captured (a page can still scroll beneath a disabled
// block); keyboard focus is unaffected (pointer-level block only).
// AGENTS.md interaction discipline: every advertised interface carries a
// compile-time assertion below; the test driver cannot dispatch by position,
// so dispatch itself is desktop/WASM-verified.
type mwInputBlocker struct {
	*canvas.Rectangle
}

func (b *mwInputBlocker) Tapped(*fyne.PointEvent)          {}
func (b *mwInputBlocker) TappedSecondary(*fyne.PointEvent) {}
func (b *mwInputBlocker) MouseDown(*desktop.MouseEvent)    {}
func (b *mwInputBlocker) MouseUp(*desktop.MouseEvent)      {}
func (b *mwInputBlocker) MouseIn(*desktop.MouseEvent)      {}
func (b *mwInputBlocker) MouseMoved(*desktop.MouseEvent)   {}
func (b *mwInputBlocker) MouseOut()                        {}
func (b *mwInputBlocker) Dragged(*fyne.DragEvent)          {}
func (b *mwInputBlocker) DragEnd()                         {}

var (
	_ fyne.CanvasObject      = (*mwInputBlocker)(nil)
	_ fyne.Tappable          = (*mwInputBlocker)(nil)
	_ fyne.SecondaryTappable = (*mwInputBlocker)(nil)
	_ fyne.Draggable         = (*mwInputBlocker)(nil)
	_ desktop.Mouseable      = (*mwInputBlocker)(nil)
	_ desktop.Hoverable      = (*mwInputBlocker)(nil)
)

// MiniWidget is a Fyne compatible widget: a compact container that groups
// content under a slim bold header bar with optional minimize, close,
// move-up/down and "more" buttons — the block Ribbon uses for its action
// groups and SideBar for collapsible panels; it also works standalone
// (notifications, small data charts, compact control elements). The header
// sits above (headerOnTop) or below the content at the configured height, and
// an optional shadow layer sits behind the whole block.
//
// Data model: pass an *ActionItem (any MiniWidgetRefresher) as the refresher
// and the widget stays in sync in place — renames retitle the header,
// disabled dims the block and disables its header buttons, hidden collapses
// the widget, minimized hides content + separator and shows the restore icon.
// Setters are safe from any goroutine (the apply is marshalled through
// fyne.Do and burst-coalesced per widget). Owner-side SetHeader/Minimize do
// NOT write back to the refresher — the next publish overwrites them; drive
// shared state through the item. The OnMinimize callback receives the NEW
// minimized state.
//
// Disabled look: a translucent veil dims header AND caller content uniformly
// and, while shown, swallows pointer interaction for the whole block (Fyne
// has no generic disable-container — the blocking veil is the answer); the
// header title takes the theme disabled color. Scrolling still passes and
// keyboard focus is unaffected (pointer-level block).
//
// Ownership/lifecycle: Fyne v2.7 never disposes widgets — Dispose (safe to
// call multiple times, from any goroutine) unsubscribes and frees the header
// buttons, the header label and the CURRENTLY installed content (the
// constructor one or the latest SetContent one; content REPLACED by
// SetContent stays the caller's). Blocks a Ribbon built internally for you
// are owned by it; a SideBar never BUILDS panels — the MiniWidgets it holds
// are the ones you handed it and stay caller-owned (detach via
// SideBar.RemoveWidget BEFORE disposing them).
type MiniWidget struct {
	widget.DisableableWidget

	dataconnector.DataListenerBase
	refresher MiniWidgetRefresher

	disposed atomic.Bool // set by Dispose; see Dispose

	applyPending atomic.Bool // coalesces queued applyData closures; see NewDataReader

	mainContainer    *fyne.Container
	widContainer     *fyne.Container
	boxContainer     *fyne.Container
	overlayContainer *fyne.Container
	shadowContainer  *fyne.Container
	headerContainer  *fyne.Container

	mDisabledVeil *mwInputBlocker // dim + input-block layer above boxContainer; see miniWidgetDisabledVeil

	headerSize  float32
	headerLabel *SizableLabel
	headerOnTop bool

	separator           *widget.Separator
	externalContent     fyne.CanvasObject
	extContentContainer *fyne.Container

	mBackground *canvas.Rectangle
	mShadow     *canvas.Rectangle

	// OnMinimize fires from the minimize button with the NEW minimized state
	// (true = just collapsed). Assignable after construction (SideBar chains
	// through it); the bound path additionally writes the state into the
	// refresher.
	OnMinimize  func(bool)
	minimizeBtn *FlexButton
	minimized   bool

	// OnClose fires from the close button, after the bound item (if any) has
	// been hidden. Assignable after construction.
	OnClose  func()
	closeBtn *FlexButton

	// OnMoveUp/OnMoveDown fire from the move buttons with this widget — the
	// SideBar owns the reordering, the buttons only announce intent.
	OnMoveUp  func(object *MiniWidget)
	moveUpBtn *FlexButton

	OnMoveDown  func(object *MiniWidget)
	moveDownBtn *FlexButton

	// OnMore fires from the "more" button with that button (position hint for
	// whatever popup the caller shows); MiniWidget has no built-in menu.
	OnMore      func(object fyne.CanvasObject)
	mMoreButton *FlexButton
}

// NewMiniWidget is a factory function that creates and initializes a new MiniWidget.
//
// The function accepts the following parameters:
//
//	header: initial header text — with a refresher the first apply overwrites it.
//	headerOnTop: true puts the header above the content, false below it.
//	headerSize: header bar height in px (it also sizes the header buttons).
//	content: a fyne.CanvasObject with the widget content; may be nil (see
//	SetContent). The MiniWidget takes ownership of content: Dispose disposes
//	the content tree currently installed (this one or a later SetContent one);
//	do not reuse content elsewhere after disposing the MiniWidget that holds
//	it. While disabled, content is dimmed by the built-in veil, which also
//	blocks pointer input across the whole block (scrolling still passes;
//	keyboard focus is unaffected).
//	shadowed: true draws the drop-shadow layer behind the block.
//	showMinimize: show the minimize/restore button.
//	onMinimize: callback fired by the minimize button with the NEW minimized
//	state; may be nil.
//	showClose: show the close button — a tap hides the bound item (when a
//	refresher is set) and then fires onClose.
//	onClose: callback fired by the close button; may be nil.
//	showMove: show the move-up/move-down buttons (the widget only announces
//	intent — SideBar drives the actual reordering).
//	onMoveUp: callback fired by the move-up button with this widget; may be nil.
//	onMoveDown: callback fired by the move-down button with this widget; may be nil.
//	showMore: show the "more" button (no built-in menu; the caller decides).
//	onMore: callback fired by the more button with that button; may be nil.
//	refresher: an *ActionItem (any MiniWidgetRefresher) to keep in sync with,
//	or nil — with nil the widget is inert data-wise (StopListening marks it
//	dead; the button callbacks fire only the On* hooks above). Same contract
//	as NewMiniWidgetFromActionItem2 with a nil item.
//	mCanvas: a fyne.Canvas instance where the MiniWidget will be drawn (the
//	header label's hover popup uses it); nil is allowed.
//
// This function returns a pointer to a fully initialized MiniWidget.
func NewMiniWidget(header string, headerOnTop bool, headerSize float32,
	content fyne.CanvasObject, shadowed bool,
	showMinimize bool, onMinimize func(bool), showClose bool, onClose func(), showMove bool, onMoveUp func(miniWidget *MiniWidget), onMoveDown func(miniWidget *MiniWidget), showMore bool, onMore func(fyne.CanvasObject),
	refresher MiniWidgetRefresher, mCanvas fyne.Canvas) *MiniWidget {
	t := &MiniWidget{
		externalContent:     content,
		extContentContainer: container.NewStack(),

		headerSize:      headerSize,
		headerOnTop:     headerOnTop,
		headerLabel:     NewSizableLabel(header, headerSize, false, false, theme.Color(theme.ColorNameForeground), theme.Color(theme.ColorNameButton), true, fyne.TextStyle{Bold: true}, mCanvas),
		headerContainer: container.New(&ExpandingFirstUnpaddedHBox{}),

		mBackground: canvas.NewRectangle(theme.Color(theme.ColorNameBackground)),
		separator:   widget.NewSeparator(),

		refresher: refresher,

		OnClose:    onClose,
		OnMinimize: onMinimize,
		OnMoveUp:   onMoveUp,
		OnMoveDown: onMoveDown,
		OnMore:     onMore,

		minimized: false,
	}
	t.ExtendBaseWidget(t)

	t.mBackground.StrokeColor = theme.Color(theme.ColorNameInputBorder) // was colornamefocus
	t.mBackground.FillColor = theme.Color(theme.ColorNameBackground)
	t.mBackground.StrokeWidth = 2.

	t.headerContainer.Add(t.headerLabel)

	t.moveUpBtn = NewFlexButton("", []fyne.Resource{theme.MoveUpIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		if t.OnMoveUp != nil {
			t.OnMoveUp(t)
		}
	}, nil, nil)
	t.moveDownBtn = NewFlexButton("", []fyne.Resource{theme.MoveDownIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		if t.OnMoveDown != nil {
			t.OnMoveDown(t)
		}
	}, nil, nil)
	t.headerContainer.Add(t.moveUpBtn)
	t.headerContainer.Add(t.moveDownBtn)
	if !showMove {
		t.moveUpBtn.Hide()
		t.moveDownBtn.Hide()
	}

	t.mMoreButton = NewFlexButton("", []fyne.Resource{theme.MoreVerticalIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, nil, nil, nil)
	t.headerContainer.Add(t.mMoreButton)
	if !showMore {
		t.mMoreButton.Hide()
	}
	t.mMoreButton.OnTapped = func(int) {
		if t.OnMore != nil {
			t.OnMore(t.mMoreButton)
		}
	}

	t.minimizeBtn = NewFlexButton("", []fyne.Resource{theme.ContentRemoveIcon(), theme.ContentAddIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, nil, nil, nil)
	t.minimizeBtn.OnTapped = func(state int) {
		if state == 1 {
			if t.refresher != nil {
				t.refresher.Minimize(false)
			}
			t.minimizeBtn.mState = 0
			t.minimizeBtn.Refresh()
			t.minimized = false
		} else {
			if t.refresher != nil {
				t.refresher.Minimize(true)
			}
			t.minimizeBtn.mState = 1
			t.minimizeBtn.Refresh()
			t.minimized = true
		}
		if t.OnMinimize != nil {
			// The callback contract is the NEW minimized state — state==1
			// means "was minimized" and delivered the inverted value (F5).
			t.OnMinimize(t.minimized)
		}
		t.Refresh()
	}
	t.headerContainer.Add(t.minimizeBtn)
	if !showMinimize {
		t.minimizeBtn.Hide()
	}

	t.closeBtn = NewFlexButton("", []fyne.Resource{theme.ContentClearIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		//t.Hide()
		if t.refresher != nil {
			t.refresher.Hide(true)
		}

		if t.OnClose != nil {
			t.OnClose()
		}
	}, nil, nil)
	t.headerContainer.Add(t.closeBtn)
	if !showClose {
		t.closeBtn.Hide()
	}

	if headerOnTop {
		t.widContainer = container.New(&ExpandingLastUnpaddedVBox{}, t.headerContainer, t.separator, t.extContentContainer)
	} else {
		t.widContainer = container.New(&ExpandingFirstUnpaddedVBox{}, t.extContentContainer, t.separator, t.headerContainer)
	}

	t.boxContainer = container.New(&PaddedBox{}, t.mBackground, t.widContainer)

	// Disabled dim veil above the whole widget, inside the shadow layer (the
	// shadow itself stays undimmed). Starts hidden; every repaint re-syncs it
	// through syncDisabledVisuals.
	t.mDisabledVeil = &mwInputBlocker{Rectangle: canvas.NewRectangle(miniWidgetDisabledVeil)}
	t.mDisabledVeil.Hide()
	t.overlayContainer = container.NewStack(t.boxContainer, t.mDisabledVeil)

	if shadowed {
		t.mShadow = canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
		t.shadowContainer = container.New(&ShadowedLayout{}, t.mShadow, t.overlayContainer)
	} else {
		t.shadowContainer = t.overlayContainer
	}

	t.mainContainer = t.shadowContainer

	t.extContentContainer.Add(t.externalContent)

	// Register + initial sync only once the widget fully exists: the old
	// mid-build NewDataReader panicked (its Refresh chain touched header
	// buttons that do not exist yet) — construction applies directly, the
	// marshalled path is NewDataReader (P0-6).
	if t.refresher != nil {
		t.refresher.AddListener(t)
		t.applyData()
	} else {
		t.StopListening()
	}

	return t
}

// NewMiniWidgetFromActionItem2 builds a MiniWidget whose model is an existing
// *ActionItem: the item's name and minimized/disabled/hidden flags are applied
// at construction and kept in sync on every publish — the item is the single
// source of truth (this is how Ribbon builds its groups). Parameters mirror
// NewMiniWidget except for content: it starts empty, so install the content
// with SetContent right after construction; header is the initial text until
// the first apply (the item name is used when non-empty). A nil item yields
// the same inert widget as a nil refresher in NewMiniWidget (documented
// no-panic contract). See the MiniWidget type doc for the model and ownership
// contract.
func NewMiniWidgetFromActionItem2(header string, headerOnTop bool, headerSize float32, shadowed bool,
	showMinimize bool, onMinimize func(bool), showClose bool, onClose func(), showMove bool, onMoveUp func(miniWidget *MiniWidget), onMoveDown func(miniWidget *MiniWidget), showMore bool, onMore func(fyne.CanvasObject),
	item *ActionItem, mCanvas fyne.Canvas) *MiniWidget {
	t := &MiniWidget{
		externalContent:     nil,
		extContentContainer: container.NewStack(),

		headerOnTop:     headerOnTop,
		headerSize:      headerSize,
		headerLabel:     NewSizableLabel(header, headerSize, false, false, theme.Color(theme.ColorNameForeground), theme.Color(theme.ColorNameButton), true, fyne.TextStyle{Bold: true}, mCanvas),
		headerContainer: container.New(&ExpandingFirstUnpaddedHBox{}),
		mBackground:     canvas.NewRectangle(theme.Color(theme.ColorNameBackground)),
		separator:       widget.NewSeparator(),

		OnClose:    onClose,
		OnMinimize: onMinimize,
		OnMoveUp:   onMoveUp,
		OnMoveDown: onMoveDown,
		OnMore:     onMore,
	}
	if item != nil {
		// Assigning a nil *ActionItem into the interface field would yield
		// a non-nil interface holding a nil pointer (typed-nil trap): keep
		// refresher truly nil so the guards in the button handlers work.
		t.refresher = item
	}
	t.ExtendBaseWidget(t)

	t.mBackground.StrokeColor = theme.Color(theme.ColorNameInputBorder) //ColorNameFocus
	t.mBackground.FillColor = theme.Color(theme.ColorNameBackground)
	t.mBackground.StrokeWidth = 2.

	t.headerContainer.Add(t.headerLabel)

	t.moveUpBtn = NewFlexButton("", []fyne.Resource{theme.MoveUpIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		if t.OnMoveUp != nil {
			t.OnMoveUp(t)
		}
	}, nil, nil)
	t.moveDownBtn = NewFlexButton("", []fyne.Resource{theme.MoveDownIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		if t.OnMoveDown != nil {
			t.OnMoveDown(t)
		}
	}, nil, nil)
	t.headerContainer.Add(t.moveUpBtn)
	t.headerContainer.Add(t.moveDownBtn)
	if !showMove {
		t.moveUpBtn.Hide()
		t.moveDownBtn.Hide()
	}

	t.mMoreButton = NewFlexButton("", []fyne.Resource{theme.MoreVerticalIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, nil, nil, nil)
	t.headerContainer.Add(t.mMoreButton)
	if !showMore {
		t.mMoreButton.Hide()
	}
	t.mMoreButton.OnTapped = func(int) {
		if t.OnMore != nil {
			t.OnMore(t.mMoreButton)
		}
	}

	t.minimizeBtn = NewFlexButton("", []fyne.Resource{theme.ContentRemoveIcon(), theme.ContentAddIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, nil, nil, nil)
	t.minimizeBtn.OnTapped = func(state int) {
		if state == 1 {
			if t.refresher != nil {
				t.refresher.Minimize(false)
			}
			t.minimizeBtn.mState = 0
			t.minimizeBtn.Refresh()
			t.minimized = false
		} else {
			if t.refresher != nil {
				t.refresher.Minimize(true)
			}
			t.minimizeBtn.mState = 1
			t.minimizeBtn.Refresh()
			t.minimized = true
		}
		if t.OnMinimize != nil {
			// New minimized state (F5); also keeps t.minimized in sync for
			// the unbound case, where no refresher publish will set it.
			t.OnMinimize(t.minimized)
		}
		t.Refresh()
	}
	t.headerContainer.Add(t.minimizeBtn)
	if !showMinimize {
		t.minimizeBtn.Hide()
	}

	t.closeBtn = NewFlexButton("", []fyne.Resource{theme.ContentClearIcon()}, false, true, false, false, false, headerSize, 0., mCanvas, func(int) {
		if t.refresher != nil {
			t.refresher.Hide(true)
		}

		if t.OnClose != nil {
			t.OnClose()
		}
	}, nil, nil)
	t.headerContainer.Add(t.closeBtn)
	if !showClose {
		t.closeBtn.Hide()
	}

	if headerOnTop {
		t.widContainer = container.New(&ExpandingLastUnpaddedVBox{}, t.headerContainer, t.separator, t.extContentContainer)
	} else {
		t.widContainer = container.New(&ExpandingFirstUnpaddedVBox{}, t.extContentContainer, t.separator, t.headerContainer)
	}

	t.boxContainer = container.New(&PaddedBox{}, t.mBackground, t.widContainer)

	// Disabled dim veil above the whole widget, inside the shadow layer (the
	// shadow itself stays undimmed). Starts hidden; every repaint re-syncs it
	// through syncDisabledVisuals.
	t.mDisabledVeil = &mwInputBlocker{Rectangle: canvas.NewRectangle(miniWidgetDisabledVeil)}
	t.mDisabledVeil.Hide()
	t.overlayContainer = container.NewStack(t.boxContainer, t.mDisabledVeil)

	if shadowed {
		t.mShadow = canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
		t.shadowContainer = container.New(&ShadowedLayout{}, t.mShadow, t.overlayContainer)
	} else {
		t.shadowContainer = t.overlayContainer
	}

	t.mainContainer = t.shadowContainer

	if item != nil {
		item.AddListener(t)
		t.applyData()
	} else {
		// Same inert contract as NewMiniWidget's nil-refresher tail (F7):
		// StopListening marks this listener dead to any manual registration
		// and keeps IsListening() false on both constructor paths.
		t.StopListening()
		logutil.Debug("miniwidget", "nil ActionItem: MiniWidget starts inert (no refresher)")
	}

	return t

}

// SetContent replaces the MiniWidget's external content. The previous content
// is NOT disposed - it may be owned or reused by the caller; pass trees built
// by the MiniWidget's owner (see Dispose) or accept leaking the replaced tree.
// The newly installed content is tracked as the MiniWidget's own content and
// IS disposed by Dispose. The swap repaints and reflows immediately and is
// minimized-aware: installing while minimized keeps the new content hidden
// until the restore.
func (t *MiniWidget) SetContent(content fyne.CanvasObject) {
	if t.externalContent != nil {
		logutil.Debug("miniwidget", "external content replaced; previous content stays caller-owned")
	}
	t.extContentContainer.RemoveAll()
	t.extContentContainer.Add(content)
	t.externalContent = content

	// Container Add/RemoveAll only re-lay-out the stack in place (fyne
	// container.go — no canvas invalidation, no ancestor reflow), so without
	// this the replaced tree could stay unpainted or mis-sized until the next
	// unrelated repaint. Refresh first applies the minimize visibility to the
	// NEW content; canvas.Refresh forces the paint + reflow. This is an
	// owner-initiated structural change, not a hot path — the unconditional
	// invalidation is deliberate (F3).
	t.Refresh()
	canvas.Refresh(t)
}

// Dispose releases the resources held by the MiniWidget: it disposes its
// header buttons and the external content currently installed (constructor
// content or the latest SetContent one) and stops listening to the refresher.
// It is safe to call multiple times and from any goroutine.
//
// Fyne v2.7 never disposes widgets automatically, so a MiniWidget removed
// from the UI for good (e.g. on a sidebar or ribbon rebuild) must be disposed
// by its owner, otherwise it stays registered as a listener on the shared
// refresher and its content keeps receiving notifications.
func (t *MiniWidget) Dispose() {
	if t == nil || !t.disposed.CompareAndSwap(false, true) {
		return
	}
	logutil.Debug("miniwidget", "disposed (header buttons + header label + external content: %v)", t.externalContent != nil)
	t.StopListening()
	t.headerLabel.Dispose()
	t.minimizeBtn.Dispose()
	t.closeBtn.Dispose()
	t.moveUpBtn.Dispose()
	t.moveDownBtn.Dispose()
	t.mMoreButton.Dispose()
	disposeTree(t.externalContent)
}

// CreateRenderer implements fyne.Widget — the widget renders its container
// tree (shadow layer → disabled veil stack → padded background + inner
// column/header).
func (t *MiniWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mainContainer)
}

// MinSize returns the layout-driven minimum size of the whole block; hidden
// parts (minimized content, hidden header buttons) do not contribute.
func (t *MiniWidget) MinSize() fyne.Size {
	return t.mainContainer.MinSize()
}

// Refresh re-reads the theme (this composite repaints live on theme
// switches — see the theme-capture contract) and propagates state to the
// children. Every child repaint is gated on an actual change (the FlexButton
// P0-5 pattern): v2.7.4 canvas objects repaint on Refresh/Hide even when
// nothing moved, and *fyne.Container.Refresh refreshes every child AND
// invalidates the canvas, so the old ungated pass turned every no-op publish
// into a repaint storm. Visibility transitions carry a widget-level
// canvas.Refresh: v2.7.4 Show dirties nothing (only Hide invalidates) and
// ancestors must reflow around the new size — the 4ad4fca pattern, detached-
// safe.
func (t *MiniWidget) Refresh() {
	if t.mShadow != nil {
		sc := theme.Color(theme.ColorNameShadow)
		if !colorsEqual(t.mShadow.FillColor, sc) || !colorsEqual(t.mShadow.StrokeColor, sc) {
			t.mShadow.StrokeColor = sc
			t.mShadow.FillColor = sc
			t.mShadow.Refresh()
		}
	}

	if t.syncMinimizeVisuals() || t.syncDisabledVisuals() {
		canvas.Refresh(t)
	}

	bgStroke := theme.Color(theme.ColorNameInputBorder)
	bgFill := theme.Color(theme.ColorNameBackground)
	if !colorsEqual(t.mBackground.StrokeColor, bgStroke) || !colorsEqual(t.mBackground.FillColor, bgFill) {
		t.mBackground.StrokeColor = bgStroke
		t.mBackground.FillColor = bgFill
		t.mBackground.StrokeWidth = 2.
		t.mBackground.Refresh()
	}

	fgName := theme.ColorNameForeground
	if t.Disabled() {
		fgName = theme.ColorNameDisabled // disabled header fg (F4-dim; the veil already dims the rest)
	}
	fg := theme.Color(fgName)
	lblBg := theme.Color(theme.ColorNameButton)
	labelDirty := false
	if !colorsEqual(t.headerLabel.mTextColor, fg) {
		t.headerLabel.mTextColor = fg
		labelDirty = true
	}
	if !colorsEqual(t.headerLabel.mBackgroundColor, lblBg) {
		t.headerLabel.mBackgroundColor = lblBg
		labelDirty = true
	}
	if labelDirty {
		// Composite live-follow push into the (internally captured) label,
		// same contract as FlexButton's label branch.
		t.headerLabel.Refresh()
	}
}

// syncMinimizeVisuals applies t.minimized to the content, the separator and
// the minimize button icon, gated on actual visibility transitions (AGENTS
// trap: blind Hide repaints; Container/widget Show is flag-only). Returns
// true when a content/separator edge was crossed — the caller then carries a
// widget-level canvas invalidation so the new tree paints and siblings
// reflow.
func (t *MiniWidget) syncMinimizeVisuals() bool {
	visible := !t.minimized
	edge := false

	if t.externalContent != nil && t.externalContent.Visible() != visible {
		if visible {
			t.externalContent.Show()
		} else {
			t.externalContent.Hide()
		}
		edge = true
	}
	if t.separator.Visible() != visible {
		if visible {
			t.separator.Show()
		} else {
			t.separator.Hide()
		}
		edge = true
	}

	wantState := 0
	if t.minimized {
		wantState = 1
	}
	if t.minimizeBtn.mState != wantState {
		t.minimizeBtn.mState = wantState
		// The icon show/hide edges self-repaint inside FlexButton.Refresh
		// (4ad4fca); no extra invalidation needed for a pure icon flip.
		t.minimizeBtn.Refresh()
	}
	return edge
}

// syncDisabledVisuals applies the disabled half of the F4 contract: the
// mwInputBlocker veil (Fyne v2.7.4 has no generic disable-container for
// caller content — the veil both dims and, while shown, swallows pointer
// interaction for the whole block; see mwInputBlocker) and the
// header-button disables through
// setButtonsDisabled. Driven from Refresh so EVERY repaint entry point —
// data publish, direct Disable/Enable, Fyne's theme walk — keeps the chrome
// in sync; all writes are self-gated. Returns the veil visibility edge
// (its Show is flag-only in v2.7.4, so the edge needs the widget-level
// canvas invalidation the caller carries).
func (t *MiniWidget) syncDisabledVisuals() bool {
	disabled := t.Disabled()
	edge := t.mDisabledVeil.Visible() != disabled
	if edge {
		if disabled {
			t.mDisabledVeil.Show()
		} else {
			t.mDisabledVeil.Hide()
		}
	}
	t.setButtonsDisabled(disabled)
	return edge
}

// setButtonsDisabled propagates the MiniWidget's disabled state to its
// header buttons. Fyne does NOT block child hit-testing for a disabled
// parent, so without this a disabled MiniWidget still fired minimize/close/
// move/more callbacks straight into the refresher. FlexButton disables are
// self-gated, so repaints only follow real transitions.
func (t *MiniWidget) setButtonsDisabled(disabled bool) {
	for _, b := range []*FlexButton{t.minimizeBtn, t.closeBtn, t.moveUpBtn, t.moveDownBtn, t.mMoreButton} {
		if disabled {
			b.Disable()
		} else {
			b.Enable()
		}
	}
}

// applyData syncs the widget from its refresher; ALWAYS runs on the UI
// goroutine (constructors call it directly, NewDataReader marshals it through
// fyne.Do) and guards disposal first (P0-6). Every repaint below is
// transition-conditioned (the FlexButton P0-5 pattern): an ActionItem setter
// always notifies, so a publish that changes nothing must stay inert.
func (t *MiniWidget) applyData() {
	if t.disposed.Load() || t.refresher == nil {
		return
	}

	wasDisabled := t.Disabled()
	if t.refresher.IsDisabled() {
		t.Disable()
	} else {
		t.Enable()
	}
	if wasDisabled != t.Disabled() {
		logutil.Debug("miniwidget", "disabled=%v for %q", t.Disabled(), t.refresher.GetName())
		// Disable/Enable already ran the gated Refresh: syncDisabledVisuals
		// applied veil + header fg + button propagation there.
	}

	wasVisible := t.Visible()
	if t.refresher.IsHidden() {
		t.Hide()
	} else {
		t.Show()
	}
	if wasVisible != t.Visible() {
		logutil.Debug("miniwidget", "visible=%v for %q", t.Visible(), t.refresher.GetName())
	}
	if !wasVisible && t.Visible() {
		// v2.7.4 asymmetry: BaseWidget.Show() only flips the flag and calls
		// the gated Refresh, while Hide() invalidates the canvas — a pure
		// show publish would ghost the widget and leave siblings unreflowed
		// (FlexButton 4ad4fca; canvas.Refresh is detached-safe).
		canvas.Refresh(t)
	}

	wasMinimized := t.minimized
	t.minimized = t.refresher.IsMinimized()
	if wasMinimized != t.minimized {
		logutil.Debug("miniwidget", "minimized=%v for %q", t.minimized, t.refresher.GetName())
	}

	name := t.refresher.GetName()
	nameChanged := false
	if t.headerLabel.GetText() != name {
		logutil.Debug("miniwidget", "renamed %q -> %q", t.headerLabel.GetText(), name)
		// SetText keeps fullText — the renderer's source of truth since the
		// SizableLabel Refresh→Layout restructure — in sync; the display text
		// may be truncated, so never compare or write mText.Text here.
		t.headerLabel.SetText(name)
		nameChanged = true
	}

	// Disable/Enable/Hide/Show already repaint on actual transitions; the
	// gated widget refresh is only needed for a minimize edge (content/
	// separator visibility, icon) and for a rename (header row width) — the
	// rename additionally needs the widget-level invalidation so ancestors
	// reflow (P0-5 sticky-width lesson). A publish that changes nothing
	// stays fully inert (F1).
	if nameChanged || wasMinimized != t.minimized {
		t.Refresh()
		canvas.Refresh(t)
	}
}

// NewDataReader is the dataconnector listener entry: it runs on whatever
// goroutine published NewDataAvaliable(), so the Fyne-side work is marshalled
// through fyne.Do (never DoAndWait from the UI thread — it would log a
// threading error and run async; see the dataconnector package contract);
// the liveness answer stays synchronous for the publisher's dead-listener
// sweep (P0-6). Rapid publishes are COALESCED (F6): the applyPending flag
// (Swap before Do, cleared at the TOP of the closure) keeps at most one
// queued closure per widget — anything landing after applyData's reads
// re-enqueues, so no update is lost while a burst collapses into one sync.
func (t *MiniWidget) NewDataReader() bool {
	if t.refresher == nil {
		t.StopListening()
		return false
	}
	if t.disposed.Load() {
		return false
	}
	if !t.applyPending.Swap(true) {
		fyne.Do(func() {
			t.applyPending.Store(false)
			t.applyData()
		})
	}
	return t.IsListening()
}

// Minimize sets the minimized state (content + separator hidden, restore
// icon) and repaints. Owner-side state only: it does NOT notify a bound
// refresher, and the next publish overwrites it — drive shared state through
// the refresher (see Minimize on MiniWidgetRefresher). Runs on the UI
// goroutine.
func (t *MiniWidget) Minimize(minimized bool) {
	if t.minimized != minimized {
		logutil.Debug("miniwidget", "minimized=%v", minimized)
	}
	t.minimized = minimized
	t.Refresh()
}

// IsMinimized reports the current minimized state. Same UI-goroutine
// contract as Minimize.
func (t *MiniWidget) IsMinimized() bool {
	return t.minimized
}

// SetHeader replaces the header text. Owner-side only: it does NOT notify a
// bound refresher, and the next publish overwrites it with the item's name.
// Runs on the UI goroutine.
func (t *MiniWidget) SetHeader(header string) {
	if t.headerLabel.GetText() == header {
		return
	}
	logutil.Debug("miniwidget", "header renamed %q -> %q", t.headerLabel.GetText(), header)
	t.headerLabel.SetText(header)
	t.Refresh()
	canvas.Refresh(t) // header row width changed: ancestors must reflow
}
