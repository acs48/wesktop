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

type FlexButtonRefresher interface {
	dataconnector.DataPublisher

	GetName() string

	GetDescription() string

	IsDisabled() bool

	IsHidden() bool

	GetState() int
}

// FlexButton is a fyne compatible widget which defines a flexible and customizable button widget.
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

	OnTapped func(int)

	tapAnim *fyne.Animation
	tapBG   *canvas.Rectangle

	mCanvas      fyne.Canvas
	mPopUp       *widget.PopUp
	mPupLbl      *SizableLabel
	disposed     atomic.Bool                   // set by Dispose; see Dispose
	tooltipProbe atomic.Pointer[chan struct{}] // test-only sync hook, see showTooltip

	ToolTipper binding.String
}

/*
NewFlexButton is the factory function for FlexButton object

it requires the following inputs:
- text: The button text.
- images: An array of images to be displayed on the button. Each image is specified as an object that satisfies the fyne.Resource interface.
- isTextAndIconLaidHorizontal: A boolean to determine whether the text and the image are laid out horizontally. If true, the text and image are placed side by side; otherwise, they are stacked vertically.
- compressText: A boolean to determine whether the text must be displayed. If true and FlexButton container size is not big enough, text is omitted. This implies that MinSize() of the FlexButton is the size of the image only
- isImagePadded: A boolean to determine whether the image is padded. If true, padding is added around the image within the button's bounds.
- hasMoreIcon: A boolean to determine whether the button has a "more" icon. If true, a "more" icon is displayed side or below the button to indicate the presence of additional functionality or content.
- isMoreIconBelow: A boolean to determine the placement of the "more" icon. If true, the "more" icon is placed below the button content.
- fullHeight: The full height of the button. For text and image laid out vertically with compressText=false, this is the image height + text height. On other cases it is the image height only
- textHeight: The height of the button text. The combination of fullHeight, textHeight and compressText define the FlexButton MinSize() and layout
- mCanvas: The fyne.Canvas where the button is rendered.
- onTapped: The function to be called when the button is tapped. OnTapped requires an int as input, which is the state of the button when OnTapped is called
- texter: A binding that determines the text displayed on the button.
- disabler: A binding that determines whether the button is disabled.
- hider: A binding that determines whether the button is visible.
- stater: A binding that determines the state of the button.
- toolTipper: A binding that determines the tooltip text for the button.
Returns:
- A pointer to the created FlexButton instance.
*/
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

	if t.refresher != nil {
		t.refresher.AddListener(t)
	}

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
		txtSz := t.mTextLabel.MinSize()

		if isTextAndIconLaidHorizontal {
			if !hideText {
				t.mSize.Width += txtSz.Width
			}
		} else {
			if !hideText {
				if txtSz.Width > t.mSize.Width {
					t.mSize.Width = txtSz.Width
				}
			}
		}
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
		if isMoreIconBelow {
			if t.mTextSize*t.mSideImage.Aspect() > t.mSize.Width {
				t.mSize.Width = t.mTextSize * t.mSideImage.Aspect()
			}
			mItm2 = container.New(&ExpandingFirstUnpaddedVBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		} else {
			t.mSize.Width += t.mTextSize * t.mSideImage.Aspect()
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

	t.NewDataReader()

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

func NewFlexButtonFromActionItem(item *ActionItem, isTextAndIconLaidHorizontal bool, isImagePadded bool, hasMoreIcon bool, isMoreIconBelow bool, fullHeight float32, textHeight float32, mCanvas fyne.Canvas, toolTipper binding.String) *FlexButton {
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
	}
	t.imageMaxMinSize = t.mSize

	t.mTextLabel = NewSizableLabel(t.mTextString, t.mTextSize, false, true, theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{Bold: true}, mCanvas)
	txtSz := t.mTextLabel.MinSize()

	if isTextAndIconLaidHorizontal {
		if !t.compressText {
			t.mSize.Width += txtSz.Width
		}
	} else {
		if !t.compressText {
			if txtSz.Width > t.mSize.Width {
				t.mSize.Width = txtSz.Width
			}
		}
	}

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
		if isMoreIconBelow {
			if t.mTextSize*t.mSideImage.Aspect() > t.mSize.Width {
				t.mSize.Width = t.mTextSize * t.mSideImage.Aspect()
			}
			mItm2 = container.New(&ExpandingFirstUnpaddedVBox{}, mItm, container.New(&StackFixedRatioUnpadded{}, t.mSideImage))
		} else {
			t.mSize.Width += t.mTextSize * t.mSideImage.Aspect()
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

	item.AddListener(t)
	t.NewDataReader()

	return t
}

func (t *FlexButton) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mContainer)
}

func (t *FlexButton) MinSize() fyne.Size {
	return t.mSize
}

func (t *FlexButton) Refresh() {
	if t.mSideImage != nil {
		t.mSideImage.Refresh()
	}

	if !t.Disabled() {
		t.mBackground.FillColor = theme.Color(theme.ColorNameButton)
	} else {
		t.mBackground.FillColor = theme.Color(theme.ColorNameDisabled)
	}
	t.mBackground.Refresh()

	for i, o := range t.mPrimImage {
		if i == t.mState {
			o.Show()
		} else {
			o.Hide()
		}
	}

	for i, o := range t.mPrimImage {
		if i == t.mState {
			o.Show()
		} else {
			o.Hide()
		}
	}

	if t.mTextLabel != nil {
		//t.mTextLabel.mBackgroundColor = theme.ButtonColor()
		t.mTextLabel.mTextColor = theme.Color(theme.ColorNameForeground)
		t.mTextLabel.Refresh()
	}
	if t.mPopUp != nil {
		t.mPupLbl.mTextColor = theme.Color(theme.ColorNameForeground)
		t.mPopUp.Refresh()
	}

}

var (
	_ fyne.Tappable     = (*FlexButton)(nil)
	_ desktop.Hoverable = (*FlexButton)(nil)
)

func (t *FlexButton) Tapped(*fyne.PointEvent) {
	if t.disposed.Load() {
		return
	}
	if !t.Disabled() {
		if t.OnTapped != nil {
			t.OnTapped(t.mState)
			tooltipClock.disarm(t)
		}
		t.tapAnim.Stop()

		if fyne.CurrentApp().Settings().ShowAnimations() {
			t.tapAnim.Start()
		}
	}
}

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

func (t *FlexButton) MouseMoved(me *desktop.MouseEvent) {
	if t.disposed.Load() || t.mPopUp == nil {
		return
	}
	if !t.mTextLabel.Visible() && !t.mPopUp.Visible() {
		tooltipClock.arm(t, me.Position)
	}
}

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

func (t *FlexButton) SetMinSize(size fyne.Size) {
	for _, o := range t.mPrimImage {
		o.SetMinSize(size)
	}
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

func (t *FlexButton) NewDataReader() bool {
	if t.refresher == nil {
		t.StopListening()
		return false
	}

	tx := t.refresher.GetName()
	t.mTextString = tx

	if t.mTextLabel != nil {
		if t.mTextLabel.fullText != tx {
			t.mTextLabel.SetText(tx)
			txtSz := t.mTextLabel.MinSize()

			if t.textIconHorizontal {
				if !t.compressText {
					t.mSize.Width = t.imageMaxMinSize.Width + txtSz.Width
				}
			} else {
				if !t.compressText {
					if txtSz.Width > t.imageMaxMinSize.Width {
						t.mSize.Width = txtSz.Width
					}
				}
			}
			if t.hasMoreIcon {
				if t.mSideImage != nil {
					sideImSize := t.mSideImage.MinSize()
					if t.isMoreIconBelow {
						if sideImSize.Width+theme.Padding()*2. > t.mSize.Width {
							t.mSize.Width = sideImSize.Width + theme.Padding()*2.
						}
					} else {
						t.mSize.Width += sideImSize.Width + theme.Padding()*2.
					}
				}
			}
			//t.Refresh()
		}
	}

	t.mDescriptionString = t.refresher.GetDescription()

	if t.mPupLbl != nil {
		description := t.mDescriptionString
		if description == "" {
			description = t.mTextString
		}

		// SetText keeps fullText — the renderer's source of truth since the
		// Refresh→Layout restructure — in sync; a direct mText.Text write
		// would be reverted by the next layout pass.
		t.mPupLbl.SetText(description)
	}

	mb := t.refresher.IsDisabled()
	if mb {
		t.Disable()
	} else {
		t.Enable()
	}

	mb = t.refresher.IsHidden()
	if mb {
		t.Hide()
	} else {
		t.Show()
	}

	mi := t.refresher.GetState()
	t.mState = mi

	t.Refresh()

	return t.IsListening()
}
