// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// LinearRange displays the same per-axis range-band concept as RangeRadar but in a
// horizontal linear layout: each axis is a vertical column placed side-by-side.
// This is ideal for dashboards with many variables (12+) where the circular radar
// would become too crowded, or for just a couple of variables where a compact
// side-by-side comparison is preferred.
//
// Each column shows:
//   - a vertical scale line
//   - a shaded "typical range" band (BandMin–BandMax)
//   - the current status value as a dot
//   - axis label and value label
//   - out-of-range points are highlighted in the alert color
type LinearRange struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mAxes      []RangeRadarAxis
	mStatus    RangeRadarStatus
	mPublisher dataconnector.DataPublisher

	mTitle           string
	mShowBand        bool
	mShowGrid        bool
	mShowLabels      bool
	mShowValues      bool
	mShowDeviation   bool
	mBandColor       color.Color
	mInRangeColor    color.Color
	mOutOfRangeColor color.Color
	mGridColor       color.Color
	mLabelColor      color.Color
	mAxisLineColor   color.Color
	mLevels          int // Grid levels

	mAnimValues []float64
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	mHoveredAxis int

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mImg        *image.NRGBA

	// Fyne text objects for Unicode support
	mTitleText   *canvas.Text        // Chart title
	mAxisLabels  []*canvas.Text      // Axis name labels
	mValueLabels []*canvas.Text      // Value labels at data points
	mValueBGs    []*canvas.Rectangle // Semi-transparent backgrounds behind value labels
	mRangeLabels []*canvas.Text      // Range labels (BandMin-BandMax)

	OnStatusClick func(axisIndex int)
}

// NewLinearRange creates a new LinearRange widget.
func NewLinearRange(title string) *LinearRange {
	l := &LinearRange{
		mTitle:           title,
		mShowBand:        true,
		mShowGrid:        true,
		mShowLabels:      true,
		mShowValues:      true,
		mShowDeviation:   true,
		mBandColor:       color.NRGBA{R: 100, G: 200, B: 100, A: 60},
		mInRangeColor:    color.NRGBA{R: 80, G: 200, B: 80, A: 255},
		mOutOfRangeColor: color.NRGBA{R: 230, G: 50, B: 50, A: 255},
		mGridColor:       color.NRGBA{R: 160, G: 160, B: 160, A: 255},
		mLabelColor:      theme.Color(theme.ColorNameForeground),
		mAxisLineColor:   theme.Color(theme.ColorNameForeground),
		mLevels:          4,
		mHoveredAxis:     -1,
	}

	l.mBackground = canvas.NewRectangle(color.Transparent)
	l.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	l.mCanvas = canvas.NewRaster(NewScalingRasterSource(&l.mImg))

	// Initialize title text
	l.mTitleText = canvas.NewText(title, l.mLabelColor)
	l.mTitleText.Alignment = fyne.TextAlignCenter
	l.mTitleText.TextSize = 14

	// Pre-create axis labels for up to 12 axes (for Unicode support)
	l.mAxisLabels = make([]*canvas.Text, 12)
	l.mRangeLabels = make([]*canvas.Text, 12)
	for i := 0; i < 12; i++ {
		l.mAxisLabels[i] = canvas.NewText("", l.mLabelColor)
		l.mAxisLabels[i].Alignment = fyne.TextAlignCenter
		l.mAxisLabels[i].TextSize = 14
		l.mRangeLabels[i] = canvas.NewText("", l.mGridColor)
		l.mRangeLabels[i].Alignment = fyne.TextAlignCenter
		l.mRangeLabels[i].TextSize = 12
	}

	// Pre-create value labels for up to 12 axes
	l.mValueLabels = make([]*canvas.Text, 12)
	l.mValueBGs = make([]*canvas.Rectangle, 12)
	for i := 0; i < 12; i++ {
		l.mValueLabels[i] = canvas.NewText("", l.mInRangeColor)
		l.mValueLabels[i].Alignment = fyne.TextAlignCenter
		l.mValueLabels[i].TextSize = 14
		bg := canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 170})
		bg.Hide()
		l.mValueBGs[i] = bg
	}

	l.ExtendBaseWidget(l)
	return l
}

// SetAxes sets the axes with their typical min-max ranges.
func (l *LinearRange) SetAxes(axes []RangeRadarAxis) {
	l.mAxes = axes
	l.initAnimValues()
	l.animateToValues()
}

// GetAxes returns the current axes.
func (l *LinearRange) GetAxes() []RangeRadarAxis {
	return l.mAxes
}

// SetStatus sets the current status values and animates to them.
func (l *LinearRange) SetStatus(status RangeRadarStatus) {
	l.mStatus = status
	l.initAnimValues()
	l.animateToValues()
}

// GetStatus returns the current status.
func (l *LinearRange) GetStatus() RangeRadarStatus {
	return l.mStatus
}

// SetValue sets a single axis value.
// The status slice is grown if needed so it always matches the number of axes,
// and the animation state is re-synced before animating to the new value.
func (l *LinearRange) SetValue(axisIndex int, value float64) {
	if axisIndex < 0 || axisIndex >= len(l.mAxes) {
		return
	}
	if axisIndex >= len(l.mStatus.Values) {
		grown := make([]float64, len(l.mAxes))
		copy(grown, l.mStatus.Values)
		l.mStatus.Values = grown
	}
	l.mStatus.Values[axisIndex] = value
	l.animateToValues()
}

// GetOutOfRangeCount returns the number of axes currently out of range.
func (l *LinearRange) GetOutOfRangeCount() int {
	count := 0
	for i, val := range l.mStatus.Values {
		if i < len(l.mAxes) {
			if val < l.mAxes[i].BandMin || val > l.mAxes[i].BandMax {
				count++
			}
		}
	}
	return count
}

// SetTitle sets chart title.
func (l *LinearRange) SetTitle(title string) {
	l.mTitle = title
	l.Refresh()
}

// SetShowBand toggles the normal range band overlay.
func (l *LinearRange) SetShowBand(show bool) {
	l.mShowBand = show
	l.Refresh()
}

// SetShowGrid toggles grid lines.
func (l *LinearRange) SetShowGrid(show bool) {
	l.mShowGrid = show
	l.Refresh()
}

// SetShowLabels toggles axis labels.
func (l *LinearRange) SetShowLabels(show bool) {
	l.mShowLabels = show
	l.Refresh()
}

// SetShowValues toggles value labels on data points.
func (l *LinearRange) SetShowValues(show bool) {
	l.mShowValues = show
	l.Refresh()
}

// SetShowDeviation toggles deviation highlighting.
func (l *LinearRange) SetShowDeviation(show bool) {
	l.mShowDeviation = show
	l.Refresh()
}

// SetBandColor sets the normal range band fill color.
func (l *LinearRange) SetBandColor(c color.Color) {
	l.mBandColor = c
	l.Refresh()
}

// SetInRangeColor sets color for in-range points and line segments.
func (l *LinearRange) SetInRangeColor(c color.Color) {
	l.mInRangeColor = c
	l.Refresh()
}

// SetOutOfRangeColor sets color for out-of-range points.
func (l *LinearRange) SetOutOfRangeColor(c color.Color) {
	l.mOutOfRangeColor = c
	l.Refresh()
}

// SetLevels sets number of concentric grid levels.
func (l *LinearRange) SetLevels(levels int) {
	l.mLevels = levels
	l.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (l *LinearRange) SetPublisher(publisher dataconnector.DataPublisher) {
	if l.mPublisher != nil && l.mPublisher != publisher {
		l.mPublisher.RemoveListener(l)
	}
	l.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(l)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (l *LinearRange) NewDataReader() bool {
	if !l.IsListening() {
		return false
	}
	l.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (l *LinearRange) StopListening() {
	l.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
// Width scales with number of axes (70px per column minimum) to prevent excessive compression.
func (l *LinearRange) MinSize() fyne.Size {
	colW := 70
	if len(l.mAxes) > 0 {
		colW = len(l.mAxes) * 70
	}
	return fyne.NewSize(float32(max(colW, 200)), 250)
}

// CreateRenderer returns the renderer.
func (l *LinearRange) CreateRenderer() fyne.WidgetRenderer {
	// Build list of all canvas objects including text
	objects := []fyne.CanvasObject{l.mBackground, l.mCanvas, l.mTitleText}
	for _, txt := range l.mAxisLabels {
		objects = append(objects, txt)
	}
	for _, txt := range l.mRangeLabels {
		objects = append(objects, txt)
	}
	for _, bg := range l.mValueBGs {
		objects = append(objects, bg)
	}
	for _, txt := range l.mValueLabels {
		objects = append(objects, txt)
	}
	return &linearRangeRenderer{
		widget:  l,
		objects: objects,
	}
}

// linearRangeRenderer renders the LinearRange widget.
type linearRangeRenderer struct {
	widget  *LinearRange
	objects []fyne.CanvasObject
}

func (r *linearRangeRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.positionTextObjects(size)
	r.render(size)
}

// positionTextObjects positions all Fyne text objects for Unicode support.
// Text is rendered as separate canvas objects rather than in the raster image.
func (r *linearRangeRenderer) positionTextObjects(size fyne.Size) {
	w := float32(size.Width)
	h := float32(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	numAxes := len(r.widget.mAxes)
	if numAxes == 0 {
		// Clear all text when no axes
		r.widget.mTitleText.Text = r.widget.mTitle
		for i := range r.widget.mAxisLabels {
			r.widget.mAxisLabels[i].Text = ""
			r.widget.mRangeLabels[i].Text = ""
			r.widget.mValueLabels[i].Text = ""
			r.widget.mValueBGs[i].Hide()
		}
		return
	}

	// Layout margins
	padLeft := float32(16)
	padRight := float32(16)
	padTop := float32(30)    // Title + value labels space
	padBottom := float32(44) // Axis labels space

	chartLeft := padLeft
	chartRight := w - padRight
	chartBottom := h - padBottom
	chartWidth := chartRight - chartLeft

	// Per column
	colWidth := chartWidth / float32(numAxes)
	colCenter := func(i int) float32 {
		return chartLeft + float32(i)*colWidth + colWidth/2
	}

	// Get animated values
	r.widget.mAnimMutex.Lock()
	animVals := make([]float64, len(r.widget.mAnimValues))
	copy(animVals, r.widget.mAnimValues)
	r.widget.mAnimMutex.Unlock()

	// Position title (centered at top)
	r.widget.mTitleText.Text = r.widget.mTitle
	r.widget.mTitleText.Color = r.widget.mLabelColor
	r.widget.mTitleText.Resize(fyne.NewSize(w, 20))
	r.widget.mTitleText.Move(fyne.NewPos(0, 2))

	// Text width estimates for centering (at TextSize 12, approx 7 pixels per char)
	labelWidth := float32(70)
	rangeWidth := float32(70)

	// Position per-axis text labels
	for i := 0; i < numAxes && i < len(r.widget.mAxisLabels); i++ {
		axis := r.widget.mAxes[i]
		cx := colCenter(i)

		// Effective range for this axis (full scale)
		axMin := axis.RangeMin
		axMax := axis.RangeMax
		axRange := axMax - axMin
		if axRange == 0 {
			axRange = 1
			axMin = axis.BandMin - 0.5
			axMax = axis.BandMax + 0.5
		}

		// Value to Y position helper
		valToY := func(v float64) float32 {
			chartTop := padTop
			chartHeight := chartBottom - chartTop
			frac := (v - axMin) / axRange
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			return chartBottom - float32(frac)*chartHeight
		}

		// Current value
		var currentVal float64
		if i < len(animVals) {
			currentVal = animVals[i]
		} else {
			currentVal = axis.BandMin + (axis.BandMax-axis.BandMin)/2
		}

		valY := valToY(currentVal)

		// Position axis label at bottom
		if r.widget.mShowLabels {
			r.widget.mAxisLabels[i].Text = axis.Label
			r.widget.mAxisLabels[i].Color = r.widget.mLabelColor
			r.widget.mAxisLabels[i].Move(fyne.NewPos(cx-labelWidth/2, chartBottom+8))
			r.widget.mAxisLabels[i].Resize(fyne.NewSize(labelWidth, 18))

			// Position range label below axis label - use smart decimals
			rangeStr := smartFormat(axis.BandMin, axis.BandMax, axis.BandMin) + "-" +
				smartFormat(axis.BandMin, axis.BandMax, axis.BandMax)
			r.widget.mRangeLabels[i].Text = rangeStr
			r.widget.mRangeLabels[i].Color = r.widget.mGridColor
			r.widget.mRangeLabels[i].Move(fyne.NewPos(cx-rangeWidth/2, chartBottom+26))
			r.widget.mRangeLabels[i].Resize(fyne.NewSize(rangeWidth, 16))
		} else {
			r.widget.mAxisLabels[i].Text = ""
			r.widget.mRangeLabels[i].Text = ""
		}

		// Position value label above dot (use same smart decimals as the range labels)
		if r.widget.mShowValues {
			valStr := smartFormat(axis.BandMin, axis.BandMax, currentVal)
			r.widget.mValueLabels[i].Text = valStr
			r.widget.mValueLabels[i].Color = r.widget.mLabelColor
			lblW := r.widget.mValueLabels[i].MinSize().Width
			lblH := r.widget.mValueLabels[i].MinSize().Height
			r.widget.mValueLabels[i].Resize(fyne.NewSize(lblW, 18))
			r.widget.mValueLabels[i].Move(fyne.NewPos(cx-lblW/2, valY-30))

			r.widget.mValueBGs[i].Resize(fyne.NewSize(lblW+8, lblH))
			r.widget.mValueBGs[i].Move(fyne.NewPos(cx-lblW/2-4, valY-30))
			r.widget.mValueBGs[i].Show()
		} else {
			r.widget.mValueLabels[i].Text = ""
			r.widget.mValueBGs[i].Hide()
		}
	}

	// Clear extra axis labels if axes reduced
	for i := numAxes; i < len(r.widget.mAxisLabels); i++ {
		r.widget.mAxisLabels[i].Text = ""
		r.widget.mRangeLabels[i].Text = ""
		r.widget.mValueLabels[i].Text = ""
		r.widget.mValueBGs[i].Hide()
	}
}

func (r *linearRangeRenderer) render(size fyne.Size) {
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(r.widget.mImg, w, h)

	l := r.widget
	numAxes := len(l.mAxes)
	if numAxes == 0 {
		l.mImg = img
		r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		return
	}

	// Layout margins
	padLeft := float32(16)
	padRight := float32(16)
	padTop := float32(30)    // Title + value labels space
	padBottom := float32(44) // Axis labels space

	chartLeft := padLeft
	chartRight := float32(w) - padRight
	chartTop := padTop
	chartBottom := float32(h) - padBottom
	chartWidth := chartRight - chartLeft
	chartHeight := chartBottom - chartTop

	if chartWidth <= 0 || chartHeight <= 0 {
		l.mImg = img
		return
	}

	// Per column
	colWidth := chartWidth / float32(numAxes)
	colGap := colWidth * 0.25
	colInner := colWidth - colGap
	colCenter := func(i int) float32 {
		return chartLeft + float32(i)*colWidth + colWidth/2
	}

	// Get animated values
	l.mAnimMutex.Lock()
	animVals := make([]float64, len(l.mAnimValues))
	copy(animVals, l.mAnimValues)
	l.mAnimMutex.Unlock()

	// Grid lines (horizontal, spanning full chart width)
	if l.mShowGrid {
		for i := 0; i <= l.mLevels; i++ {
			y := chartTop + float32(i)*chartHeight/float32(l.mLevels)
			r.drawHLine(img, chartLeft, chartRight, y, l.mGridColor)
		}
	}

	// Per-axis rendering
	for i := 0; i < numAxes; i++ {
		axis := l.mAxes[i]
		cx := colCenter(i)
		colLeft := cx - colInner/2
		colRight := cx + colInner/2

		// Effective range for this axis (full scale)
		axMin := axis.RangeMin
		axMax := axis.RangeMax
		axRange := axMax - axMin
		if axRange == 0 {
			axRange = 1
			axMin = axis.BandMin - 0.5
			axMax = axis.BandMax + 0.5
		}

		// Band range
		bandMin := axis.BandMin
		bandMax := axis.BandMax
		// Clamp to axis range
		if bandMin < axMin {
			bandMin = axMin
		}
		if bandMax > axMax {
			bandMax = axMax
		}

		// Value to Y position helper
		valToY := func(v float64) float32 {
			frac := (v - axMin) / axRange
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			return chartBottom - float32(frac)*chartHeight
		}

		// Draw band
		if l.mShowBand {
			bandTop := valToY(bandMax)
			bandBottom := valToY(bandMin)
			r.fillRect(img, colLeft, bandTop, colRight-colLeft, bandBottom-bandTop, l.mBandColor)
		}

		// Draw axis line (center of column)
		r.drawVLine(img, cx, chartTop, chartBottom, l.mAxisLineColor)

		// Current value
		var currentVal float64
		if i < len(animVals) {
			currentVal = animVals[i]
		} else {
			currentVal = axis.BandMin + (axis.BandMax-axis.BandMin)/2
		}

		valY := valToY(currentVal)

		// Determine if in range
		inRange := currentVal >= axis.BandMin && currentVal <= axis.BandMax

		// Point color
		ptColor := l.mInRangeColor
		if !inRange && l.mShowDeviation {
			ptColor = l.mOutOfRangeColor
		}

		// Hover effect
		hovered := l.mHoveredAxis == i

		// Draw value dot
		dotRadius := float32(5)
		if hovered {
			dotRadius = 7
		}
		if !inRange && l.mShowDeviation {
			// Alert ring
			r.drawCircleOutline(img, cx, valY, dotRadius+4, 1.5, l.mOutOfRangeColor)
		}
		r.fillCircle(img, cx, valY, dotRadius, ptColor)

		// Note: Value labels, axis labels, and range labels are now rendered via Fyne text objects
		// in positionTextObjects() for proper Unicode support
	}

	l.mImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// --- Drawing helpers ---

func (r *linearRangeRenderer) fillRect(img *image.NRGBA, x, y, w, h float32, c color.Color) {
	fillRectBlendPx(img, float64(x), float64(y), float64(w), float64(h), c)
}

func (r *linearRangeRenderer) drawVLine(img *image.NRGBA, x, y1, y2 float32, c color.Color) {
	drawVLinePx(img, float64(x), float64(y1), float64(y2), c)
}

func (r *linearRangeRenderer) drawHLine(img *image.NRGBA, x1, x2, y float32, c color.Color) {
	drawHLinePx(img, float64(x1), float64(x2), float64(y), c)
}

func (r *linearRangeRenderer) fillCircle(img *image.NRGBA, cx, cy, radius float32, c color.Color) {
	fillCircleBlendPx(img, float64(cx), float64(cy), float64(radius), c)
}

func (r *linearRangeRenderer) drawCircleOutline(img *image.NRGBA, cx, cy, radius float32, width float32, c color.Color) {
	drawCircleOutlineBlendPx(img, float64(cx), float64(cy), float64(radius), float64(width), c)
}

func (r *linearRangeRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *linearRangeRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *linearRangeRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *linearRangeRenderer) Destroy() {}

// --- Animation ---

func (l *LinearRange) initAnimValues() {
	newVals := make([]float64, len(l.mAxes))
	// Preserve current displayed values; initialize missing axes to their band midpoint
	for i := range l.mAxes {
		if i < len(l.mAnimValues) {
			newVals[i] = l.mAnimValues[i]
		} else if i < len(l.mStatus.Values) {
			newVals[i] = l.mStatus.Values[i]
		} else {
			newVals[i] = (l.mAxes[i].BandMin + l.mAxes[i].BandMax) / 2
		}
	}
	l.mAnimValues = newVals
}

// targetValuesForAxes returns the target value for each axis, falling back to the
// band midpoint for axes without a status reading.
func (l *LinearRange) targetValuesForAxes() []float64 {
	targets := make([]float64, len(l.mAxes))
	for i := range l.mAxes {
		if i < len(l.mStatus.Values) {
			targets[i] = l.mStatus.Values[i]
		} else {
			targets[i] = (l.mAxes[i].BandMin + l.mAxes[i].BandMax) / 2
		}
	}
	return targets
}

func (l *LinearRange) animateToValues() {
	l.initAnimValues()

	targetVals := l.targetValuesForAxes()

	l.mAnimMutex.Lock()
	if l.mAnimation != nil {
		l.mAnimation.Stop()
	}
	startVals := make([]float64, len(l.mAnimValues))
	copy(startVals, l.mAnimValues)
	l.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		l.mAnimMutex.Lock()
		for i := range l.mAxes {
			l.mAnimValues[i] = startVals[i] + float64(v)*(targetVals[i]-startVals[i])
		}
		l.mAnimMutex.Unlock()
		l.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	l.mAnimMutex.Lock()
	l.mAnimation = anim
	l.mAnimMutex.Unlock()
	anim.Start()
}

// --- Hover / Click ---

var (
	_ desktop.Hoverable = (*LinearRange)(nil)
	_ fyne.Tappable     = (*LinearRange)(nil)
)

// MouseIn implements desktop.Hoverable.
func (l *LinearRange) MouseIn(*desktop.MouseEvent) {
	l.Refresh()
}

// MouseOut implements desktop.Hoverable.
func (l *LinearRange) MouseOut() {
	l.mHoveredAxis = -1
	l.Refresh()
}

// MouseMoved implements desktop.Hoverable.
func (l *LinearRange) MouseMoved(e *desktop.MouseEvent) {
	l.updateHoveredAxis(e.Position)
}

// Tapped implements fyne.Tappable: it fires OnStatusClick for the column
// containing the click position.
func (l *LinearRange) Tapped(e *fyne.PointEvent) {
	l.statusClickAt(e.Position)
}

// Deprecated: Fyne v2 never dispatches MouseClicked — desktop.Mouseable is
// MouseDown/MouseUp and clicks arrive via fyne.Tappable (see Tapped, which
// fires OnStatusClick). Kept only for source compatibility; delegates to the
// same handler.
func (l *LinearRange) MouseClicked(e *desktop.MouseEvent) {
	l.statusClickAt(e.Position)
}

func (l *LinearRange) statusClickAt(pos fyne.Position) {
	axis := l.getAxisAtPosition(pos)
	if axis >= 0 && axis < len(l.mAxes) && l.OnStatusClick != nil {
		l.OnStatusClick(axis)
	}
}

func (l *LinearRange) updateHoveredAxis(pos fyne.Position) {
	axis := l.getAxisAtPosition(pos)
	if axis != l.mHoveredAxis {
		l.mHoveredAxis = axis
		l.Refresh()
	}
}

func (l *LinearRange) getAxisAtPosition(pos fyne.Position) int {
	if len(l.mAxes) == 0 {
		return -1
	}
	size := l.Size()
	if size.Width <= 0 {
		return -1
	}
	padLeft := float32(16)
	padRight := float32(16)
	if pos.X < padLeft || pos.X > size.Width-padRight {
		return -1
	}
	chartWidth := size.Width - padLeft - padRight
	colWidth := chartWidth / float32(len(l.mAxes))
	idx := int((pos.X - padLeft) / colWidth)
	if idx >= 0 && idx < len(l.mAxes) {
		return idx
	}
	return -1
}

// Refresh refreshes the widget.
func (l *LinearRange) Refresh() {
	l.BaseWidget.Refresh()
}
