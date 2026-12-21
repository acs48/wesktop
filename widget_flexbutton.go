// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fmt"
	"image/color"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/acs48/logutil"
	"github.com/acs48/wesktop/dataconnector"
)

// FlexButtonRefresher is the read-only data view a bound FlexButton keeps in
// sync: a publisher (normally an *ActionItem) whose property changes repaint
// the button in place. Implementers embed dataconnector.DataPublisherBase and
// call NewDataAvaliable() after every property change. Setters may run on any
// goroutine — FlexButton marshals each refresh onto the UI goroutine itself
// (see NewDataReader), so implementations need no UI locking.
type FlexButtonRefresher interface {
	dataconnector.DataPublisher

	GetName() string        // button text; also the tooltip fallback
	GetDescription() string // tooltip text; empty falls back to GetName()
	IsDisabled() bool       // true greys the button and swallows taps
	IsHidden() bool         // true hides the whole widget
	GetState() int          // index of the visible icon; out of range shows none
}

// FlexButton is the toolkit's core building-block button: one text line plus
// one icon at a time, an optional "more" indicator, and per-state icons —
// each resource passed at construction represents one integer state, and the
// image matching the current state is the visible one (a state beyond the
// icon count shows no icon). It is the leaf widget of Ribbon, ActionableMenu
// and MiniWidget, and works standalone.
//
// Data model: pass an *ActionItem (any FlexButtonRefresher) as the refresher
// and the button stays in sync in place — name, description, disabled, hidden
// and state changes update the existing widgets instead of rebuilding them,
// and the setters are safe from any goroutine (the update is marshalled
// through fyne.Do). Unbound buttons stay exactly as constructed.
//
// Tooltips: with no ToolTipper binding and a canvas provided, hovering a
// button whose label is HIDDEN (compressed away, or empty at construction)
// pops up the description (name fallback) after a 2 s dwell; the popup is
// clamped to the window top. A ToolTipper binding instead receives the
// description on MouseIn and "" on MouseOut, and no popup is built at all.
//
// Ownership/lifecycle: Fyne v2.7 never disposes widgets, so Dispose (safe to
// call multiple times, from any goroutine) is the author's tool: it
// unsubscribes from the refresher and frees the owned subtree (label, popup,
// tooltip entry). Buttons built by Ribbon/MiniWidget/menus are owned by those
// parents — do NOT dispose them yourself; call Dispose only on buttons you
// detach for good.
type FlexButton struct {
	widget.DisableableWidget

	dataconnector.DataListenerBase
	refresher FlexButtonRefresher

	mSize              fyne.Size
	imageMaxMinSize    fyne.Size
	mState             int
	textIconHorizontal bool
	compressText       bool
	hasMoreIcon        bool
	isMoreIconBelow    bool
	mTextSize          float32
	mTextString        string
	mDescriptionString string

	mTextLabel  *SizableLabel
	mPrimImage  []*canvas.Image
	mSideImage  *canvas.Image
	mBackground *canvas.Rectangle
	mContainer  *fyne.Container

	// OnTapped fires on a left click unless the button is disabled; the
	// argument is the CURRENT state value. May be nil (the tap animation
	// still plays). Assignable after construction.
	OnTapped func(int)

	tapAnim *fyne.Animation
	tapBG   *canvas.Rectangle

	mCanvas      fyne.Canvas
	mPopUp       *widget.PopUp
	mPupLbl      *SizableLabel
	disposed     atomic.Bool                   // set by Dispose; see Dispose
	tooltipProbe atomic.Pointer[chan struct{}] // test-only sync hook, see showTooltip

	// ToolTipper routes hover descriptions to a binding (the status-bar
	// pattern) and suppresses the built-in hover popup entirely; setting it
	// after construction has no effect on the popup, which is decided at
	// build time. See the type doc.
	ToolTipper binding.String
}

// NewFlexButton builds a standalone FlexButton.
//
//	text: button label; "" builds an image-only button and also skips the
//	  tooltip popup (the popup content is fixed at construction).
//	images: one resource per integer state; images[state] is the visible icon.
//	isTextAndIconLaidHorizontal: lay the text beside (true) or below (false)
//	  the icon.
//	hideText: when true the label is dropped as soon as the space is tight
//	  (GiveUpLast* layout) — a hidden label is exactly what arms the hover
//	  popup, and the label then contributes nothing to MinSize().
//	isImagePadded: pad the icon stack inside the button bounds.
//	hasMoreIcon: add a "more" indicator (MenuExpandIcon when horizontal,
//	  MenuDropDownIcon when below).
//	isMoreIconBelow: place that indicator below the content instead of beside
//	  it, and charge it its own textHeight of the full height.
//	fullHeight: total button height; with vertical, non-hidden text this
//	  splits into image (fullHeight-textHeight) + text (textHeight).
//	textHeight: text height and the "more" icon's nominal height.
//	mCanvas: canvas that hosts the hover popup; nil means no popup.
//	onTapped: callback receiving the state at tap time; may be nil.
//	refresher: data view kept in sync (normally an *ActionItem); nil builds a
//	  fully static button.
//	toolTipper: hover descriptions are written to this binding instead of a
//	  popup; may be nil.
//
// Panics if text is "" AND images is empty. MinSize() is layout-derived; see
// MinSize. The returned button is caller-owned: Dispose it when detached for
// good.
func NewFlexButton(text string, images []fyne.Resource, isTextAndIconLaidHorizontal bool, hideText bool, isImagePadded bool, hasMoreIcon bool, isMoreIconBelow bool, fullHeight float32, textHeight float32, mCanvas fyne.Canvas, onTapped func(int), refresher FlexButtonRefresher, toolTipper binding.String) *FlexButton {
	t := &FlexButton{
		mBackground:        canvas.NewRectangle(theme.Color(theme.ColorNameButton)),
		tapBG:              canvas.NewRectangle(color.Transparent),
		OnTapped:           onTapped,
		mSize:              fyne.NewSize(0., fullHeight),
		mCanvas:            mCanvas,
		textIconHorizontal: isTextAndIconLaidHorizontal,
		compressText:       hideText,
		hasMoreIcon:        hasMoreIcon,
		isMoreIconBelow:    isMoreIconBelow,
		mTextSize:          textHeight,
		mTextString:        text,
		mDescriptionString: text,

		mState: 0,

		refresher: refresher,

		ToolTipper: toolTipper,
	}
	t.ExtendBaseWidget(t)

	t.tapAnim = newButtonTapAnimation(t.tapBG, t)
	t.tapAnim.Curve = fyne.AnimationEaseOut

	imMinSize := fyne.NewSize(0., 0.)
	imMinSize.Height = fullHeight
	if text != "" {
		if !hideText {
			if !isTextAndIconLaidHorizontal {
				imMinSize.Height = fullHeight - textHeight
			}
		}
	}
	if hasMoreIcon {
		if isMoreIconBelow {
			imMinSize.Height -= textHeight
		}
	}

	for i, o := range images {
		t.mPrimImage = append(t.mPrimImage, canvas.NewImageFromResource(o))
		t.mPrimImage[i].FillMode = canvas.ImageFillContain
		t.mPrimImage[i].ScaleMode = canvas.ImageScaleSmooth

		imMinSize.Width = imMinSize.Height * t.mPrimImage[i].Aspect()
		if t.mSize.Width < imMinSize.Width {
			t.mSize.Width = imMinSize.Width
		}
		t.mPrimImage[i].SetMinSize(imMinSize)
		if imMinSize.Height <= 0 {
			t.mPrimImage[i].Hide()
		}
		if i == t.mState {
			t.mPrimImage[i].Show()
		} else {
			t.mPrimImage[i].Hide()
		}
	}
	t.imageMaxMinSize = t.mSize

	if text != "" {
		t.mTextLabel = NewSizableLabel(text, t.mTextSize, true, true, theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{Bold: true}, mCanvas)
	}

	var mItm *fyne.Container
	var innerLayout, outerLayout fyne.Layout
	if isImagePadded {
		innerLayout = &StackFixedRatioPadded{} //&StackPadded{}
	} else {
		innerLayout = &StackFixedRatioUnpadded{} //layout.NewStackLayout{}
	}
	if isTextAndIconLaidHorizontal {
		if hideText {
			outerLayout = &GiveUpLastExpandingUnpaddedHBox{}
		} else {
			outerLayout = &ExpandingLastUnpaddedHBox{}
		}
	} else {
		if hideText {
			outerLayout = &GiveUpLastExpandingUnpaddedVBox{}
		} else {
			outerLayout = &ExpandingFirstUnpaddedVBox{}
		}
	}
	if t.mTextLabel != nil && t.mPrimImage != nil {
		innerContainer := container.New(innerLayout)
		for _, o := range t.mPrimImage {
			innerContainer.Add(o)
		}

		mItm = container.New(
			outerLayout,
			innerContainer,
			t.mTextLabel,
		)
	} else if t.mTextLabel != nil {
		mItm = container.NewStack(t.mTextLabel)
	} else if t.mPrimImage != nil {
		innerContainer := container.New(innerLayout)
		for _, o := range t.mPrimImage {
			innerContainer.Add(o)
		}

		mItm = container.New(&StackFixedRatioUnpadded{}, innerContainer)
	} else {
		logutil.Error("flexbutton", "cannot be built with both text and resources empty")
		panic(fmt.Errorf("FlexButton cannot have both text and resource empty"))

	}

	var mItm2 *fyne.Container
	if hasMoreIcon {
		if isTextAndIconLaidHorizontal {
			t.mSideImage = canvas.NewImageFromResource(theme.MenuExpandIcon())
		} else {
			t.mSideImage = canvas.NewImageFromResource(theme.MenuDropDownIcon())
		}
		t.mSideImage.FillMode = canvas.ImageFillOriginal
		t.mSideImage.ScaleMode = canvas.ImageScaleSmooth
		t.mSideImage.SetMinSize(fyne.NewSize(t.mTextSize*t.mSideImage.Aspect(), t.mTextSize))
		// v2.7.4: a FillOriginal image adopts its resource's native MinSize
		// on Refresh — settle that once here so updateMinSizeWidth (which
		// uses MinSize().Width) sees the laid-out value at construction.
		t.mSideImage.Refresh()
		if isMoreIconBelow {
			mItm2 = container.New(&ExpandingFirstUnpaddedVBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		} else {
			mItm2 = container.New(&ExpandingFirstUnpaddedHBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		}
	} else {
		mItm2 = mItm
	}
	t.mContainer = container.NewStack(t.mBackground, t.tapBG, mItm2)

	if t.ToolTipper == nil && mCanvas != nil {
		if text != "" {
			t.mPupLbl = NewSizableLabel(text, 20., false, false, theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{Bold: true}, mCanvas)
			t.mPopUp = widget.NewPopUp(t.mPupLbl, mCanvas)
			t.mPopUp.Hide()
		}
	}

	// One convergence Refresh pass (v2.7.4 canvas objects settle MinSize and
	// label font metrics only on their first Refresh), then derive
	// mSize.Width from the settled geometry: this keeps the constructor and
	// NewDataReader on one formula (P0-5) instead of the old pre-settled,
	// per-path variants that renamed into layout jumps.
	if t.mTextLabel != nil {
		t.mTextLabel.Refresh()
	}
	if t.mPopUp != nil {
		t.mPopUp.Refresh()
	}

	// Registration happens once the widget fully exists so a concurrent
	// publish can never observe a half-built button; initial sync is direct
	// (construction is a UI-thread operation) instead of via the marshalled
	// listener entry (P0-6).
	if t.refresher == nil {
		t.StopListening()
	} else {
		t.refresher.AddListener(t)
		t.applyData()
	}
	t.Refresh()
	t.updateMinSizeWidth()

	return t
}

// tooltipIsDisposed implements tooltipSubject for the shared scheduler's
// reap check.
func (t *FlexButton) tooltipIsDisposed() bool { return t.disposed.Load() }

var _ tooltipSubject = (*FlexButton)(nil)

// showTooltip displays the popup tooltip just above p. It is dispatched by
// the shared tooltipClock through fyne.Do, so it only ever runs on the UI
// goroutine; never call it from another goroutine. If tooltipProbe is set
// (tests only) a token is sent non-blockingly after the popup is shown.
func (t *FlexButton) showTooltip(p fyne.Position) {
	if t.disposed.Load() || t.mPopUp == nil {
		return
	}
	nPos := fyne.NewPos(p.X, p.Y)
	nPos.Y -= t.mPopUp.MinSize().Height
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(t)
	if abs.Y+nPos.Y < 0 {
		// Fyne's popUp renderer only clamps bottom/right: a popup anchored
		// above a widget at the window top would clip off it — pin it to the
		// canvas top (same documented Y≥0 behavior as SizableLabel's popup).
		nPos.Y = -abs.Y
	}
	t.mPopUp.ShowAtRelativePosition(nPos, t)
	if probe := t.tooltipProbe.Load(); probe != nil {
		select {
		case *probe <- struct{}{}:
		default:
		}
	}
}

// Dispose releases the resources held by the FlexButton: it cancels any armed
// tooltip, hides the tooltip popup, and stops listening to the refresher.
// It is safe to call multiple times, safe to call from any goroutine, and
// safe to call on a button that never built tooltip infrastructure.
//
// Fyne v2.7 has no automatic-dispose hook, so a FlexButton removed from the
// UI for good stays registered as a listener on its refresher (e.g. a shared
// ActionItem) until Dispose is called. Owners such as Ribbon and MiniWidget
// dispose the subtrees they build; application code that detaches widgets
// manually should call Dispose on them.
func (t *FlexButton) Dispose() {
	if t == nil {
		return
	}
	if t.disposed.CompareAndSwap(false, true) {
		logutil.Debug("flexbutton", "disposed (tooltip popup: %v, refresher: %v)", t.mPopUp != nil, t.refresher != nil)
		tooltipClock.disarm(t)
		if t.mTextLabel != nil {
			t.mTextLabel.Dispose()
		}
		if t.mPupLbl != nil {
			t.mPupLbl.Dispose()
		}
		if t.mPopUp != nil {
			popup := t.mPopUp
			fyne.Do(popup.Hide)
		}
		t.StopListening()
	}
}

// NewFlexButtonFromActionItem builds a FlexButton fully driven by item: the
// label is the item's name, text compression follows the item (compressText =
// !item.showName), the icons are the item's resources, and the button
// subscribes to the item at the end of construction — later
// SetName/SetDescription/SetState/Disable/Hide calls update the button in
// place from any goroutine. The layout, height, canvas and toolTipper
// parameters behave exactly as in NewFlexButton.
//
// Unlike NewFlexButton, a nameless/iconless item does NOT panic: the label
// always exists and the data path fills it in later. Panics with a clear
// message if item itself is nil. The caller owns the button unless a Ribbon,
// menu or MiniWidget built it (those dispose their own trees).
func NewFlexButtonFromActionItem(item *ActionItem, isTextAndIconLaidHorizontal bool, isImagePadded bool, hasMoreIcon bool, isMoreIconBelow bool, fullHeight float32, textHeight float32, mCanvas fyne.Canvas, toolTipper binding.String) *FlexButton {
	if item == nil {
		logutil.Error("flexbutton", "NewFlexButtonFromActionItem called with nil item")
		panic("wesktop: NewFlexButtonFromActionItem requires a non-nil item")
	}
	t := &FlexButton{
		mBackground:        canvas.NewRectangle(theme.Color(theme.ColorNameButton)),
		tapBG:              canvas.NewRectangle(color.Transparent),
		OnTapped:           item.triggered,
		mSize:              fyne.NewSize(0., fullHeight),
		mCanvas:            mCanvas,
		textIconHorizontal: isTextAndIconLaidHorizontal,
		compressText:       !item.showName,
		hasMoreIcon:        hasMoreIcon,
		isMoreIconBelow:    isMoreIconBelow,
		mTextSize:          textHeight,

		refresher: item,

		ToolTipper: toolTipper,
	}

	t.ExtendBaseWidget(t)

	t.mTextString = item.name
	t.mDescriptionString = item.description

	t.tapAnim = newButtonTapAnimation(t.tapBG, t)
	t.tapAnim.Curve = fyne.AnimationEaseOut

	imMinSize := fyne.NewSize(0., 0.)
	imMinSize.Height = fullHeight
	if t.mTextString != "" {
		if !t.compressText {
			if !isTextAndIconLaidHorizontal {
				imMinSize.Height = fullHeight - textHeight
			}
		}
	}
	if hasMoreIcon {
		if isMoreIconBelow {
			imMinSize.Height -= textHeight
		}
	}

	for i, o := range item.resources {
		t.mPrimImage = append(t.mPrimImage, canvas.NewImageFromResource(o))
		t.mPrimImage[i].FillMode = canvas.ImageFillContain
		t.mPrimImage[i].ScaleMode = canvas.ImageScaleSmooth

		imMinSize.Width = imMinSize.Height * t.mPrimImage[i].Aspect()
		if t.mSize.Width < imMinSize.Width {
			t.mSize.Width = imMinSize.Width
		}
		t.mPrimImage[i].SetMinSize(imMinSize)
		if imMinSize.Height <= 0 {
			t.mPrimImage[i].Hide()
		}
		if i == t.mState {
			t.mPrimImage[i].Show()
		} else {
			t.mPrimImage[i].Hide()
		}
	}
	t.imageMaxMinSize = t.mSize

	t.mTextLabel = NewSizableLabel(t.mTextString, t.mTextSize, false, true, theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{Bold: true}, mCanvas)

	var mItm *fyne.Container
	var innerLayout, outerLayout fyne.Layout
	if isImagePadded {
		innerLayout = &StackFixedRatioPadded{} //&StackPadded{}
	} else {
		innerLayout = &StackFixedRatioUnpadded{} //layout.NewStackLayout{}
	}
	if isTextAndIconLaidHorizontal {
		if t.compressText {
			outerLayout = &GiveUpLastExpandingUnpaddedHBox{}
		} else {
			outerLayout = &ExpandingLastUnpaddedHBox{}
		}
	} else {
		if t.compressText {
			outerLayout = &GiveUpLastExpandingUnpaddedVBox{}
		} else {
			outerLayout = &ExpandingFirstUnpaddedVBox{}
		}
	}
	if t.mTextLabel != nil && t.mPrimImage != nil {
		innerContainer := container.New(innerLayout)
		for _, o := range t.mPrimImage {
			innerContainer.Add(o)
		}

		mItm = container.New(
			outerLayout,
			innerContainer,
			t.mTextLabel,
		)
	} else if t.mTextLabel != nil {
		mItm = container.NewStack(t.mTextLabel)
	} else if t.mPrimImage != nil {
		innerContainer := container.New(innerLayout)
		for _, o := range t.mPrimImage {
			innerContainer.Add(o)
		}

		mItm = container.New(&StackFixedRatioUnpadded{}, innerContainer)
	} else {
		logutil.Error("flexbutton", "cannot be built with both text and resources empty")
		panic(fmt.Errorf("FlexButton cannot have both text and resource empty"))

	}

	var mItm2 *fyne.Container
	if hasMoreIcon {
		if isTextAndIconLaidHorizontal {
			t.mSideImage = canvas.NewImageFromResource(theme.MenuExpandIcon())
		} else {
			t.mSideImage = canvas.NewImageFromResource(theme.MenuDropDownIcon())
		}
		t.mSideImage.FillMode = canvas.ImageFillOriginal
		t.mSideImage.ScaleMode = canvas.ImageScaleSmooth
		t.mSideImage.SetMinSize(fyne.NewSize(t.mTextSize*t.mSideImage.Aspect(), t.mTextSize))
		// Settle the FillOriginal native MinSize once (see NewFlexButton).
		t.mSideImage.Refresh()
		if isMoreIconBelow {
			mItm2 = container.New(&ExpandingFirstUnpaddedVBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		} else {
			mItm2 = container.New(&ExpandingFirstUnpaddedHBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		}
	} else {
		mItm2 = mItm
	}
	t.mContainer = container.NewStack(t.mBackground, t.tapBG, mItm2)

	if t.ToolTipper == nil && mCanvas != nil {
		description := t.mDescriptionString
		if description == "" {
			description = t.mTextString
		}
		t.mPupLbl = NewSizableLabel(description, 20., false, false, theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{Bold: true}, mCanvas)
		t.mPopUp = widget.NewPopUp(t.mPupLbl, mCanvas)
		t.mPopUp.Hide()
	}

	// First-Refresh convergence + settled-geometry MinSize (see NewFlexButton).
	if t.mTextLabel != nil {
		t.mTextLabel.Refresh()
	}
	if t.mPopUp != nil {
		t.mPopUp.Refresh()
	}

	item.AddListener(t)
	t.applyData()
	t.Refresh()
	t.updateMinSizeWidth()

	return t
}

// CreateRenderer implements fyne.Widget: a stack of background, tap-fade
// rectangle and the icon/text/indicator content tree.
func (t *FlexButton) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mContainer)
}

// MinSize returns the layout-derived minimum size: the icon-stack floor, plus
// the label width when the text is shown (added beside, maxed when stacked),
// plus the "more" indicator (added beside, maxed when below); the height is
// the fullHeight given at construction. When hideText is set the label never
// contributes. Renames recompute the width from settled geometry — it neither
// accumulates nor sticks to the widest-ever name (P0-5).
func (t *FlexButton) MinSize() fyne.Size {
	return t.mSize
}

// updateMinSizeWidth re-derives mSize.Width from the settled geometry: the
// image-stack floor plus, when the text is shown, the label's current width
// (added beside it, maxed when stacked), plus the "more" icon (added beside,
// maxed below). This is the ONE formula — both constructors and NewDataReader
// call it, so renames stay on it instead of accumulating (P0-5).
func (t *FlexButton) updateMinSizeWidth() {
	w := t.imageMaxMinSize.Width
	if t.mTextLabel != nil && !t.compressText {
		txtW := t.mTextLabel.MinSize().Width
		if t.textIconHorizontal {
			w += txtW
		} else if txtW > w {
			w = txtW
		}
	}
	if t.hasMoreIcon && t.mSideImage != nil {
		sideW := t.mSideImage.MinSize().Width
		if t.isMoreIconBelow {
			if sideW > w {
				w = sideW
			}
		} else {
			w += sideW
		}
	}
	t.mSize.Width = w
}

// Refresh re-reads the theme (this composite repaints live on theme
// switches — see the theme-capture contract) and propagates state to the
// children. Every child repaint is gated on an actual change: v2.7.4 canvas
// objects repaint on Hide/Refresh even when nothing moved, so unguarded calls
// here turned every bound publish into a repaint storm (P0-5).
func (t *FlexButton) Refresh() {
	bgColor := theme.Color(theme.ColorNameButton)
	if t.Disabled() {
		bgColor = theme.Color(theme.ColorNameDisabled)
	}
	if !colorsEqual(t.mBackground.FillColor, bgColor) {
		t.mBackground.FillColor = bgColor
		t.mBackground.Refresh()
	}

	for i, o := range t.mPrimImage {
		if want := i == t.mState; o.Visible() != want {
			if want {
				o.Show()
				if t.Visible() {
					// v2.7.4 asymmetry: Image.Hide repaints but Show is
					// flag-only (canvas/base.go) — a state change whose only
					// transition is a show would leave the button iconless
					// until an unrelated repaint (review P0-6 finding 2).
					canvas.Refresh(o)
				}
			} else {
				o.Hide()
			}
		}
	}

	if t.mTextLabel != nil {
		if fg := theme.Color(theme.ColorNameForeground); !colorsEqual(t.mTextLabel.mTextColor, fg) {
			t.mTextLabel.mTextColor = fg
			t.mTextLabel.Refresh()
		}
	}
	if t.mPopUp != nil {
		fg := theme.Color(theme.ColorNameForeground)
		colorChanged := !colorsEqual(t.mPupLbl.mTextColor, fg)
		if colorChanged {
			t.mPupLbl.mTextColor = fg
		}
		// A visible popup must re-layout when its content text changed;
		// a hidden one only needs the repaint when its color actually moved
		// (it re-lays out on Show anyway).
		if colorChanged || t.mPopUp.Visible() {
			t.mPopUp.Refresh()
		}
	}
}

var (
	_ fyne.Tappable     = (*FlexButton)(nil)
	_ desktop.Hoverable = (*FlexButton)(nil)
)

// Tapped implements fyne.Tappable: on a left click it cancels any armed
// tooltip, then — unless disabled — fires OnTapped with the current state and
// replays the tap fade. v2.7.4 dispatches left clicks ONLY through this
// method (desktop.Mouseable/MouseClicked never fire here).
func (t *FlexButton) Tapped(*fyne.PointEvent) {
	if t.disposed.Load() {
		return
	}
	tooltipClock.disarm(t) // any tap cancels an armed tooltip, callback or not (P0-6)
	if !t.Disabled() {
		if t.OnTapped != nil {
			t.OnTapped(t.mState)
		}
		t.tapAnim.Stop()

		if fyne.CurrentApp().Settings().ShowAnimations() {
			t.tapAnim.Start()
		}
	}
}

// MouseIn implements desktop.Hoverable: tints the background with the hover
// color (plain disabled color when disabled) and, when a ToolTipper binding
// is set, writes the description into it (the name when the description is
// empty).
func (t *FlexButton) MouseIn(*desktop.MouseEvent) {
	if t.disposed.Load() {
		return
	}
	if t.Disabled() {
		t.mBackground.FillColor = theme.Color(theme.ColorNameDisabled)
	} else {
		t.mBackground.FillColor = blendColor(theme.Color(theme.ColorNameButton), theme.Color(theme.ColorNameHover))
	}
	t.mBackground.Refresh()

	if t.ToolTipper != nil {
		description := t.mDescriptionString
		if description == "" {
			description = t.mTextString
		}
		t.ToolTipper.Set(description)
	}
}

// MouseMoved implements desktop.Hoverable: (re-)arms the tooltip countdown —
// but only for popup-path buttons whose LABEL IS CURRENTLY HIDDEN (compressed
// away at a tight size), and never while a popup is showing. Buttons with a
// visible label, or with a ToolTipper binding, never arm a popup. Hover
// dispatch requires the full desktop.Hoverable set (MouseIn/MouseMoved/
// MouseOut), which this widget implements.
func (t *FlexButton) MouseMoved(me *desktop.MouseEvent) {
	if t.disposed.Load() || t.mPopUp == nil {
		return
	}
	if !t.mTextLabel.Visible() && !t.mPopUp.Visible() {
		tooltipClock.arm(t, me.Position)
	}
}

// MouseOut implements desktop.Hoverable: restores the background (button or
// disabled color), cancels the armed countdown, hides any shown popup and
// clears the ToolTipper binding.
func (t *FlexButton) MouseOut() {
	if t.disposed.Load() {
		return
	}
	if t.Disabled() {
		t.mBackground.FillColor = theme.Color(theme.ColorNameDisabled)
	} else {
		t.mBackground.FillColor = theme.Color(theme.ColorNameButton)
	}
	t.mBackground.Refresh()

	if t.mPopUp != nil {
		tooltipClock.disarm(t)
		t.mPopUp.Hide()
	}

	if t.ToolTipper != nil {
		t.ToolTipper.Set("")
	}
}

// SetMinSize re-floors the minimum size of the ICON images only — it does NOT
// change the widget's own layout-driven MinSize() (which derives from settled
// geometry) and does not repaint. Its scope is a known wart pending an owner
// decision; for sizing the button itself use the constructor's fullHeight.
func (t *FlexButton) SetMinSize(size fyne.Size) {
	for _, o := range t.mPrimImage {
		o.SetMinSize(size)
	}
}

// colorsEqual compares two colors by their 8-bit RGBA components so repaint
// gates can treat distinct-but-identical theme color instances as equal.
func colorsEqual(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == b
	}
	r1, g1, b1, a1 := ToNRGBA(a)
	r2, g2, b2, a2 := ToNRGBA(b)
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}

func newButtonTapAnimation(bg *canvas.Rectangle, w fyne.Widget) *fyne.Animation {
	return fyne.NewAnimation(canvas.DurationStandard, func(done float32) {
		mid := w.Size().Width / 2
		size := mid * done
		bg.Resize(fyne.NewSize(size*2, w.Size().Height))
		bg.Move(fyne.NewPos(mid-size, 0))

		r, g, bb, a := ToNRGBA(theme.Color(theme.ColorNamePressed))
		aa := uint8(a)
		fade := aa - uint8(float32(aa)*done)
		if fade > 0 {
			bg.FillColor = &color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(bb), A: fade}
		} else {
			bg.FillColor = color.Transparent
		}
		canvas.Refresh(bg)
	})
}

// applyData syncs the widget from the bound refresher: text, tooltip
// description, disabled/hidden state and icon state. It ALWAYS runs on the UI
// goroutine — the constructors call it directly and NewDataReader marshals it
// through fyne.Do — and starts with the disposed guard because a queued
// closure can outlive Dispose (P0-6).
func (t *FlexButton) applyData() {
	if t.disposed.Load() || t.refresher == nil {
		return
	}

	tx := t.refresher.GetName()
	t.mTextString = tx

	nameChanged := false
	if t.mTextLabel != nil && t.mTextLabel.fullText != tx {
		logutil.Debug("flexbutton", "renamed %q -> %q", t.mTextLabel.fullText, tx)
		t.mTextLabel.SetText(tx)
		t.updateMinSizeWidth()
		nameChanged = true
	}

	t.mDescriptionString = t.refresher.GetDescription()

	descChanged := false
	if t.mPupLbl != nil {
		description := t.mDescriptionString
		if description == "" {
			description = t.mTextString
		}

		// SetText keeps fullText — the renderer's source of truth since the
		// Refresh→Layout restructure — in sync; a direct mText.Text write
		// would be reverted by the next layout pass.
		if t.mPupLbl.GetText() != description {
			t.mPupLbl.SetText(description)
			descChanged = true
		}
	}

	wasDisabled := t.Disabled()
	if t.refresher.IsDisabled() {
		t.Disable()
	} else {
		t.Enable()
	}
	if wasDisabled != t.Disabled() {
		logutil.Debug("flexbutton", "disabled=%v for %q", t.Disabled(), t.mTextString)
	}

	wasVisible := t.Visible()
	if t.refresher.IsHidden() {
		t.Hide()
	} else {
		t.Show()
	}
	if wasVisible != t.Visible() {
		logutil.Debug("flexbutton", "visible=%v for %q", t.Visible(), t.mTextString)
	}
	if !wasVisible && t.Visible() {
		// v2.7.4 asymmetry: BaseWidget.Show() only flips the flag and calls
		// the (now gated) widget Refresh, while Hide() invalidates the canvas
		// — a pure show publish would leave the button ghosted and siblings
		// unreflowed (review P0-6 finding 1). canvas.Refresh is detached-safe.
		canvas.Refresh(t)
	}

	stateChanged := false
	if mi := t.refresher.GetState(); mi != t.mState {
		logutil.Debug("flexbutton", "state %d -> %d for %q", t.mState, mi, t.mTextString)
		t.mState = mi
		stateChanged = true
	}

	// Disable/Enable/Hide/Show already refresh on actual transitions; the
	// full repaint here only follows real text/state changes so a publish
	// that changes nothing stays inert (P0-5).
	if nameChanged || descChanged || stateChanged {
		t.Refresh()
	}
}

// NewDataReader is the dataconnector listener entry: it runs on WHATEVER
// goroutine published NewDataAvaliable() (ActionItem setters are unguarded),
// so the Fyne-side work is marshalled through fyne.Do — never DoAndWait,
// which from the UI goroutine logs a threading error and runs async instead
// of waiting (deadlocks in migrated-fyneDo apps); fyne.Do runs inline on the
// UI thread before Run, queues during Run, and marshals from workers. The
// liveness answer stays synchronous so the publisher's dead-listener sweep
// works even when the apply closure is still queued (P0-6, dataconnector
// package contract).
func (t *FlexButton) NewDataReader() bool {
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
