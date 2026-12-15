// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"strings"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"
)

const (
	// minCompressedWidth is the MinSize width floor of a compressible label.
	minCompressedWidth = float32(100)
	// popupTextHeight is the fixed widget height of the full-text popup label.
	popupTextHeight = float32(20)
)

// SizableLabel is a Fyne-compatible label whose font size is derived from the
// widget HEIGHT instead of being set directly: you pass a target vertical
// size and the widget iteratively finds the font size whose rendered text
// block fits that height. UI blocks and text then align by construction —
// a row of blocks and labels sharing one height value lines up without
// trial-and-error on font sizes. Readability at small heights is at your
// risk; that is the trade this widget makes.
//
// Sizing contract:
//   - MinSize height is always exactly the configured vertical size. Width
//     is the measured text width plus 2x theme padding (4x when padded), or
//     a fixed 100 px floor when the label is compressible.
//   - Multi-line text (explicit \n) is fitted as a block: the configured
//     height is shared by its lines. There is no automatic word wrapping,
//     and width fitting/truncation is measured per single rendered line.
//   - When canCompress is true the display text is truncated with "..." to
//     the widget's current width. Hovering a truncated label arms the shared
//     wesktop tooltip dwell (tooltipDelay, same pattern as FlexButton); when
//     it expires, the full text pops up — captured at show time, in the
//     label's current style — above the pointer on the label's canvas.
//
// Color model: by default the label is a detached canvas.Text-style object —
// it keeps the colors passed to the constructor and does not follow theme
// changes. Call SetThemeOriented(true) to switch it to regular themed-widget
// behavior (live theme foreground/background and a font re-fit on theme
// change); see that method.
//
// All methods other than Dispose must run on the UI goroutine (standard
// Fyne widget contract). Dispose is idempotent and safe from any goroutine.
type SizableLabel struct {
	widget.BaseWidget
	mText       *canvas.Text
	mBackground *canvas.Rectangle

	mSize            float32
	mTextColor       color.Color
	mBackgroundColor color.Color
	isPadded         bool
	canCompress      bool
	fullText         string
	mTextStyle       fyne.TextStyle

	// themeOriented makes the label re-read theme colors (and re-fit its
	// font) on every theme change instead of keeping the construction-time
	// capture; appliedTheme/appliedVariant are the theme identity whose
	// colors/metrics the captured fields currently reflect.
	// UI-goroutine-only fields (see SetThemeOriented).
	themeOriented  bool
	appliedTheme   fyne.Theme
	appliedVariant fyne.ThemeVariant

	// mCanvas is the canvas for the full-text popup tooltip; may be nil, in
	// which case a compressible label still truncates but never pops up.
	mCanvas fyne.Canvas

	mPopUp  *widget.PopUp // lazily built on the first full-text popup show
	mPupLbl *SizableLabel // popup content, refreshed with current text/style at each show

	// popupMu coordinates the lazily built popup between UI-side
	// showTooltip and an off-thread Dispose: without it, a Dispose racing
	// the first show could read the fields before they are set and leave
	// the popup shown with nobody left to hide it (a stuck overlay keeping
	// the dead label alive).
	popupMu sync.Mutex

	disposed        atomic.Bool // set by Dispose; see Dispose
	warnedBadHeight atomic.Bool // warn-once guard for a non-positive height

	tooltipProbe atomic.Pointer[chan struct{}] // test-only sync hook, see showTooltip

	// truncCache memoizes the last truncation: Layout runs displayText on
	// every layout pass and the result only changes when the text, font,
	// style, theme or available width change. UI-goroutine-only field
	// (read and written exclusively from Layout/displayText).
	truncCache truncMemo
}

// truncMemo is a single-entry cache for truncateText results. The theme
// identity is part of the key: a runtime theme change clears Fyne's font
// metrics while text/size/style/width can all stay identical, and the theme
// apply path re-runs Layout at the same size — without this dimension the
// stale truncation would render with the new font.
type truncMemo struct {
	text  string
	width float32
	size  float32
	style fyne.TextStyle
	theme fyne.Theme
	out   string
	valid bool
}

// sizableLabelRenderer is the custom renderer for SizableLabel
type sizableLabelRenderer struct {
	widget  *SizableLabel
	objects []fyne.CanvasObject
	// paintedTextSize is the fitted size last synced through a full
	// Refresh: SetTextSize/SetStyle write mText.TextSize before calling
	// Refresh, so the repaint gate needs this snapshot to notice.
	paintedTextSize float32
}

// NewSizableLabel creates a new SizableLabel.
//
// text: the text to display; \n starts a new line (no automatic wrapping).
// verticalSize: the widget height in pixels; the font size is derived so the
// rendered text block fits it (per line, for multi-line text). MinSize
// height is always this value; a non-positive value keeps the font size unset
// (nothing renders) and logs a warn-once.
// padded: if true, reserves 2x theme padding inside the widget and 4x in MinSize.
// alignCenter: if true, text is centered, otherwise left-aligned.
// textColor: color of the text.
// backgroundColor: color of the background rectangle; pass color.Transparent
// exactly for no background (the rectangle is then hidden). With
// SetThemeOriented(true) a non-transparent background tracks the theme
// background instead.
// canCompress: if true, the display text is truncated with "..." to fit the
// widget's current width and a hover popup offers the full text.
// textStyle: the text style (bold, italic, monospace, underline).
// mCanvas: canvas used for the full-text hover popup (required only for the
// popup; can be nil).
func NewSizableLabel(text string, verticalSize float32, padded bool, alignCenter bool, textColor color.Color, backgroundColor color.Color, canCompress bool, textStyle fyne.TextStyle, mCanvas fyne.Canvas) *SizableLabel {
	if canCompress && mCanvas == nil {
		logutil.Debug("sizablelabel", "canCompress without a canvas: truncation works, full-text tooltip is unavailable")
	}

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

	if alignCenter {
		t.mText.Alignment = fyne.TextAlignCenter
	} else {
		t.mText.Alignment = fyne.TextAlignLeading
	}

	t.calculateFontSize(t.targetTextHeight(verticalSize))

	t.Refresh()

	return t
}

// targetTextHeight converts a widget height into the height the text block
// itself may use, accounting for the padding the widget reserves around it.
func (t *SizableLabel) targetTextHeight(size float32) float32 {
	if t.isPadded {
		return size - theme.Padding()*2.
	}
	return size
}

// refit re-derives the font size for the current full text, style and
// configured height. Callers must Refresh afterwards.
func (t *SizableLabel) refit() {
	t.calculateFontSize(t.targetTextHeight(t.mSize))
}

// calculateFontSize iteratively finds the font size whose rendered block for
// the current text fits textSize: a multi-line block shares textSize over its
// lines (fyne.MeasureText reports one line's height, which is what the loop
// brackets against the per-line target).
//
// The loop is a secant search that carries the two bracketing samples forward
// between iterations, so each pass costs one MeasureText (down from the three
// the previous re-measured-everything form paid per iteration).
//
// Degenerate inputs are guarded: a non-positive textSize keeps the current
// font size and logs warn-once per label; empty text takes the target size
// directly, since measuring empty strings degenerates the interpolation.
func (t *SizableLabel) calculateFontSize(textSize float32) {
	if textSize <= 0 {
		if t.warnedBadHeight.CompareAndSwap(false, true) {
			logutil.Warn("sizablelabel", "non-positive text height %.2f: keeping font size %.2f unchanged", textSize, t.mText.TextSize)
		}
		return
	}
	if t.fullText == "" {
		t.mText.TextSize = textSize
		return
	}

	lines := float32(strings.Count(t.fullText, "\n") + 1)
	lineTarget := textSize / lines

	x1 := lineTarget / 2.
	x2 := lineTarget * 2.
	h1 := fyne.MeasureText(t.fullText, x1, t.mTextStyle).Height
	h2 := fyne.MeasureText(t.fullText, x2, t.mTextStyle).Height

	for i := 0; i < 20; i++ {
		if h1 == h2 {
			break // measurement flat: interpolation would divide by zero
		}

		r3 := (lineTarget - h2) / (h1 - h2)
		x3 := x1 + r3*(x2-x1)
		h3 := fyne.MeasureText(t.fullText, x3, t.mTextStyle).Height
		if h3 > lineTarget {
			x2 = x3
			h2 = h3
		} else if h3 < lineTarget {
			x1 = x3
			h1 = h3
		} else {
			break
		}
	}

	t.mText.TextSize = x1
}

// truncateText truncates text with "..." to fit within the available width,
// cutting only at rune boundaries so multi-byte text never splits.
func (t *SizableLabel) truncateText(text string, availableWidth float32) string {
	if availableWidth <= 0 {
		return ""
	}

	// Full text first: the fits-as-is case then costs a single cached
	// measurement and never pays for the ellipsis measure.
	if fyne.MeasureText(text, t.mText.TextSize, t.mText.TextStyle).Width <= availableWidth {
		return text
	}

	ellipsis := "..."
	ellipsisWidth := fyne.MeasureText(ellipsis, t.mText.TextSize, t.mText.TextStyle).Width

	// If even the ellipsis doesn't fit, return empty string
	if ellipsisWidth >= availableWidth {
		return ""
	}

	// Binary search over rune prefixes for the longest one that fits with
	// the ellipsis appended.
	runes := []rune(text)
	left, right := 0, len(runes)
	result := ""

	for left <= right {
		mid := (left + right) / 2
		testText := string(runes[:mid]) + ellipsis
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

// displayText returns the text to show for the given available width: the
// full text, or its rune-safe truncation when the label is compressible.
// Truncation is memoized for one key: layout storms at an unchanged width
// must not re-run the binary search (each run costs log2(len) measurements
// plus a rune-slice and prefix-string allocation per probe).
func (t *SizableLabel) displayText(availableWidth float32) string {
	if !t.canCompress || t.fullText == "" {
		if t.truncCache.valid {
			t.truncCache = truncMemo{} // release the superseded text immediately
		}
		return t.fullText
	}

	size, style := t.mText.TextSize, t.mText.TextStyle
	thm := theme.Current()
	c := &t.truncCache
	if c.valid && c.width == availableWidth && c.size == size &&
		c.style == style && c.theme == thm && c.text == t.fullText {
		return c.out
	}

	out := t.truncateText(t.fullText, availableWidth)
	*c = truncMemo{text: t.fullText, width: availableWidth, size: size, style: style, theme: thm, out: out, valid: true}
	return out
}

// isTruncated reports whether the currently displayed text is shorter than
// the full text (including the fully-collapsed-to-nothing case).
func (t *SizableLabel) isTruncated() bool {
	return t.canCompress && t.mText.Text != t.fullText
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
	w := r.widget

	padding := float32(0)
	if w.isPadded {
		padding = theme.Padding() * 2
	}
	availableWidth := size.Width - padding

	newText := w.displayText(availableWidth)
	textChanged := w.mText.Text != newText
	if textChanged {
		w.mText.Text = newText
	}

	if w.mBackground.Visible() {
		w.mBackground.Move(fyne.NewPos(0., 0.))
		w.mBackground.Resize(size)
	}

	// Move and Resize repaint only when the value actually changes; the
	// explicit Refresh is needed just for the text-content change, so an
	// unchanged layout pass triggers no text repaint at all.
	textSize := w.mText.MinSize()
	w.mText.Move(fyne.NewPos(padding/2., (size.Height-textSize.Height)/2.))
	w.mText.Resize(fyne.NewSize(availableWidth, textSize.Height))
	if textChanged {
		w.mText.Refresh()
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

// Refresh re-applies the label's colors and style to the canvas objects and
// re-runs Layout at the current size. It is called by BaseWidget.Refresh;
// SizableLabel deliberately does not override Refresh so the standard
// widget→renderer chain stays intact. Fyne's BaseWidget.Refresh schedules no
// repaint of its own, so the text and background repaints are gated on
// actual color/style/size/fill/visibility changes: an inert data-driven
// Refresh triggers no invalidation, while any visual change still repaints.
// A theme-oriented label first re-reads the live theme (see SetThemeOriented):
// Fyne's theme apply walks every object calling Refresh, so this is the
// change signal — captured fields and the font fit update before the dirty
// compare, and the existing gates then repaint.
func (r *sizableLabelRenderer) Refresh() {
	w := r.widget
	if w.themeOriented {
		th, variant := theme.Current(), fyne.CurrentApp().Settings().ThemeVariant()
		if th != w.appliedTheme || variant != w.appliedVariant {
			w.appliedTheme, w.appliedVariant = th, variant
			w.mTextColor = theme.Color(theme.ColorNameForeground)
			if w.mBackgroundColor != color.Transparent {
				w.mBackgroundColor = theme.Color(theme.ColorNameBackground)
			}
			w.refit() // the new theme's font metrics change the fitting size
		}
	}

	textDirty := w.mText.Color != w.mTextColor ||
		w.mText.TextStyle != w.mTextStyle ||
		w.mText.TextSize != r.paintedTextSize
	w.mText.Color = w.mTextColor
	w.mText.TextStyle = w.mTextStyle

	bgVisible := w.mBackgroundColor != color.Transparent
	bgDirty := w.mBackground.FillColor != w.mBackgroundColor || w.mBackground.Visible() != bgVisible
	w.mBackground.FillColor = w.mBackgroundColor
	if bgDirty {
		if bgVisible {
			w.mBackground.Show()
		} else {
			w.mBackground.Hide()
		}
		w.mBackground.Refresh()
	}

	r.Layout(w.Size())

	if textDirty {
		w.mText.Refresh()
	}
	r.paintedTextSize = w.mText.TextSize
}

// Destroy is called when the widget is destroyed
func (r *sizableLabelRenderer) Destroy() {
}

// SetText replaces the displayed text and re-truncates at the current width.
// The font is re-fitted only when the fit could change: a new line count (the
// height is split across \n lines) or text replacing the empty placeholder —
// single-line fitting is content-independent, so re-running the measurement
// loop per rename would be pure waste on data-driven paths.
func (t *SizableLabel) SetText(text string) {
	refitNeeded := strings.Count(t.fullText, "\n") != strings.Count(text, "\n") ||
		(t.fullText == "" && text != "")
	t.fullText = text
	if refitNeeded {
		t.refit()
	}
	t.Refresh()
}

// SetTextSize updates the target vertical size and recalculates the font size
// with the same padding accounting the constructor applies.
func (t *SizableLabel) SetTextSize(size float32) {
	t.mSize = size
	t.refit()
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

// SetStyle updates the text style (bold, italic, monospace, underline) and
// re-fits the font to the configured height.
func (t *SizableLabel) SetStyle(style fyne.TextStyle) {
	t.mTextStyle = style
	t.refit()
	t.Refresh()
}

// GetStyle returns the current text style
func (t *SizableLabel) GetStyle() fyne.TextStyle {
	return t.mTextStyle
}

// SetThemeOriented switches between the two color models:
//   - false (default, the historical behavior): the label keeps the colors
//     passed to the constructor; a theme switch does not recolor it (only
//     truncation recomputes). This is the detached canvas.Text-style model.
//   - true: on every theme change the label re-reads
//     theme.Color(theme.ColorNameForeground) and, when its background is not
//     the color.Transparent sentinel, theme.Color(theme.ColorNameBackground),
//     and re-fits the font to its configured height with the new theme's
//     metrics — behaving like a regular themed widget.
//
// Toggling off freezes whatever colors are currently applied; toggling on
// snaps to the current theme immediately. Must run on the UI goroutine
// (standard Fyne widget contract). The owned full-text popup label of a
// compressible label inherits the flag.
func (t *SizableLabel) SetThemeOriented(oriented bool) {
	if t.themeOriented == oriented {
		return
	}
	t.themeOriented = oriented
	t.Refresh()
}

// ThemeOriented reports whether the label follows live theme changes
// (see SetThemeOriented).
func (t *SizableLabel) ThemeOriented() bool {
	return t.themeOriented
}

// MinSize returns the minimum size required by this widget: height is always
// the configured vertical size; width is the measured text width plus 2x
// theme padding (4x when padded), or the minCompressedWidth floor when the
// label is compressible.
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

// SetTooltip is a no-op retained for API compatibility: a compressible label
// on a canvas already pops up its full text after the standard wesktop
// tooltip dwell when its display text is truncated. Custom tooltip strings
// were never displayed (the stored value was never read).
//
// Deprecated: no-op. The full-text hover popup is automatic.
func (t *SizableLabel) SetTooltip(tooltip string) {
}

// Dispose releases the resources held by the SizableLabel: it cancels any
// armed tooltip countdown and removes the full-text popup from the overlay
// stack. It is safe to call multiple times, safe to call from any goroutine,
// and safe to call on a label that never built tooltip infrastructure.
//
// Fyne v2.7 has no automatic-dispose hook; a compressible label holding an
// armed countdown is reaped by the shared tooltipScheduler once disposed.
// Owners of detached label trees (Ribbon and MiniWidget dispose theirs via
// disposeTree; application code that detaches widgets manually should call
// Dispose).
func (t *SizableLabel) Dispose() {
	if t == nil || !t.disposed.CompareAndSwap(false, true) {
		return
	}
	tooltipClock.disarm(t)
	t.popupMu.Lock()
	popup, pupLbl, hadPopup := t.mPopUp, t.mPupLbl, t.mPopUp != nil
	t.popupMu.Unlock()
	logutil.Debug("sizablelabel", "disposed (tooltip popup: %v)", hadPopup)
	if pupLbl != nil {
		pupLbl.Dispose() // owned popup content; cannot own a popup itself
	}
	if popup != nil {
		fyne.Do(popup.Hide)
	}
}

// tooltipIsDisposed implements tooltipSubject for the shared scheduler's
// reap check.
func (t *SizableLabel) tooltipIsDisposed() bool { return t.disposed.Load() }

var _ tooltipSubject = (*SizableLabel)(nil)
var _ desktop.Hoverable = (*SizableLabel)(nil)

// MouseIn is called when the mouse enters the widget: it arms the shared
// tooltip countdown when the display text is truncated.
func (t *SizableLabel) MouseIn(e *desktop.MouseEvent) {
	t.armTooltip(e.Position)
}

// MouseMoved re-arms the countdown at the newest pointer position, mirroring
// FlexButton: the popup fires after the pointer rests on the label for
// tooltipDelay.
func (t *SizableLabel) MouseMoved(e *desktop.MouseEvent) {
	t.armTooltip(e.Position)
}

// armTooltip (re)starts the full-text popup countdown for a truncated,
// compressible label on a canvas. No-op otherwise, while the popup is
// already shown, or after Dispose.
func (t *SizableLabel) armTooltip(pos fyne.Position) {
	if t.disposed.Load() || !t.canCompress || t.mCanvas == nil {
		return
	}
	if t.mPopUp != nil && t.mPopUp.Visible() {
		return
	}
	if !t.isTruncated() {
		return
	}
	tooltipClock.arm(t, pos)
}

// MouseOut cancels a pending countdown and hides the popup if shown.
func (t *SizableLabel) MouseOut() {
	tooltipClock.disarm(t)
	if t.mPopUp != nil && t.mPopUp.Visible() {
		t.mPopUp.Hide()
		logutil.Debug("sizablelabel", "full-text popup hidden on mouse-out")
	}
}

// showTooltip pops up the label's full text just above p (widget-relative).
// It is dispatched by the shared tooltipClock through fyne.Do, so it only
// ever runs on the UI goroutine; never call it from another goroutine. The
// popup is built lazily and its content is refreshed from the label's
// CURRENT text and style at every show, so it can never display stale data.
// The popup fields are held under popupMu against a concurrent off-thread
// Dispose (see the field comment), and a label that left its canvas between
// arming and firing shows nothing: with no widget left on screen there is no
// MouseOut to ever dismiss the overlay, so it would strand on the canvas and
// keep the dead label alive.
// If tooltipProbe is set (tests only) a token is sent non-blockingly after
// the popup is shown, mirroring FlexButton.
func (t *SizableLabel) showTooltip(p fyne.Position) {
	if t.disposed.Load() || t.mCanvas == nil || !t.canCompress {
		return
	}
	if !t.isTruncated() {
		return // text stopped being truncated after the countdown armed
	}
	// Real drivers return nil once the object is on no canvas (the test
	// driver answers heuristically and never nil).
	if fyne.CurrentApp().Driver().CanvasForObject(t) == nil {
		logutil.Debug("sizablelabel", "full-text popup suppressed: label detached since arming")
		return
	}

	t.popupMu.Lock()
	if t.disposed.Load() {
		// Dispose landed after the entry check: its field capture must not
		// miss a popup we would build from here, or it would show unhidden.
		t.popupMu.Unlock()
		return
	}
	if t.mPopUp == nil {
		t.mPupLbl = NewSizableLabel(t.fullText, popupTextHeight, false, false,
			theme.Color(theme.ColorNameForeground), color.Transparent, false, t.mTextStyle, t.mCanvas)
		t.mPopUp = widget.NewPopUp(t.mPupLbl, t.mCanvas)
		t.mPopUp.Hide()
	} else {
		if t.mPupLbl.GetStyle() != t.mTextStyle {
			t.mPupLbl.SetStyle(t.mTextStyle)
		}
		t.mPupLbl.SetText(t.fullText) // refits only on line-count change (SetText gate)
	}
	if t.mPupLbl.ThemeOriented() != t.themeOriented {
		t.mPupLbl.SetThemeOriented(t.themeOriented) // owned popup follows the owner's color model
	}
	t.popupMu.Unlock()

	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(t).Add(p)
	nPos := fyne.NewPos(abs.X, abs.Y-t.mPopUp.MinSize().Height)
	if nPos.X < 0 {
		nPos.X = 0
	}
	if nPos.Y < 0 {
		nPos.Y = 0
	}
	t.mPopUp.ShowAtPosition(nPos)
	logutil.Debug("sizablelabel", "full-text popup shown for %q", t.fullText)
	if probe := t.tooltipProbe.Load(); probe != nil {
		select {
		case *probe <- struct{}{}:
		default:
		}
	}
}
