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

// MiniWidget is a Fyne compatible widget. It represents a miniaturized widget structure in the GUI
// which can be adapted to multiple usages, such as menu ribbons, sidebars, etc.
// It's ideal for use-cases like notifications, small data charts, or compact control elements.
// It can be configured with a header or footer area, with close, minimize, move up and move down buttons
// An instance of a MiniWidget can be created with the factory NewMiniWidget
type MiniWidget struct {
	widget.DisableableWidget

	dataconnector.DataListenerBase
	refresher MiniWidgetRefresher

	disposed atomic.Bool // set by Dispose; see Dispose

	mainContainer   *fyne.Container
	widContainer    *fyne.Container
	boxContainer    *fyne.Container
	shadowContainer *fyne.Container
	headerContainer *fyne.Container

	headerSize  float32
	headerLabel *SizableLabel
	headerOnTop bool

	separator           *widget.Separator
	externalContent     fyne.CanvasObject
	extContentContainer *fyne.Container

	mBackground *canvas.Rectangle
	mShadow     *canvas.Rectangle

	//disabler  binding.Bool
	///texter    binding.String
	//closer    binding.Bool
	//minimizer binding.Int

	OnMinimize  func(bool)
	minimizeBtn *FlexButton
	minimized   bool

	OnClose  func()
	closeBtn *FlexButton

	OnMoveUp  func(object *MiniWidget)
	moveUpBtn *FlexButton

	OnMoveDown  func(object *MiniWidget)
	moveDownBtn *FlexButton

	OnMore      func(object fyne.CanvasObject)
	mMoreButton *FlexButton
}

// NewMiniWidget is a factory function that creates and initializes a new MiniWidget.
//
// The function accepts the following parameters:
//
//	header: a string that sets the header of the MiniWidget.
//	headerOnTop: a bool that determines if the header should be on top or bottom of the MiniWidget.
//	headerSize: a float32 that sets the size of the header.
//	content: a fyne.CanvasObject which represents the content of the MiniWidget.
//	The MiniWidget takes ownership of content: Dispose disposes the content
//	tree currently installed (this one or a later SetContent one); do not
//	reuse content elsewhere after disposing the MiniWidget that holds it.
//	shadowed: a bool to enable or disable shadow for the MiniWidget.
//	showMinimize: a bool to show or hide minimize functionality for the MiniWidget.
//	onMinimize: a callback function that gets executed when the MiniWidget is minimized.
//	showClose: a bool to show or hide close functionality for the MiniWidget.
//	onClose: a callback function that gets executed when the MiniWidget is closed.
//	showMove: a bool to enable or disable movement functionality for the MiniWidget.
//	onMoveUp: a callback function that gets executed when the MiniWidget is moved upwards.
//	onMoveDown: a callback function that gets executed when the MiniWidget is moved downwards.
//	showMore: a bool to enable or disable more functionality for the MiniWidget.
//	onMore: a callback function that gets executed when the more button on the MiniWidget is clicked.
//	texter: a binding.String instance to bind header text to the MiniWidget.
//	disabler: a binding.Bool instance to disable the MiniWidget.
//	closer: a binding.Bool instance to bind custom close function to the MiniWidget.
//	minimizer: a binding.Int instance to bind custom minimize function to the MiniWidget.
//	mCanvas: a fyne.Canvas instance where the MiniWidget will be drawn.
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
			t.OnMinimize(state == 1)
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

	if shadowed {
		t.mShadow = canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
		t.shadowContainer = container.New(&ShadowedLayout{}, t.mShadow, t.boxContainer)
	} else {
		t.shadowContainer = t.boxContainer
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
		} else {
			if t.refresher != nil {
				t.refresher.Minimize(true)
			}
			t.minimizeBtn.mState = 1
			t.minimizeBtn.Refresh()
		}
		if t.OnMinimize != nil {
			t.OnMinimize(state == 1)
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

	if shadowed {
		t.mShadow = canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
		t.shadowContainer = container.New(&ShadowedLayout{}, t.mShadow, t.boxContainer)
	} else {
		t.shadowContainer = t.boxContainer
	}

	t.mainContainer = t.shadowContainer

	if item != nil {
		item.AddListener(t)
		t.applyData()
	} else {
		logutil.Debug("miniwidget", "nil ActionItem: MiniWidget starts inert (no refresher)")
	}

	return t

}

// SetContent replaces the MiniWidget's external content. The previous content
// is NOT disposed - it may be owned or reused by the caller; pass trees built
// by the MiniWidget's owner (see Dispose) or accept leaking the replaced tree.
// The newly installed content is tracked as the MiniWidget's own content and
// IS disposed by Dispose.
func (t *MiniWidget) SetContent(content fyne.CanvasObject) {
	if t.externalContent != nil {
		logutil.Debug("miniwidget", "external content replaced; previous content stays caller-owned")
	}
	t.extContentContainer.RemoveAll()
	t.extContentContainer.Add(content)
	t.externalContent = content
	//t.Refresh()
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

func (t *MiniWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mainContainer)
}

func (t *MiniWidget) MinSize() fyne.Size {
	return t.mainContainer.MinSize()
}

func (t *MiniWidget) Refresh() {
	if t.mShadow != nil {
		t.mShadow.StrokeColor = theme.Color(theme.ColorNameShadow)
		t.mShadow.FillColor = theme.Color(theme.ColorNameShadow)
		t.mShadow.Refresh()
	}

	if t.minimized {
		if t.externalContent != nil {
			t.externalContent.Hide()
		}
		t.separator.Hide()
		t.minimizeBtn.mState = 1

	} else {
		if t.externalContent != nil {
			t.externalContent.Show()
		}
		t.separator.Show()
		t.minimizeBtn.mState = 0
	}
	t.minimizeBtn.Refresh()

	//t.mBackground.SetMinSize(t.widContainer.MinSize().Add(fyne.NewDelta(6., 6.)))
	t.mBackground.StrokeColor = theme.Color(theme.ColorNameInputBorder) //ColorNameFocus
	t.mBackground.FillColor = theme.Color(theme.ColorNameBackground)
	t.mBackground.StrokeWidth = 2.

	t.separator.Refresh()
	if t.externalContent != nil {
		t.externalContent.Refresh()
	}
	t.headerContainer.Refresh()
	t.mBackground.Refresh()

	t.headerLabel.mTextColor = theme.Color(theme.ColorNameForeground)
	t.headerLabel.mBackgroundColor = theme.Color(theme.ColorNameButton)
	t.headerLabel.Refresh()
}

// applyData syncs the widget from its refresher; ALWAYS runs on the UI
// goroutine (constructors call it directly, NewDataReader marshals it through
// fyne.Do) and guards disposal first (P0-6).
func (t *MiniWidget) applyData() {
	if t.disposed.Load() || t.refresher == nil {
		return
	}

	d := t.refresher.IsDisabled()
	if d {
		t.Disable()
	} else {
		t.Enable()
	}

	d = t.refresher.IsHidden()
	if d {
		t.Hide()
	} else {
		t.Show()
	}

	t.minimized = t.refresher.IsMinimized()

	name := t.refresher.GetName()
	if t.headerLabel.GetText() != name {
		// SetText keeps fullText — the renderer's source of truth since the
		// SizableLabel Refresh→Layout restructure — in sync; the display text
		// may be truncated, so never compare or write mText.Text here.
		t.headerLabel.SetText(name)
	}

	t.Refresh()
}

// NewDataReader is the dataconnector listener entry: it runs on whatever
// goroutine published NewDataAvaliable(), so the Fyne-side work is marshalled
// through fyne.Do (never DoAndWait from the UI thread — it would log a
// threading error and run async; see the dataconnector package contract);
// the liveness answer stays synchronous for the publisher's dead-listener
// sweep (P0-6).
func (t *MiniWidget) NewDataReader() bool {
	if t.refresher == nil {
		t.StopListening()
		return false
	}
	if t.disposed.Load() {
		return false
	}
	fyne.Do(t.applyData)
	return t.IsListening()
}

func (t *MiniWidget) Minimize(minimized bool) {
	t.minimized = minimized
	t.Refresh()
}

func (t *MiniWidget) IsMinimized() bool {
	return t.minimized
}

func (t *MiniWidget) SetHeader(header string) {
	t.headerLabel.SetText(header)
	t.Refresh()
}
