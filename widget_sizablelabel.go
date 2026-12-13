// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const minCompressedWidth = float32(100)

// SizableLabel is a Fyne compatible widget. It is to all extents a simple label. The only difference
// with the built-in widget.Label is that the SizableLabel is configured by the CanvasObject size instead
// of the font size. This comes useful when you need to ensure certain proportions between your GUI components
// although readability of your text is at your risk.
type SizableLabel struct {
	widget.BaseWidget
	mText       *canvas.Text
	mBackground *canvas.Rectangle
	//mContainer  *fyne.Container

	mSize            float32
	mTextColor       color.Color
	mBackgroundColor color.Color
	isPadded         bool
	canCompress      bool
	fullText         string
	mTooltip         string
	mTextStyle       fyne.TextStyle

	// Tooltip popup fields
	mCanvas fyne.Canvas
	mPopUp  *widget.PopUp
	mPupLbl *SizableLabel
}

// sizableLabelRenderer is the custom renderer for SizableLabel
type sizableLabelRenderer struct {
	widget  *SizableLabel
	objects []fyne.CanvasObject
}

// NewSizableLabel creates a new SizableLabel widget
// text: the text to display
// verticalSize: the target vertical size in pixels
// padded: if true, adds padding around the text
// alignCenter: if true, text is centered, otherwise left-aligned
// textColor: color of the text
// backgroundColor: color of the background (use color.Transparent for no background)
// canCompress: if true, text will be truncated to fit the available width
// textStyle: the text style (bold, italic, monospace, underline)
// mCanvas: the canvas where the popup will be shown (required for popup tooltip, can be nil)
func NewSizableLabel(text string, verticalSize float32, padded bool, alignCenter bool, textColor color.Color, backgroundColor color.Color, canCompress bool, textStyle fyne.TextStyle, mCanvas fyne.Canvas) *SizableLabel {
	t := &SizableLabel{
		mText:            canvas.NewText(text, textColor),
		mBackground:      canvas.NewRectangle(backgroundColor),
		mSize:            verticalSize,
		mTextColor:       textColor,
		mBackgroundColor: backgroundColor,
		isPadded:         padded,
		canCompress:      canCompress,
		fullText:         text,
		mTextStyle:       textStyle,
		mCanvas:          mCanvas,
	}
	t.ExtendBaseWidget(t)

	if backgroundColor == color.Transparent {
		t.mBackground.Hide()
	}

	textSize := verticalSize
	if padded {
		textSize -= theme.Padding() * 2.
	}

	// Calculate the font size that fits the vertical size
	t.calculateFontSize(textSize)

	t.mText.TextStyle = textStyle
	if alignCenter {
		t.mText.Alignment = fyne.TextAlignCenter
	} else {
		t.mText.Alignment = fyne.TextAlignLeading
	}
	t.mText.Refresh()

	// Setup popup tooltip infrastructure
	if mCanvas != nil && canCompress && text != "" {
		t.mPupLbl = NewSizableLabel(text, 20., false, false, theme.Color(theme.ColorNameForeground), color.Transparent, false, textStyle, mCanvas)
		t.mPopUp = widget.NewPopUp(t.mPupLbl, mCanvas)
	}

	t.Refresh()

	return t
}

// calculateFontSize uses linear interpolation to find the font size that produces
// text with the desired height
func (t *SizableLabel) calculateFontSize(textSize float32) {
	fontSz1 := textSize / 2.
	fontSz2 := textSize * 2.
	fontSz3 := textSize

	for i := 0; i < 20; i++ {
		txtSz1 := fyne.MeasureText(t.fullText, fontSz1, t.mTextStyle)
		txtSz2 := fyne.MeasureText(t.fullText, fontSz2, t.mTextStyle)
		h1 := txtSz1.Height
		h2 := txtSz2.Height

		r3 := (textSize - h2) / (h1 - h2)
		fontSz3 = fontSz1 + r3*(fontSz2-fontSz1)
		txtSz3 := fyne.MeasureText(t.fullText, fontSz3, t.mTextStyle)
		h3 := txtSz3.Height
		if h3 > textSize {
			fontSz2 = fontSz3
		} else if h3 < textSize {
			fontSz1 = fontSz3
		} else {
			break
		}
	}

	t.mText.TextSize = fontSz1
}

// truncateText truncates text with "..." to fit within the available width
func (t *SizableLabel) truncateText(text string, availableWidth float32) string {
	if availableWidth <= 0 {
		return ""
	}

	ellipsis := "..."
	ellipsisWidth := fyne.MeasureText(ellipsis, t.mText.TextSize, t.mText.TextStyle).Width

	// If the full text already fits, return it
	fullTextWidth := fyne.MeasureText(text, t.mText.TextSize, t.mText.TextStyle).Width
	if fullTextWidth <= availableWidth {
		return text
	}

	// If even the ellipsis doesn't fit, return empty string
	if ellipsisWidth >= availableWidth {
		return ""
	}

	// Binary search for the maximum length that fits
	left, right := 0, len(text)
	result := ""

	for left <= right {
		mid := (left + right) / 2
		testText := text[:mid] + ellipsis
		testWidth := fyne.MeasureText(testText, t.mText.TextSize, t.mText.TextStyle).Width

		if testWidth <= availableWidth {
			result = testText
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

// CreateRenderer returns a new renderer for the widget
func (t *SizableLabel) CreateRenderer() fyne.WidgetRenderer {
	return &sizableLabelRenderer{
		widget:  t,
		objects: []fyne.CanvasObject{t.mBackground, t.mText},
	}
}

// Layout is called when the widget size changes
func (r *sizableLabelRenderer) Layout(size fyne.Size) {
	//r.widget.mContainer.Resize(size)
	r.widget.mText.Text = r.widget.fullText
	r.widget.mText.Refresh()

	// Update background size
	if r.widget.mBackground.Visible() {
		r.widget.mBackground.Move(fyne.NewPos(0., 0.))
		r.widget.mBackground.Resize(size)
	}

	padding := float32(0)
	if r.widget.isPadded {
		padding = theme.Padding() * 2
	}
	availableWidth := size.Width - padding
	textSize := r.widget.mText.MinSize()

	r.widget.mText.Move(fyne.NewPos(padding/2., (size.Height-textSize.Height)/2.))
	r.widget.mText.Resize(fyne.NewSize(availableWidth, textSize.Height))

	// Handle text truncation if enabled
	if r.widget.canCompress && r.widget.fullText != "" {
		truncated := r.widget.truncateText(r.widget.fullText, availableWidth)
		if truncated != r.widget.mText.Text {
			r.widget.mText.Text = truncated
			r.widget.mText.Refresh()
		}
	}

}

// MinSize returns the minimum size of the widget
func (r *sizableLabelRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

// Objects returns the renderable objects for this widget
func (r *sizableLabelRenderer) Objects() []fyne.CanvasObject {
	r.objects = r.objects[:2]
	if r.widget.mBackground.Visible() {
		r.objects[0] = r.widget.mBackground
		r.objects[1] = r.widget.mText
	} else {
		r.objects[0] = r.widget.mText
		r.objects = r.objects[:1]
	}
	return r.objects
}

// Refresh refreshes the renderer
func (r *sizableLabelRenderer) Refresh() {
	r.widget.Refresh()
}

// Destroy is called when the widget is destroyed
func (r *sizableLabelRenderer) Destroy() {
	// Cleanup if needed
}

// SetText changes the text of the label
func (t *SizableLabel) SetText(text string) {
	t.fullText = text
	if t.canCompress {
		t.mText.Text = t.truncateText(t.fullText, t.Size().Width)
	} else {
		t.mText.Text = t.fullText
	}
	t.Refresh()
}

// SetTextSize updates the target vertical size and recalculates the font size
func (t *SizableLabel) SetTextSize(size float32) {
	t.mSize = size
	t.calculateFontSize(size)
	if t.canCompress {
		t.mText.Text = t.truncateText(t.fullText, t.Size().Width)
	} else {
		t.mText.Text = t.fullText
	}
	t.Refresh()
}

// GetFontSize returns the current calculated font size
func (t *SizableLabel) GetFontSize() float32 {
	return t.mText.TextSize
}

// GetText returns the full text (not the truncated version)
func (t *SizableLabel) GetText() string {
	return t.fullText
}

// SetStyle updates the text style (bold, italic, monospace, underline)
func (t *SizableLabel) SetStyle(style fyne.TextStyle) {
	t.mTextStyle = style
	t.mText.TextStyle = style
	t.calculateFontSize(t.mSize)
	if t.canCompress {
		t.mText.Text = t.truncateText(t.fullText, t.Size().Width)
	} else {
		t.mText.Text = t.fullText
	}
	t.Refresh()
}

// GetStyle returns the current text style
func (t *SizableLabel) GetStyle() fyne.TextStyle {
	return t.mTextStyle
}

// MinSize returns the minimum size required by this widget
func (t *SizableLabel) MinSize() fyne.Size {
	if t.canCompress {
		return fyne.NewSize(minCompressedWidth, t.mSize)
	}

	txtSz := fyne.MeasureText(t.fullText, t.mText.TextSize, t.mTextStyle)
	wSz := txtSz.Width
	if t.isPadded {
		wSz += 4. * theme.Padding()
	} else {
		wSz += 2. * theme.Padding()
	}
	return fyne.NewSize(wSz, t.mSize)
}

// Refresh refreshes the widget
func (t *SizableLabel) Refresh() {
	t.mText.Color = t.mTextColor
	t.mText.Refresh()

	t.mBackground.FillColor = t.mBackgroundColor
	if t.mBackgroundColor == color.Transparent {
		t.mBackground.Hide()
	} else {
		t.mBackground.Show()
	}
	t.mBackground.Refresh()
}

// SetTooltip sets a custom tooltip for the widget
func (t *SizableLabel) SetTooltip(tooltip string) {
	t.mTooltip = tooltip
}

var _ desktop.Hoverable = (*SizableLabel)(nil)

// MouseIn is called when mouse enters the widget - shows popup if text is truncated
func (t *SizableLabel) MouseIn(e *desktop.MouseEvent) {
	if t.mPopUp != nil && t.canCompress {
		if t.mText.Text != t.fullText && strings.HasSuffix(t.mText.Text, "...") {
			// ShowAtPosition takes canvas coordinates; e.Position is relative
			// to this widget.
			nPos := fyne.NewPos(e.AbsolutePosition.X, e.AbsolutePosition.Y)
			nPos.Y -= t.mPopUp.MinSize().Height
			t.mPopUp.ShowAtPosition(nPos)
		}
	}
}

// MouseMoved implements desktop.Hoverable. The hover popup state is fully
// decided on MouseIn/MouseOut; nothing to track while moving.
func (t *SizableLabel) MouseMoved(*desktop.MouseEvent) {}

// MouseOut is called when mouse leaves the widget - hides tooltip popup
func (t *SizableLabel) MouseOut() {
	if t.mPopUp != nil {
		t.mPopUp.Hide()
	}
}
