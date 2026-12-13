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

// RadarAxis represents a single axis (dimension) on the radar chart.
type RadarAxis struct {
	Label string      // Axis label
	Min   float64     // Minimum value for this axis (default 0)
	Max   float64     // Maximum value for this axis
	Color color.Color // Axis label color
	Ticks int         // Number of grid ticks (0 = default)
}

// RadarSeries represents a data series (polygon) on the radar chart.
type RadarSeries struct {
	Name    string      // Series name for legend
	Values  []float64   // Values per axis
	Fill    color.Color // Polygon fill color
	Stroke  color.Color // Polygon stroke color
	Opacity float64     // Fill opacity 0.0-1.0 (default 0.02). Set to 0 for no fill (fully transparent).
}

// RadarChart is a radar/spider chart widget for multi-dimensional data comparison.
// Supports multiple overlaid series, animated transitions, grid, and legend.
type RadarChart struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mAxes      []RadarAxis
	mSeries    []RadarSeries
	mPublisher dataconnector.DataPublisher

	mTitle       string
	mShowGrid    bool
	mShowLabels  bool
	mShowLegend  bool
	mShowValues  bool
	mGridColor   color.Color
	mLabelColor  color.Color
	mLegendColor color.Color
	mLevels      int // Number of concentric grid levels

	mAnimValues [][]float64 // Per-series animated values
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	mHoveredSeries int
	mHoveredPoint  int // axis index
	mIsHovered     bool

	// Hovered point coordinates and value for tooltip rendering
	mHoveredPointX float64
	mHoveredPointY float64
	mHoveredValue  float64

	// Computed data points for hit detection (populated during render)
	mDataPoints [][]point2D // mSeries[i][axis] = point2D

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mRadarImage *image.NRGBA

	// Fyne text objects for Unicode support
	mTitleText   *canvas.Text
	mAxisLabels  []*canvas.Text      // Axis name labels
	mRangeLabels []*canvas.Text      // Axis range labels (Min-Max)
	mValueLabels []*canvas.Text      // Value labels at data points
	mLegendItems []*canvas.Text      // Legend text items
	mLegendBoxes []*canvas.Rectangle // Colored boxes for legend (one per series)
	mHoverText   *canvas.Text        // Hover tooltip value label
	mHoverBG     *canvas.Rectangle   // Hover tooltip background (opaque for readability)
}

// NewRadarChart creates a new RadarChart widget.
func NewRadarChart(title string) *RadarChart {
	r := &RadarChart{
		mTitle:         title,
		mShowGrid:      true,
		mShowLabels:    true,
		mShowLegend:    true,
		mShowValues:    false,
		mGridColor:     theme.Color(theme.ColorNameInputBorder),
		mLabelColor:    theme.Color(theme.ColorNameForeground),
		mLegendColor:   theme.Color(theme.ColorNameForeground),
		mLevels:        4,
		mHoveredSeries: -1,
		mHoveredPoint:  -1,
		mIsHovered:     false,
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

	// Pre-create legend items for up to 6 series
	r.mLegendItems = make([]*canvas.Text, 6)
	for i := 0; i < 6; i++ {
		r.mLegendItems[i] = canvas.NewText("", r.mLegendColor)
		r.mLegendItems[i].Alignment = fyne.TextAlignLeading
		r.mLegendItems[i].TextSize = 12
	}

	// Pre-create legend color boxes for up to 6 series
	r.mLegendBoxes = make([]*canvas.Rectangle, 6)
	for i := 0; i < 6; i++ {
		r.mLegendBoxes[i] = canvas.NewRectangle(color.Transparent)
	}

	// Hover tooltip value label + opaque background (hidden until a point is hovered)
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
// Empty or nil slices are handled gracefully - the chart will show empty state.
func (r *RadarChart) SetAxes(axes []RadarAxis) {
	r.mAxes = axes
	// Reset series values to match axis count
	for i := range r.mSeries {
		if len(axes) == 0 {
			r.mSeries[i].Values = []float64{}
		} else {
			newVals := make([]float64, len(axes))
			copyLen := min(len(r.mSeries[i].Values), len(axes))
			copy(newVals, r.mSeries[i].Values[:copyLen])
			r.mSeries[i].Values = newVals
		}
	}
	r.initAnimValues()
	r.animateToValues()
}

// GetAxes returns the current axes.
func (r *RadarChart) GetAxes() []RadarAxis {
	return r.mAxes
}

// SetSeries sets all data series.
// Empty or nil series slices are handled gracefully.
func (r *RadarChart) SetSeries(series []RadarSeries) {
	r.mSeries = series
	r.initAnimValues()
	r.animateToValues()
}

// GetSeries returns the current series.
func (r *RadarChart) GetSeries() []RadarSeries {
	return r.mSeries
}

// AddSeries appends a new data series.
func (r *RadarChart) AddSeries(s RadarSeries) {
	r.mSeries = append(r.mSeries, s)
	r.initAnimValues()
	r.animateToValues()
}

// RemoveSeries removes a series by index.
func (r *RadarChart) RemoveSeries(index int) {
	if index >= 0 && index < len(r.mSeries) {
		r.mSeries = append(r.mSeries[:index], r.mSeries[index+1:]...)
		r.mAnimValues = append(r.mAnimValues[:index], r.mAnimValues[index+1:]...)
		r.animateToValues()
	}
}

// SetValue sets a value for a specific series and axis.
// Out-of-range series/axis indices, and axes beyond the end of the series'
// Values slice, are ignored (a series may legally hold fewer values than
// there are axes).
func (r *RadarChart) SetValue(seriesIndex, axisIndex int, value float64) {
	if seriesIndex >= 0 && seriesIndex < len(r.mSeries) &&
		axisIndex >= 0 && axisIndex < len(r.mAxes) &&
		axisIndex < len(r.mSeries[seriesIndex].Values) {
		r.mSeries[seriesIndex].Values[axisIndex] = value
		r.animateToValues()
	}
}

// SetTitle sets the chart title.
func (r *RadarChart) SetTitle(title string) {
	r.mTitle = title
	r.Refresh()
}

// SetShowGrid toggles the grid lines.
func (r *RadarChart) SetShowGrid(show bool) {
	r.mShowGrid = show
	r.Refresh()
}

// SetShowLabels toggles the axis labels.
func (r *RadarChart) SetShowLabels(show bool) {
	r.mShowLabels = show
	r.Refresh()
}

// SetShowLegend toggles the legend.
func (r *RadarChart) SetShowLegend(show bool) {
	r.mShowLegend = show
	r.Refresh()
}

// SetShowValues toggles the value labels on data points.
func (r *RadarChart) SetShowValues(show bool) {
	r.mShowValues = show
	r.Refresh()
}

// SetLevels sets the number of concentric grid levels.
func (r *RadarChart) SetLevels(levels int) {
	r.mLevels = levels
	r.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (r *RadarChart) SetPublisher(publisher dataconnector.DataPublisher) {
	if r.mPublisher != nil && r.mPublisher != publisher {
		r.mPublisher.RemoveListener(r)
	}
	r.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(r)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (r *RadarChart) NewDataReader() bool {
	if !r.IsListening() {
		return false
	}
	r.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (r *RadarChart) StopListening() {
	r.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (r *RadarChart) MinSize() fyne.Size {
	return fyne.NewSize(350, 350)
}

// CreateRenderer returns the renderer.
func (r *RadarChart) CreateRenderer() fyne.WidgetRenderer {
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
	for _, txt := range r.mLegendItems {
		objects = append(objects, txt)
	}
	for _, box := range r.mLegendBoxes {
		objects = append(objects, box)
	}
	objects = append(objects, r.mHoverBG, r.mHoverText)
	return &radarChartRenderer{
		widget:  r,
		objects: objects,
	}
}

// radarChartRenderer renders the RadarChart widget.
type radarChartRenderer struct {
	widget  *RadarChart
	objects []fyne.CanvasObject
}

func (r *radarChartRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.positionTextObjects(size)
	r.render(size)
}

// positionTextObjects positions all Fyne text objects for Unicode support.
// Text is rendered as separate canvas objects rather than in the raster image.
func (r *radarChartRenderer) positionTextObjects(size fyne.Size) {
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
		for i := range r.widget.mLegendItems {
			r.widget.mLegendItems[i].Text = ""
		}
		for i := range r.widget.mLegendBoxes {
			r.widget.mLegendBoxes[i].Hide()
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
			rangeText := smartFormat(r.widget.mAxes[i].Min, r.widget.mAxes[i].Max, r.widget.mAxes[i].Min) + "-" + smartFormat(r.widget.mAxes[i].Min, r.widget.mAxes[i].Max, r.widget.mAxes[i].Max)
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

	// Position value labels (only for single series)
	valLabelWidth := 40.0
	if r.widget.mShowValues && len(r.widget.mSeries) <= 1 && len(r.widget.mSeries) > 0 && len(r.widget.mAnimValues) > 0 {
		si := 0
		if si < len(r.widget.mAnimValues) {
			animValues := r.widget.mAnimValues[si]
			for i := 0; i < numAxes && i < len(animValues) && i < len(r.widget.mValueLabels); i++ {
				angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
				valOffset := 16.0

				// Compute point position
				axisRange := r.widget.mAxes[i].Max - r.widget.mAxes[i].Min
				if axisRange <= 0 {
					axisRange = 100
				}
				fraction := (animValues[i] - r.widget.mAxes[i].Min) / axisRange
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

				r.widget.mValueLabels[i].Text = strconv.FormatFloat(animValues[i], 'f', 1, 64)
				r.widget.mValueLabels[i].Color = r.widget.mLabelColor
				r.widget.mValueLabels[i].Move(fyne.NewPos(float32(lx-valLabelWidth/2), float32(ly)-6))
				r.widget.mValueLabels[i].Resize(fyne.NewSize(float32(valLabelWidth), 16))
			}
		}
	}

	// Clear extra value labels
	for i := numAxes; i < len(r.widget.mValueLabels); i++ {
		r.widget.mValueLabels[i].Text = ""
	}

	// Position legend
	legendItemWidth := 80.0
	boxSize := float32(10) // Size of the color box
	if r.widget.mShowLegend && len(r.widget.mSeries) > 0 {
		gap := 10.0
		totalWidth := float64(len(r.widget.mSeries))*(legendItemWidth+gap) - gap
		startX := w/2 - totalWidth/2
		legendY := h - 25

		for i := 0; i < len(r.widget.mSeries) && i < len(r.widget.mLegendItems); i++ {
			x := startX + float64(i)*(legendItemWidth+gap)
			name := r.widget.mSeries[i].Name
			if name == "" {
				name = "Series " + strconv.Itoa(i+1)
			}

			// Position color box
			fillColor := r.widget.mSeries[i].Fill
			if fillColor == nil {
				fillColor = defaultSeriesColor(i)
			}
			r.widget.mLegendBoxes[i].FillColor = fillColor
			r.widget.mLegendBoxes[i].Resize(fyne.NewSize(boxSize, boxSize))
			r.widget.mLegendBoxes[i].Move(fyne.NewPos(float32(x), float32(legendY)+3))
			r.widget.mLegendBoxes[i].Show()

			// Position legend text item
			r.widget.mLegendItems[i].Text = name
			r.widget.mLegendItems[i].Color = r.widget.mLegendColor
			r.widget.mLegendItems[i].Move(fyne.NewPos(float32(x)+14, float32(legendY)))
			r.widget.mLegendItems[i].Resize(fyne.NewSize(float32(legendItemWidth-14), 14))
		}
	}

	// Clear extra legend items
	for i := len(r.widget.mSeries); i < len(r.widget.mLegendItems); i++ {
		r.widget.mLegendItems[i].Text = ""
	}
	// Hide extra legend boxes
	for i := len(r.widget.mSeries); i < len(r.widget.mLegendBoxes); i++ {
		r.widget.mLegendBoxes[i].Hide()
	}

	// Position hover tooltip value label + opaque background
	const hoverW = float32(40)
	const hoverH = float32(14)
	const hoverPad = float32(2)
	if r.widget.mIsHovered && r.widget.mHoveredSeries >= 0 && r.widget.mHoveredPoint >= 0 {
		ptX := r.widget.mHoveredPointX
		ptY := r.widget.mHoveredPointY
		textX := float32(ptX - 20)
		textY := float32(ptY - 28)

		r.widget.mHoverBG.FillColor = color.NRGBA{R: 30, G: 30, B: 30, A: 230}
		r.widget.mHoverBG.Move(fyne.NewPos(textX-hoverPad, textY-hoverPad))
		r.widget.mHoverBG.Resize(fyne.NewSize(hoverW+2*hoverPad, hoverH+2*hoverPad))
		r.widget.mHoverBG.Show()

		r.widget.mHoverText.Text = strconv.FormatFloat(r.widget.mHoveredValue, 'f', 1, 64)
		r.widget.mHoverText.Color = r.widget.mLabelColor
		r.widget.mHoverText.Move(fyne.NewPos(textX, textY))
		r.widget.mHoverText.Resize(fyne.NewSize(hoverW, hoverH))
		r.widget.mHoverText.Show()
	} else {
		r.widget.mHoverText.Hide()
		r.widget.mHoverBG.Hide()
	}
}

func (r *radarChartRenderer) render(size fyne.Size) {
	w := int(size.Width)
	h := int(size.Height)
	// Guard against empty data and invalid dimensions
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
	// Reserve space for labels and legend clearance
	maxRadius -= 55

	// Get animated values
	r.widget.mAnimMutex.Lock()
	animValues := make([][]float64, len(r.widget.mAnimValues))
	for i, v := range r.widget.mAnimValues {
		av := make([]float64, len(v))
		copy(av, v)
		animValues[i] = av
	}
	r.widget.mAnimMutex.Unlock()

	// Draw grid (without labels - labels are now rendered via Fyne text objects)
	if r.widget.mShowGrid {
		r.drawGridWithoutLabels(img, cx, cy, maxRadius, numAxes, r.widget.mLevels, r.widget.mGridColor)
	}

	// Draw axes lines
	r.drawAxesLines(img, cx, cy, maxRadius, numAxes, r.widget.mGridColor)

	// Prepare data points storage for hit detection
	r.widget.mDataPoints = make([][]point2D, len(r.widget.mSeries))

	// Draw series
	for si, series := range r.widget.mSeries {
		vals := animValues[si]
		if len(vals) != numAxes {
			continue
		}

		// Compute polygon points
		points := r.computePoints(cx, cy, maxRadius, vals, r.widget.mAxes)

		// Store points for hit detection
		r.widget.mDataPoints[si] = points

		// Resolve fill color (used for both fill and stroke fallback)
		fillColor := series.Fill
		if fillColor == nil {
			fillColor = defaultSeriesColor(si)
		}

		// Fill polygon (only if opacity > 0, i.e., user wants a fill)
		opacity := series.Opacity
		if opacity > 0 {
			fillWithAlpha := r.withAlpha(fillColor, opacity)
			r.fillPolygon(img, points, fillWithAlpha)
		}

		// Stroke polygon
		strokeColor := series.Stroke
		if strokeColor == nil {
			strokeColor = fillColor
		}
		r.drawPolygonStroke(img, points, strokeColor, 2)

		// Draw data points
		for pi := range points {
			r.drawCircle(img, points[pi].X, points[pi].Y, 3, strokeColor)
		}
	}

	// Highlight the hovered point (the value label itself is rendered via Fyne text
	// in positionTextObjects for Unicode support)
	if r.widget.mIsHovered && r.widget.mHoveredSeries >= 0 && r.widget.mHoveredPoint >= 0 {
		ptX := r.widget.mHoveredPointX
		ptY := r.widget.mHoveredPointY

		r.drawCircle(img, ptX, ptY, 6, color.White)
		r.drawCircle(img, ptX, ptY, 4, r.widget.mLabelColor)
	}

	r.widget.mRadarImage = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// point2D represents a 2D point.
type point2D struct {
	X, Y float64
}

// computePoints calculates the polygon vertices for a set of values.
// Each axis uses its own Min/Max range for normalization, so values are
// mapped as: fraction = (val - axis.Min) / (axis.Max - axis.Min).
// This allows each axis to have an independent scale, making changes
// visible even when absolute values differ greatly between axes
// (e.g., pressure 130000-150000 Pa vs temperature 20-80 °C).
func (r *radarChartRenderer) computePoints(cx, cy, maxRadius float64, values []float64, axes []RadarAxis) []point2D {
	numAxes := len(axes)
	points := make([]point2D, numAxes)
	for i, val := range values {
		minVal := axes[i].Min
		maxVal := axes[i].Max
		rangeVal := maxVal - minVal
		if rangeVal <= 0 {
			// Degenerate: fall back to 0-100 scale
			minVal = 0
			rangeVal = 100
		}
		fraction := (val - minVal) / rangeVal
		if fraction > 1 {
			fraction = 1
		}
		if fraction < 0 {
			fraction = 0
		}
		angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
		points[i].X = cx + math.Cos(angle)*maxRadius*float64(fraction)
		points[i].Y = cy + math.Sin(angle)*maxRadius*float64(fraction)
	}
	return points
}

// drawGridWithoutLabels draws concentric polygon grid levels without labels.
// Labels are rendered via Fyne text objects for Unicode support.
func (r *radarChartRenderer) drawGridWithoutLabels(img *image.NRGBA, cx, cy, maxRadius float64, numAxes, levels int, gridColor color.Color) {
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
func (r *radarChartRenderer) drawAxesLines(img *image.NRGBA, cx, cy, maxRadius float64, numAxes int, gridColor color.Color) {
	for i := 0; i < numAxes; i++ {
		angle := math.Pi*2*float64(i)/float64(numAxes) - math.Pi/2
		endX := cx + math.Cos(angle)*maxRadius
		endY := cy + math.Sin(angle)*maxRadius
		r.drawLine(img, cx, cy, endX, endY, 1, gridColor)
	}
}

// fillPolygon fills a polygon using scanline algorithm.
func (r *radarChartRenderer) fillPolygon(img *image.NRGBA, points []point2D, c color.Color) {
	if len(points) < 3 {
		return
	}

	bounds := img.Bounds()

	// Find bounding box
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
		// Find intersections
		intersects := r.lineIntersections(points, float64(y))
		if len(intersects) < 2 {
			continue
		}
		// Sort
		r.sortFloats(intersects)
		// Fill pairs with alpha blending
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

// lineIntersections finds x-intersections of a polygon with a horizontal line at y.
func (r *radarChartRenderer) lineIntersections(points []point2D, y float64) []float64 {
	var intersections []float64
	n := len(points)
	for i := 0; i < n; i++ {
		p1 := points[i]
		p2 := points[(i+1)%n]

		if (p1.Y > y && p2.Y <= y) || (p2.Y > y && p1.Y <= y) {
			if p2.Y != p1.Y {
				t := (y - p1.Y) / (p2.Y - p1.Y)
				x := p1.X + t*(p2.X-p1.X)
				intersections = append(intersections, x)
			}
		}
	}
	return intersections
}

// sortFloats sorts a float slice in place using the standard library.
func (r *radarChartRenderer) sortFloats(a []float64) {
	sort.Float64s(a)
}

// drawPolygonStroke draws the stroke of a polygon.
func (r *radarChartRenderer) drawPolygonStroke(img *image.NRGBA, points []point2D, c color.Color, width float64) {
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

// drawLine draws a line with width.
func (r *radarChartRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, width float64, c color.Color) {
	drawLinePx(img, x1, y1, x2, y2, width, c)
}

// drawCircle draws a filled circle.
func (r *radarChartRenderer) drawCircle(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	fillCirclePx(img, cx, cy, radius, c)
}

// withAlpha applies an alpha opacity to a color.
func (r *radarChartRenderer) withAlpha(c color.Color, alpha float64) color.Color {
	rr, gg, bb, aa := c.RGBA()
	// Fix: Properly convert alpha from 0x0000-0xFFFF to 0-255
	// Use full precision to avoid losing low alpha values
	a := uint8(float64(aa>>8) * alpha)
	return color.NRGBA{
		R: uint8(rr >> 8),
		G: uint8(gg >> 8),
		B: uint8(bb >> 8),
		A: a,
	}
}

// blendPixel blends a color onto an existing pixel using alpha compositing.
func (r *radarChartRenderer) blendPixel(img *image.NRGBA, x, y int, c color.Color) {
	blendPixelPx(img, x, y, c)
}

func (r *radarChartRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *radarChartRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *radarChartRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *radarChartRenderer) Destroy() {}

// initAnimValues initializes the animated values array.
func (r *RadarChart) initAnimValues() {
	newVals := make([][]float64, len(r.mSeries))
	for i := range r.mSeries {
		newVals[i] = make([]float64, len(r.mAxes))
	}
	// Copy existing values where possible
	copyLen := len(r.mAnimValues)
	if copyLen > len(newVals) {
		copyLen = len(newVals)
	}
	for i := 0; i < copyLen; i++ {
		valCopyLen := len(r.mAnimValues[i])
		if valCopyLen > len(newVals[i]) {
			valCopyLen = len(newVals[i])
		}
		copy(newVals[i], r.mAnimValues[i][:valCopyLen])
	}
	r.mAnimValues = newVals
}

// animateToValues animates all series to their target values.
func (r *RadarChart) animateToValues() {
	r.mAnimMutex.Lock()
	if r.mAnimation != nil {
		r.mAnimation.Stop()
	}

	targetValues := make([][]float64, len(r.mSeries))
	startValues := make([][]float64, len(r.mSeries))
	for i, s := range r.mSeries {
		targetValues[i] = make([]float64, len(s.Values))
		copy(targetValues[i], s.Values)
		if i < len(r.mAnimValues) {
			startValues[i] = make([]float64, len(r.mAnimValues[i]))
			copy(startValues[i], r.mAnimValues[i])
		} else {
			startValues[i] = make([]float64, len(s.Values))
		}
	}

	// Ensure anim values match
	r.initAnimValues()
	r.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		r.mAnimMutex.Lock()
		for i := range r.mSeries {
			for j := range r.mSeries[i].Values {
				r.mAnimValues[i][j] = startValues[i][j] + float64(v)*(targetValues[i][j]-startValues[i][j])
			}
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
func (r *RadarChart) Refresh() {
	r.BaseWidget.Refresh()
}

var _ desktop.Hoverable = (*RadarChart)(nil)

// MouseIn implements desktop.Hoverable.
func (r *RadarChart) MouseIn(*desktop.MouseEvent) {
	r.mIsHovered = false
}

// MouseMoved implements desktop.Hoverable.
func (r *RadarChart) MouseMoved(e *desktop.MouseEvent) {
	r.handleMouseMove(e.Position)
}

// MouseOut implements desktop.Hoverable.
func (r *RadarChart) MouseOut() {
	r.handleMouseOut()
}

// handleMouseMove handles mouse movement for data point hit detection.
func (r *RadarChart) handleMouseMove(pos fyne.Position) {
	r.mHoveredSeries = -1
	r.mHoveredPoint = -1
	r.mIsHovered = false

	hitRadius := 10.0 // pixels

	for si, points := range r.mDataPoints {
		if si >= len(r.mSeries) {
			continue
		}
		for pi, pt := range points {
			dx := float64(pos.X) - pt.X
			dy := float64(pos.Y) - pt.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist <= hitRadius {
				r.mHoveredSeries = si
				r.mHoveredPoint = pi
				r.mIsHovered = true
				r.mHoveredPointX = pt.X
				r.mHoveredPointY = pt.Y
				r.mHoveredValue = r.mSeries[si].Values[pi]
				r.Refresh()
				return
			}
		}
	}

	// No point hit — clear hover if previously set
	if r.mIsHovered {
		r.mIsHovered = false
		r.Refresh()
	}
}

// handleMouseOut clears the hover state when the cursor leaves the widget.
func (r *RadarChart) handleMouseOut() {
	if r.mIsHovered || r.mHoveredSeries >= 0 || r.mHoveredPoint >= 0 {
		r.mIsHovered = false
		r.mHoveredSeries = -1
		r.mHoveredPoint = -1
		r.Refresh()
	}
}
