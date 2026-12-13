// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// RangeRadarAxis represents a single axis (dimension) on the range radar chart.
// Each axis defines a full scale range [RangeMin, RangeMax] for normalization
// (so axes with different units fit the same chart), and a "typical" or "normal"
// operating band [BandMin, BandMax] drawn as a shaded ring.
type RangeRadarAxis struct {
	Label    string      // Axis label (dimension name)
	RangeMin float64     // Full scale minimum (axis base / center of chart)
	RangeMax float64     // Full scale maximum (axis tip / outer edge of chart)
	BandMin  float64     // Typical range minimum (normal lower bound)
	BandMax  float64     // Typical range maximum (normal upper bound)
	Color    color.Color // Axis label color (nil = default)
}

// RangeRadarStatus represents the current status reading on the range radar.
// Each value is compared against the corresponding axis's [BandMin, BandMax] band.
type RangeRadarStatus struct {
	Name   string      // Status name for legend
	Values []float64   // Current values per axis
	Color  color.Color // Line/point color when value is within range
}

// RangeRadar is a radar/spider chart where each axis has a min-max "typical" band,
// and a status line shows current readings. Deviations from normal ranges are
// visually highlighted, making it ideal for machinery instrumentation and
// multi-dimensional monitoring dashboards.
//
// Unlike RadarChart (which compares multiple series), RangeRadar focuses on
// showing how a single set of current values deviates from expected ranges.
type RangeRadar struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mAxes      []RangeRadarAxis
	mStatus    RangeRadarStatus // Current status reading (zero value = empty)
	mPublisher dataconnector.DataPublisher

	mTitle         string
	mShowBand      bool
	mShowGrid      bool
	mShowLabels    bool
	mShowValues    bool
	mShowDeviation bool
	mGridColor     color.Color
	mLabelColor    color.Color
	mBandColor     color.Color // Color of the normal range band
	mInColor       color.Color // Color for in-range points/line
	mOutColor      color.Color // Color for out-of-range points/line
	mLevels        int         // Number of concentric grid levels

	mAnimValues []float64 // Animated current values
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	mHoveredPoint int // Axis index currently hovered (-1 = none)
	mIsHovered    bool

	// Hovered point coordinates and value for tooltip rendering
	mHoveredPointX float64
	mHoveredPointY float64

	// Computed data points for hit detection (populated during render)
	mDataPoints []point2D

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mRadarImage *image.NRGBA

	// Fyne text objects for Unicode support
	mTitleText   *canvas.Text      // Chart title
	mAxisLabels  []*canvas.Text    // Axis name labels
	mRangeLabels []*canvas.Text    // Axis range labels (RangeMin-RangeMax)
	mValueLabels []*canvas.Text    // Value labels at data points
	mHoverText   *canvas.Text      // Hover tooltip value label (only when mShowValues is off)
	mHoverBG     *canvas.Rectangle // Hover tooltip background (opaque for readability)

	// Callback
	OnPointHover func(axisIndex int, value float64, inRange bool)
}

// NewRangeRadar creates a new RangeRadar widget.
func NewRangeRadar(title string) *RangeRadar {
	r := &RangeRadar{
		mTitle:         title,
		mShowBand:      true,
		mShowGrid:      true,
		mShowLabels:    true,
		mShowValues:    true,
		mShowDeviation: true,
		mGridColor:     theme.Color(theme.ColorNameInputBorder),
		mLabelColor:    theme.Color(theme.ColorNameForeground),
		mBandColor:     color.NRGBA{R: 100, G: 180, B: 100, A: 60}, // Semi-transparent green
		mInColor:       color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		mOutColor:      color.NRGBA{R: 255, G: 80, B: 80, A: 255}, // Red for deviations
		mLevels:        4,
		mHoveredPoint:  -1,
	}

	r.mBackground = canvas.NewRectangle(color.Transparent)
	r.mRadarImage = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	r.mCanvas = canvas.NewRaster(NewScalingRasterSource(&r.mRadarImage))

	// Initialize title text
	r.mTitleText = canvas.NewText(title, r.mLabelColor)
	r.mTitleText.Alignment = fyne.TextAlignCenter
	r.mTitleText.TextSize = 14

	// Pre-create axis labels for up to 12 axes (for Unicode support)
	r.mAxisLabels = make([]*canvas.Text, 12)
	r.mRangeLabels = make([]*canvas.Text, 12)
	for i := 0; i < 12; i++ {
		r.mAxisLabels[i] = canvas.NewText("", r.mLabelColor)
		r.mAxisLabels[i].Alignment = fyne.TextAlignCenter
		r.mAxisLabels[i].TextSize = 14
		r.mRangeLabels[i] = canvas.NewText("", r.mLabelColor)
		r.mRangeLabels[i].Alignment = fyne.TextAlignCenter
		r.mRangeLabels[i].TextSize = 12
	}

	// Pre-create value labels for up to 12 axes
	r.mValueLabels = make([]*canvas.Text, 12)
	for i := 0; i < 12; i++ {
		r.mValueLabels[i] = canvas.NewText("", r.mLabelColor)
		r.mValueLabels[i].Alignment = fyne.TextAlignCenter
		r.mValueLabels[i].TextSize = 12
	}

	// Hover tooltip value label + opaque background (hidden until a point is hovered with values hidden)
	r.mHoverBG = canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 230})
	r.mHoverBG.Hide()
	r.mHoverText = canvas.NewText("", r.mLabelColor)
	r.mHoverText.Alignment = fyne.TextAlignCenter
	r.mHoverText.TextSize = 11
	r.mHoverText.Hide()

	r.ExtendBaseWidget(r)
	return r
}

// SetAxes sets the axes (dimensions) for the radar chart.
// Each axis defines a full-scale [RangeMin, RangeMax] and a typical band [BandMin, BandMax].
// Empty or nil slices are handled gracefully.
func (r *RangeRadar) SetAxes(axes []RangeRadarAxis) {
	r.mAxes = axes
	r.initAnimValues()
	r.animateToValues()
}

// GetAxes returns the current axes.
func (r *RangeRadar) GetAxes() []RangeRadarAxis {
	return r.mAxes
}

// SetStatus sets the current status reading and animates to the new values.
// The Values slice must have the same length as the number of axes.
func (r *RangeRadar) SetStatus(status RangeRadarStatus) {
	r.mStatus = status
	r.initAnimValues()
	r.animateToValues()
}

// GetStatus returns the current status reading.
func (r *RangeRadar) GetStatus() RangeRadarStatus {
	return r.mStatus
}

// SetValues updates the current values directly (shorthand for SetStatus).
func (r *RangeRadar) SetValues(values []float64) {
	if r.mStatus.Name == "" {
		r.mStatus = RangeRadarStatus{Name: "Current", Values: values}
	} else {
		r.mStatus.Values = values
	}
	r.initAnimValues()
	r.animateToValues()
}

// AddAxis appends a new axis dimension.
func (r *RangeRadar) AddAxis(axis RangeRadarAxis) {
	r.mAxes = append(r.mAxes, axis)
	r.initAnimValues()
	r.animateToValues()
}

// RemoveAxis removes an axis by index.
func (r *RangeRadar) RemoveAxis(index int) {
	if index >= 0 && index < len(r.mAxes) {
		r.mAxes = append(r.mAxes[:index], r.mAxes[index+1:]...)
		r.initAnimValues()
		r.animateToValues()
	}
}

// SetValue sets a single value at the given axis index.
func (r *RangeRadar) SetValue(axisIndex int, value float64) {
	if axisIndex >= 0 && axisIndex < len(r.mStatus.Values) {
		r.mStatus.Values[axisIndex] = value
		r.animateToValues()
	}
}

// SetTitle sets the chart title.
func (r *RangeRadar) SetTitle(title string) {
	r.mTitle = title
	r.Refresh()
}

// SetShowBand toggles the normal range band visualization.
func (r *RangeRadar) SetShowBand(show bool) {
	r.mShowBand = show
	r.Refresh()
}

// SetShowGrid toggles the concentric grid lines.
func (r *RangeRadar) SetShowGrid(show bool) {
	r.mShowGrid = show
	r.Refresh()
}

// SetShowLabels toggles the axis dimension labels.
func (r *RangeRadar) SetShowLabels(show bool) {
	r.mShowLabels = show
	r.Refresh()
}

// SetShowValues toggles the numeric value labels on data points.
func (r *RangeRadar) SetShowValues(show bool) {
	r.mShowValues = show
	r.Refresh()
}

// SetShowDeviation toggles the deviation highlighting (out-of-range coloring).
func (r *RangeRadar) SetShowDeviation(show bool) {
	r.mShowDeviation = show
	r.Refresh()
}

// SetBandColor sets the color of the normal range band (semi-transparent fill).
func (r *RangeRadar) SetBandColor(c color.Color) {
	r.mBandColor = c
	r.Refresh()
}

// SetInRangeColor sets the color used for points/segments within the typical range.
func (r *RangeRadar) SetInRangeColor(c color.Color) {
	r.mInColor = c
	r.Refresh()
}

// SetOutOfRangeColor sets the color used for points/segments outside the typical range.
func (r *RangeRadar) SetOutOfRangeColor(c color.Color) {
	r.mOutColor = c
	r.Refresh()
}

// SetLevels sets the number of concentric grid levels.
func (r *RangeRadar) SetLevels(levels int) {
	r.mLevels = levels
	r.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (r *RangeRadar) SetPublisher(publisher dataconnector.DataPublisher) {
	if r.mPublisher != nil && r.mPublisher != publisher {
		r.mPublisher.RemoveListener(r)
	}
	r.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(r)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (r *RangeRadar) NewDataReader() bool {
	if !r.IsListening() {
		return false
	}
	r.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (r *RangeRadar) StopListening() {
	r.DataListenerBase.StopListening()
}

// MinSize returns the minimum size of the widget.
func (r *RangeRadar) MinSize() fyne.Size {
	return fyne.NewSize(350, 350)
}

// CreateRenderer returns a new renderer for the widget.
func (r *RangeRadar) CreateRenderer() fyne.WidgetRenderer {
	// Build list of all canvas objects including text
	objects := []fyne.CanvasObject{r.mBackground, r.mCanvas, r.mTitleText}
	for _, txt := range r.mAxisLabels {
		objects = append(objects, txt)
	}
	for _, txt := range r.mRangeLabels {
		objects = append(objects, txt)
	}
	for _, txt := range r.mValueLabels {
		objects = append(objects, txt)
	}
	objects = append(objects, r.mHoverBG, r.mHoverText)
	return &rangeRadarRenderer{
		widget:  r,
		objects: objects,
	}
}

// rangeRadarRenderer renders the RangeRadar widget.
type rangeRadarRenderer struct {
	widget  *RangeRadar
	objects []fyne.CanvasObject
}

func (r *rangeRadarRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.positionTextObjects(size)
	r.render(size)
}

// positionTextObjects positions all Fyne text objects for Unicode support.
// Text is rendered as separate canvas objects rather than in the raster image.
func (r *rangeRadarRenderer) positionTextObjects(size fyne.Size) {
	w := float64(size.Width)
	h := float64(size.Height)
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
		}
		r.widget.mHoverText.Hide()
		r.widget.mHoverBG.Hide()
		return
	}

	cx := w / 2
	cy := h / 2
	maxRadius := math.Min(w, h) / 2
	maxRadius -= 55

	// Position title (centered at top)
	r.widget.mTitleText.Text = r.widget.mTitle
	r.widget.mTitleText.Color = r.widget.mLabelColor
	r.widget.mTitleText.Resize(fyne.NewSize(float32(w), 20))
	r.widget.mTitleText.Move(fyne.NewPos(0, 2))

	// Position axis labels - text width estimation for centering
	// At TextSize 12, approx 7 pixels per character
	labelWidth := 80.0
	rangeWidth := 80.0
	// Shift labels upward by half their height for better centering on radar
	labelShiftUp := 10.0

	if r.widget.mShowLabels {
		for i := 0; i < numAxes && i < len(r.widget.mAxisLabels); i++ {
			angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2

			// Calculate offset based on angle
			labelOffset := 24.0
			if angle <= math.Pi/2+math.Pi/16 && angle >= math.Pi/2-math.Pi/16 {
				labelOffset = 10
			}
			if angle <= -math.Pi/2+math.Pi/16 && angle >= -math.Pi/2-math.Pi/16 {
				labelOffset = 20
			}

			lx := cx + math.Cos(angle)*(maxRadius+labelOffset)
			ly := cy + math.Sin(angle)*(maxRadius+labelOffset) - labelShiftUp

			// Position axis name label (centered - offset by half width)
			r.widget.mAxisLabels[i].Text = r.widget.mAxes[i].Label
			r.widget.mAxisLabels[i].Color = r.widget.mLabelColor
			r.widget.mAxisLabels[i].Move(fyne.NewPos(float32(lx-labelWidth/2), float32(ly)))
			r.widget.mAxisLabels[i].Resize(fyne.NewSize(float32(labelWidth), 18))

			// Position range label (centered below axis name) - use smart decimals
			rangeText := smartFormat(r.widget.mAxes[i].RangeMin, r.widget.mAxes[i].RangeMax, r.widget.mAxes[i].RangeMin) + "-" + smartFormat(r.widget.mAxes[i].RangeMin, r.widget.mAxes[i].RangeMax, r.widget.mAxes[i].RangeMax)
			r.widget.mRangeLabels[i].Text = rangeText
			r.widget.mRangeLabels[i].Color = r.widget.mLabelColor
			r.widget.mRangeLabels[i].Move(fyne.NewPos(float32(lx-rangeWidth/2), float32(ly)+18))
			r.widget.mRangeLabels[i].Resize(fyne.NewSize(float32(rangeWidth), 16))
		}
	}

	// Clear extra axis labels if axes reduced
	for i := numAxes; i < len(r.widget.mAxisLabels); i++ {
		r.widget.mAxisLabels[i].Text = ""
		r.widget.mRangeLabels[i].Text = ""
	}

	// Position value labels
	valLabelWidth := 40.0
	if r.widget.mShowValues && len(r.widget.mAnimValues) == numAxes {
		for i := 0; i < numAxes && i < len(r.widget.mValueLabels); i++ {
			angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
			valOffset := 16.0

			// Compute point position
			axisRange := r.widget.mAxes[i].RangeMax - r.widget.mAxes[i].RangeMin
			if axisRange <= 0 {
				axisRange = 100
			}
			fraction := (r.widget.mAnimValues[i] - r.widget.mAxes[i].RangeMin) / axisRange
			if fraction < 0 {
				fraction = 0
			}
			if fraction > 1 {
				fraction = 1
			}
			ptX := cx + math.Cos(angle)*maxRadius*fraction
			ptY := cy + math.Sin(angle)*maxRadius*fraction

			lx := ptX + math.Cos(angle)*valOffset
			ly := ptY + math.Sin(angle)*valOffset

			r.widget.mValueLabels[i].Text = strconv.FormatFloat(r.widget.mAnimValues[i], 'f', 1, 64)
			r.widget.mValueLabels[i].Color = r.widget.mLabelColor
			r.widget.mValueLabels[i].Move(fyne.NewPos(float32(lx-valLabelWidth/2), float32(ly)-6))
			r.widget.mValueLabels[i].Resize(fyne.NewSize(float32(valLabelWidth), 16))
		}
	}

	// Clear extra value labels
	for i := numAxes; i < len(r.widget.mValueLabels); i++ {
		r.widget.mValueLabels[i].Text = ""
	}

	// Position hover tooltip value label + opaque background (only when values are not already drawn)
	const hoverW = float32(40)
	const hoverH = float32(14)
	const hoverPad = float32(2)
	if r.widget.mShowValues {
		r.widget.mHoverText.Hide()
		r.widget.mHoverBG.Hide()
	} else if r.widget.mIsHovered && r.widget.mHoveredPoint >= 0 && r.widget.mHoveredPoint < numAxes && r.widget.mHoveredPoint < len(r.widget.mAnimValues) {
		ptX := r.widget.mHoveredPointX
		ptY := r.widget.mHoveredPointY
		valText := strconv.FormatFloat(r.widget.mAnimValues[r.widget.mHoveredPoint], 'f', 1, 64)
		textX := float32(ptX - 20)
		textY := float32(ptY - 28)

		r.widget.mHoverBG.FillColor = color.NRGBA{R: 30, G: 30, B: 30, A: 230}
		r.widget.mHoverBG.Move(fyne.NewPos(textX-hoverPad, textY-hoverPad))
		r.widget.mHoverBG.Resize(fyne.NewSize(hoverW+2*hoverPad, hoverH+2*hoverPad))
		r.widget.mHoverBG.Show()

		r.widget.mHoverText.Text = valText
		r.widget.mHoverText.Color = r.widget.mLabelColor
		r.widget.mHoverText.Move(fyne.NewPos(textX, textY))
		r.widget.mHoverText.Resize(fyne.NewSize(hoverW, hoverH))
		r.widget.mHoverText.Show()
	} else {
		r.widget.mHoverText.Hide()
		r.widget.mHoverBG.Hide()
	}
}

func (r *rangeRadarRenderer) render(size fyne.Size) {
	w := int(size.Width)
	h := int(size.Height)

	if w <= 0 || h <= 0 {
		return
	}

	numAxes := len(r.widget.mAxes)
	if numAxes == 0 || numAxes < 3 {
		return
	}

	img := ensureNRGBABounds(r.widget.mRadarImage, w, h)

	cx := float64(w) / 2
	cy := float64(h) / 2
	maxRadius := math.Min(float64(w), float64(h)) / 2
	maxRadius -= 55 // Reserve space for labels and clearance

	// Get animated values
	r.widget.mAnimMutex.Lock()
	animValues := make([]float64, len(r.widget.mAnimValues))
	copy(animValues, r.widget.mAnimValues)
	r.widget.mAnimMutex.Unlock()

	// Draw concentric grid (without labels - labels are now rendered via Fyne text objects)
	if r.widget.mShowGrid {
		r.drawGrid(img, cx, cy, maxRadius, numAxes, r.widget.mLevels, r.widget.mGridColor)
	}

	// Draw axes lines
	r.drawAxesLines(img, cx, cy, maxRadius, numAxes, r.widget.mGridColor)

	// Prepare data points storage for hit detection
	r.widget.mDataPoints = make([]point2D, numAxes)

	// Compute and store data points
	var inRange []bool
	if len(animValues) == numAxes && numAxes > 0 {
		for i := 0; i < numAxes; i++ {
			r.widget.mDataPoints[i] = r.pointAtAxis(cx, cy, maxRadius, i, numAxes, animValues[i], r.widget.mAxes[i])
		}
		inRange = make([]bool, numAxes)
		for i := 0; i < numAxes; i++ {
			inRange[i] = r.isInRange(animValues[i], r.widget.mAxes[i])
		}
	}

	// Draw the normal range band (filled polygon between Min and Max on each axis)
	if r.widget.mShowBand {
		r.drawBand(img, cx, cy, maxRadius, r.widget.mAxes, r.widget.mBandColor)
	}

	// Draw current status line and points
	if len(animValues) == numAxes && numAxes > 0 {
		r.drawStatus(img, cx, cy, maxRadius, animValues, r.widget.mAxes, r.widget.mStatus)
	}

	// Highlight the hovered point (the value label itself is rendered via Fyne text
	// in positionTextObjects for Unicode support)
	if r.widget.mIsHovered && r.widget.mHoveredPoint >= 0 && r.widget.mHoveredPoint < len(r.widget.mDataPoints) && r.widget.mHoveredPoint < len(animValues) && r.widget.mHoveredPoint < len(r.widget.mAxes) {
		ptX := r.widget.mHoveredPointX
		ptY := r.widget.mHoveredPointY
		inRangeVal := r.isInRange(animValues[r.widget.mHoveredPoint], r.widget.mAxes[r.widget.mHoveredPoint])

		r.drawCircle(img, ptX, ptY, 6, color.White)
		ptColor := r.widget.mInColor
		if !inRangeVal {
			ptColor = r.widget.mOutColor
		}
		r.drawCircle(img, ptX, ptY, 4, ptColor)
	}

	r.widget.mRadarImage = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// axisRange returns the scale range (RangeMax - RangeMin) for an axis, clamped > 0.
func (r *rangeRadarRenderer) axisRange(axis RangeRadarAxis) float64 {
	rng := axis.RangeMax - axis.RangeMin
	if rng <= 0 {
		return 100
	}
	return rng
}

// normalizeValue computes the fraction (0-1) of a value within the axis scale range.
// RangeMin maps to 0 (center), RangeMax maps to 1 (outer edge).
func (r *rangeRadarRenderer) normalizeValue(value float64, axis RangeRadarAxis) float64 {
	rng := r.axisRange(axis)
	frac := (value - axis.RangeMin) / rng
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	return frac
}

// pointAtAxis computes the 2D point on a given axis at a given value,
// normalized against that axis's [RangeMin, RangeMax] scale.
func (r *rangeRadarRenderer) pointAtAxis(cx, cy, maxRadius float64, axisIndex, numAxes int, value float64, axis RangeRadarAxis) point2D {
	frac := r.normalizeValue(value, axis)
	angle := math.Pi*2*float64(axisIndex)/float64(numAxes) - math.Pi/2
	return point2D{
		X: cx + math.Cos(angle)*maxRadius*frac,
		Y: cy + math.Sin(angle)*maxRadius*frac,
	}
}

// isInRange checks if a value is within the [BandMin, BandMax] band of an axis.
func (r *rangeRadarRenderer) isInRange(value float64, axis RangeRadarAxis) bool {
	return value >= axis.BandMin && value <= axis.BandMax
}

// drawGrid draws concentric polygon grid levels (no value labels, since axes have different units).
func (r *rangeRadarRenderer) drawGrid(img *image.NRGBA, cx, cy, maxRadius float64, numAxes, levels int, gridColor color.Color) {
	for level := 1; level <= levels; level++ {
		fraction := float64(level) / float64(levels)
		radius := maxRadius * fraction
		pts := make([]point2D, numAxes)
		for i := 0; i < numAxes; i++ {
			angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
			pts[i].X = cx + math.Cos(angle)*radius
			pts[i].Y = cy + math.Sin(angle)*radius
		}
		r.drawPolygonStroke(img, pts, gridColor, 1)
	}
}

// drawAxesLines draws lines from center to each axis endpoint.
func (r *rangeRadarRenderer) drawAxesLines(img *image.NRGBA, cx, cy, maxRadius float64, numAxes int, gridColor color.Color) {
	for i := 0; i < numAxes; i++ {
		angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
		endX := cx + math.Cos(angle)*maxRadius
		endY := cy + math.Sin(angle)*maxRadius
		r.drawLine(img, cx, cy, endX, endY, 1, gridColor)
	}
}

// drawBand draws the normal range band as a filled region between BandMin and BandMax on each axis.
// Each axis normalizes independently using its [RangeMin, RangeMax] scale, so axes with
// different units (e.g., Pa vs °C) fit the same chart correctly.
//
// Instead of a single ring polygon (which can have scanline fill gaps at the seam between
// the last and first axis), each band segment between two adjacent axes is drawn as a
// separate quadrilateral. This ensures all segments render without gaps.
func (r *rangeRadarRenderer) drawBand(img *image.NRGBA, cx, cy, maxRadius float64, axes []RangeRadarAxis, bandColor color.Color) {
	numAxes := len(axes)
	if numAxes < 3 {
		return
	}

	// Compute inner (BandMin) and outer (BandMax) points for each axis
	innerPts := make([]point2D, numAxes)
	outerPts := make([]point2D, numAxes)

	for i, axis := range axes {
		innerPts[i] = r.pointAtAxis(cx, cy, maxRadius, i, numAxes, axis.BandMin, axis)
		outerPts[i] = r.pointAtAxis(cx, cy, maxRadius, i, numAxes, axis.BandMax, axis)
	}

	// Draw each band segment as a quadrilateral: outer_i → outer_next → inner_next → inner_i
	// This avoids scanline fill gaps at the seam between the last and first axis.
	for i := 0; i < numAxes; i++ {
		next := (i + 1) % numAxes
		quad := []point2D{
			outerPts[i],    // outer point on axis i
			outerPts[next], // outer point on next axis
			innerPts[next], // inner point on next axis
			innerPts[i],    // inner point on axis i
		}
		r.fillPolygon(img, quad, bandColor)
	}
}

// drawStatus draws the current status line and points, with deviation highlighting.
// Value labels are no longer drawn here - they are rendered via Fyne text objects in positionTextObjects.
func (r *rangeRadarRenderer) drawStatus(img *image.NRGBA, cx, cy, maxRadius float64, values []float64, axes []RangeRadarAxis, status RangeRadarStatus) {
	numAxes := len(axes)
	if numAxes != len(values) {
		return
	}

	// Compute all points (each axis normalizes independently)
	points := make([]point2D, numAxes)
	inRange := make([]bool, numAxes)

	for i := 0; i < numAxes; i++ {
		points[i] = r.pointAtAxis(cx, cy, maxRadius, i, numAxes, values[i], axes[i])
		inRange[i] = r.isInRange(values[i], axes[i])
	}

	// Determine status line color
	lineColor := status.Color
	if lineColor == nil {
		lineColor = r.widget.mInColor
	}

	// Draw line segments, coloring each segment based on endpoint deviation
	if r.widget.mShowDeviation {
		for i := 0; i < numAxes; i++ {
			next := (i + 1) % numAxes
			segColor := lineColor
			if !inRange[i] || !inRange[next] {
				segColor = r.widget.mOutColor
			}
			r.drawLine(img, points[i].X, points[i].Y, points[next].X, points[next].Y, 2, segColor)
		}
	} else {
		// Draw uniform line
		r.drawPolygonStroke(img, points, lineColor, 2)
	}

	// Draw data points with deviation coloring
	for i := 0; i < numAxes; i++ {
		ptColor := lineColor
		radius := float64(3)

		if r.widget.mShowDeviation {
			if inRange[i] {
				ptColor = r.widget.mInColor
			} else {
				ptColor = r.widget.mOutColor
				radius = 5 // Larger marker for out-of-range
			}
		}

		// Highlight hovered point
		if r.widget.mHoveredPoint == i {
			radius += 2
		}

		r.drawCircle(img, points[i].X, points[i].Y, radius, ptColor)
	}

	// Note: Value labels are now rendered via Fyne text objects in positionTextObjects()
	// This ensures proper Unicode support instead of bitmap fonts
}

// --- Drawing helpers ---

// fillPolygon fills a polygon using scanline algorithm with alpha blending.
func (r *rangeRadarRenderer) fillPolygon(img *image.NRGBA, points []point2D, c color.Color) {
	if len(points) < 3 {
		return
	}

	bounds := img.Bounds()
	minY := points[0].Y
	maxY := points[0].Y
	for _, p := range points {
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}

	yMin := int(minY)
	yMax := int(maxY)
	if yMin < bounds.Min.Y {
		yMin = bounds.Min.Y
	}
	if yMax >= bounds.Max.Y {
		yMax = bounds.Max.Y - 1
	}

	for y := yMin; y <= yMax; y++ {
		intersects := r.lineIntersections(points, float64(y))
		if len(intersects) < 2 {
			continue
		}
		sort.Float64s(intersects)
		for i := 0; i+1 < len(intersects); i += 2 {
			x1 := int(intersects[i])
			x2 := int(intersects[i+1])
			for x := x1; x <= x2; x++ {
				if x >= bounds.Min.X && x < bounds.Max.X && y >= bounds.Min.Y && y < bounds.Max.Y {
					r.blendPixel(img, x, y, c)
				}
			}
		}
	}
}

// lineIntersections finds x-intersections of polygon edges with a horizontal line at y.
func (r *rangeRadarRenderer) lineIntersections(points []point2D, y float64) []float64 {
	var intersects []float64
	n := len(points)
	for i := 0; i < n; i++ {
		p1 := points[i]
		p2 := points[(i+1)%n]
		if (p1.Y > y && p2.Y <= y) || (p2.Y > y && p1.Y <= y) {
			if p2.Y != p1.Y {
				t := (y - p1.Y) / (p2.Y - p1.Y)
				x := p1.X + t*(p2.X-p1.X)
				intersects = append(intersects, x)
			}
		}
	}
	return intersects
}

// drawPolygonStroke draws the outline of a polygon.
func (r *rangeRadarRenderer) drawPolygonStroke(img *image.NRGBA, points []point2D, c color.Color, width float64) {
	if len(points) < 2 {
		return
	}
	n := len(points)
	for i := 0; i < n; i++ {
		p1 := points[i]
		p2 := points[(i+1)%n]
		r.drawLine(img, p1.X, p1.Y, p2.X, p2.Y, width, c)
	}
}

// drawLine draws a line with a given width.
func (r *rangeRadarRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, width float64, c color.Color) {
	drawLinePx(img, x1, y1, x2, y2, width, c)
}

// drawCircle draws a filled circle.
func (r *rangeRadarRenderer) drawCircle(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	fillCirclePx(img, cx, cy, radius, c)
}

// blendPixel blends a color onto an existing pixel using alpha compositing.
func (r *rangeRadarRenderer) blendPixel(img *image.NRGBA, x, y int, c color.Color) {
	blendPixelPx(img, x, y, c)
}

func (r *rangeRadarRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *rangeRadarRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *rangeRadarRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *rangeRadarRenderer) Destroy() {}

// initAnimValues initializes the animated values slice, sized to match the number
// of axes. Existing displayed values are preserved so transitions animate smoothly;
// new or missing axes fall back to their band midpoint.
func (r *RangeRadar) initAnimValues() {
	targetLen := len(r.mAxes)
	newVals := make([]float64, targetLen)
	for i := 0; i < targetLen; i++ {
		if i < len(r.mAnimValues) {
			newVals[i] = r.mAnimValues[i]
		} else if i < len(r.mStatus.Values) {
			newVals[i] = r.mStatus.Values[i]
		} else {
			newVals[i] = (r.mAxes[i].BandMin + r.mAxes[i].BandMax) / 2
		}
	}
	r.mAnimValues = newVals
}

// targetValuesForAxes returns the target value for each axis from the current status,
// falling back to the band midpoint for axes without a status reading.
func (r *RangeRadar) targetValuesForAxes() []float64 {
	targets := make([]float64, len(r.mAxes))
	for i := range r.mAxes {
		if i < len(r.mStatus.Values) {
			targets[i] = r.mStatus.Values[i]
		} else {
			targets[i] = (r.mAxes[i].BandMin + r.mAxes[i].BandMax) / 2
		}
	}
	return targets
}

// animateToValues starts a smooth animation to the current status values.
func (r *RangeRadar) animateToValues() {
	r.initAnimValues()

	targetValues := r.targetValuesForAxes()

	r.mAnimMutex.Lock()
	if r.mAnimation != nil {
		r.mAnimation.Stop()
	}
	startValues := make([]float64, len(r.mAnimValues))
	copy(startValues, r.mAnimValues)
	r.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		r.mAnimMutex.Lock()
		for i := range targetValues {
			r.mAnimValues[i] = startValues[i] + float64(v)*(targetValues[i]-startValues[i])
		}
		r.mAnimMutex.Unlock()
		r.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	r.mAnimMutex.Lock()
	r.mAnimation = anim
	r.mAnimMutex.Unlock()
	anim.Start()
}

// Refresh refreshes the widget.
func (r *RangeRadar) Refresh() {
	r.BaseWidget.Refresh()
}

var _ desktop.Hoverable = (*RangeRadar)(nil)

// MouseIn implements desktop.Hoverable.
func (r *RangeRadar) MouseIn(*desktop.MouseEvent) {
	r.mIsHovered = false
}

// MouseMoved implements desktop.Hoverable.
func (r *RangeRadar) MouseMoved(e *desktop.MouseEvent) {
	r.handleMouseMove(e.Position)
}

// MouseOut implements desktop.Hoverable.
func (r *RangeRadar) MouseOut() {
	r.handleMouseOut()
}

// handleMouseMove handles mouse movement for data point hit detection.
func (r *RangeRadar) handleMouseMove(pos fyne.Position) {
	r.mHoveredPoint = -1
	r.mIsHovered = false

	hitRadius := 10.0 // pixels

	for pi, pt := range r.mDataPoints {
		if pi >= len(r.mAxes) || pi >= len(r.mStatus.Values) {
			// Stale render points (axes/status changed after the last paint)
			// have no backing axis or value: not hittable.
			continue
		}
		dx := float64(pos.X) - pt.X
		dy := float64(pos.Y) - pt.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist <= hitRadius {
			r.mHoveredPoint = pi
			r.mIsHovered = true
			r.mHoveredPointX = pt.X
			r.mHoveredPointY = pt.Y
			// Fire callback if set
			if r.OnPointHover != nil {
				inRange := r.mAxes[pi].BandMin <= r.mStatus.Values[pi] && r.mStatus.Values[pi] <= r.mAxes[pi].BandMax
				r.OnPointHover(pi, r.mStatus.Values[pi], inRange)
			}
			r.Refresh()
			return
		}
	}
}

// handleMouseOut clears the hover state when the cursor leaves the widget.
func (r *RangeRadar) handleMouseOut() {
	if r.mIsHovered || r.mHoveredPoint >= 0 {
		r.mIsHovered = false
		r.mHoveredPoint = -1
		r.Refresh()
	}
}
