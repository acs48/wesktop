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
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

const (
	histogramMinWidth    = 300 // Base minimum width to be compatible with other wesktop hardcoded sizes
	histogramMinHeight   = 200
	histogramMinBinWidth = 35 // Minimum horizontal space per bin in pixels to keep content visible
)

// HistogramBin represents a single bin in the histogram
type HistogramBin struct {
	Label string      // Bin label (auto-generated if empty)
	Min   float64     // Lower bound (inclusive)
	Max   float64     // Upper bound (exclusive)
	Count int         // Frequency count
	Color color.Color // Bar color (optional)
}

// Histogram is a histogram widget that displays the frequency distribution
// of numerical data. It features automatic or manual binning, smooth animations,
// hover effects, and live data updates via the DataListener interface.
type Histogram struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	// Data
	mRawData   []float64      // Raw data points
	mBins      []HistogramBin // Computed bins
	mPublisher dataconnector.DataPublisher

	// Configuration
	mTitle        string
	mUnit         string
	mDefaultColor color.Color
	mLabelColor   color.Color
	mGridColor    color.Color
	mBgColor      color.Color
	mBinCount     int     // Number of bins (0 = auto using Sturges' rule)
	mBinWidth     float64 // Fixed bin width (0 = auto)

	// Layout
	mShowLabels bool
	mShowGrid   bool
	mShowValues bool
	mShowNormal bool // Show normal distribution curve overlay
	mBarGap     float32
	mBarRadius  float32

	// Scale
	mYScaleMax float64 // 0 = auto (based on max bin count)

	// Animation
	mAnimCounts []float64
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	// Hover state
	mHoveredIndex int
	mIsHovered    bool

	// Rendering
	mBackground  *canvas.Rectangle
	mChartCanvas *canvas.Raster
	mChartImage  *image.NRGBA
	mTitleLabel  *canvas.Text
	mValueLabels []*canvas.Text
	mXAxisLabels []*canvas.Text
	mYAxisLabels []*canvas.Text

	// Callback
	OnBinClick func(index int, bin HistogramBin)
}

// NewHistogram creates a new Histogram widget.
func NewHistogram(title string, data []float64) *Histogram {
	h := &Histogram{
		mRawData:      data,
		mTitle:        title,
		mDefaultColor: theme.Color(theme.ColorNamePrimary),
		mLabelColor:   theme.Color(theme.ColorNameForeground),
		mGridColor:    theme.Color(theme.ColorNameInputBorder),
		mBgColor:      color.Transparent,
		mBinCount:     0, // Auto
		mShowLabels:   true,
		mShowGrid:     true,
		mShowValues:   true,
		mBarGap:       2,
		mBarRadius:    0,
		mHoveredIndex: -1,
	}

	h.computeBins()

	h.mBackground = canvas.NewRectangle(h.mBgColor)

	h.mChartImage = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	h.mChartCanvas = canvas.NewRaster(NewScalingRasterSource(&h.mChartImage))

	h.mTitleLabel = canvas.NewText(title, h.mLabelColor)
	h.mTitleLabel.TextSize = 16
	h.mTitleLabel.Alignment = fyne.TextAlignCenter
	h.mTitleLabel.TextStyle = fyne.TextStyle{Bold: true}

	h.mValueLabels = make([]*canvas.Text, 0, 8)
	h.mXAxisLabels = make([]*canvas.Text, 0, 16)
	h.mYAxisLabels = make([]*canvas.Text, 0, 6)

	h.ExtendBaseWidget(h)
	return h
}

// SetPublisher sets the data publisher for receiving live updates.
func (h *Histogram) SetPublisher(publisher dataconnector.DataPublisher) {
	if h.mPublisher != nil && h.mPublisher != publisher {
		h.mPublisher.RemoveListener(h)
	}
	h.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(h)
	}
}

// SetData sets the raw data points and recomputes bins with animation.
// Empty or nil data slices are handled gracefully - the chart will show empty state.
func (h *Histogram) SetData(data []float64) {
	h.mRawData = data
	h.computeBins()
	h.animateToCounts()
}

// SetDataNoAnim sets the raw data without animation.
func (h *Histogram) SetDataNoAnim(data []float64) {
	h.mRawData = data
	h.computeBins()
	h.mAnimCounts = make([]float64, len(h.mBins))
	for i, b := range h.mBins {
		h.mAnimCounts[i] = float64(b.Count)
	}
	h.Refresh()
}

// GetData returns the current raw data points.
func (h *Histogram) GetData() []float64 {
	return h.mRawData
}

// GetBins returns the current computed bins.
func (h *Histogram) GetBins() []HistogramBin {
	return h.mBins
}

// SetBins manually sets the bins (bypasses automatic binning).
// Empty slices are accepted - the chart will show empty state.
func (h *Histogram) SetBins(bins []HistogramBin) {
	h.mBins = bins
	h.animateToCounts()
}

// SetBinCount sets the number of bins for automatic binning.
// Use 0 to revert to Sturges' rule.
func (h *Histogram) SetBinCount(count int) {
	h.mBinCount = count
	h.computeBins()
	h.animateToCounts()
}

// SetBinWidth sets a fixed bin width.
// Use 0 to revert to automatic bin width.
func (h *Histogram) SetBinWidth(width float64) {
	h.mBinWidth = width
	h.computeBins()
	h.animateToCounts()
}

// SetTitle sets the chart title.
func (h *Histogram) SetTitle(title string) {
	h.mTitle = title
	h.mTitleLabel.Text = title
	h.Refresh()
}

// SetUnit sets the unit suffix for value labels.
func (h *Histogram) SetUnit(unit string) {
	h.mUnit = unit
	h.Refresh()
}

// SetDefaultColor sets the default bar color.
func (h *Histogram) SetDefaultColor(c color.Color) {
	h.mDefaultColor = c
	h.Refresh()
}

// SetShowLabels enables or disables axis labels.
func (h *Histogram) SetShowLabels(show bool) {
	h.mShowLabels = show
	h.Refresh()
}

// SetShowGrid enables or disables grid lines.
func (h *Histogram) SetShowGrid(show bool) {
	h.mShowGrid = show
	h.Refresh()
}

// SetShowValues enables or disables count labels above bars.
func (h *Histogram) SetShowValues(show bool) {
	h.mShowValues = show
	h.Refresh()
}

// SetShowNormal enables or disables the normal distribution curve overlay.
func (h *Histogram) SetShowNormal(show bool) {
	h.mShowNormal = show
	h.Refresh()
}

// SetBarGap sets the gap between bars in pixels.
func (h *Histogram) SetBarGap(gap float32) {
	h.mBarGap = gap
	h.Refresh()
}

// SetBackgroundColor sets the background color.
func (h *Histogram) SetBackgroundColor(c color.Color) {
	h.mBgColor = c
	h.mBackground.FillColor = c
	h.Refresh()
}

// SetYScaleMax sets a fixed maximum for the Y-axis (frequency).
// Use 0 for automatic scaling.
func (h *Histogram) SetYScaleMax(scale float64) {
	h.mYScaleMax = scale
	h.Refresh()
}

// computeBins calculates the bins from raw data.
// Handles empty data gracefully by setting mBins to nil.
func (h *Histogram) computeBins() {
	// Early return for empty data - renders empty chart
	if len(h.mRawData) == 0 {
		h.mBins = nil
		return
	}

	dataMin, dataMax := h.minMax()
	dataRange := dataMax - dataMin

	if dataRange == 0 {
		// All values are the same
		h.mBins = []HistogramBin{
			{Min: dataMin - 0.5, Max: dataMin + 0.5, Count: len(h.mRawData)},
		}
		h.generateBinLabels()
		return
	}

	var binCount int
	var binWidth float64

	if h.mBinWidth > 0 {
		binWidth = h.mBinWidth
		binCount = int(math.Ceil(dataRange / binWidth))
	} else if h.mBinCount > 0 {
		binCount = h.mBinCount
		binWidth = dataRange / float64(binCount)
	} else {
		// Sturges' rule: k = ceil(log2(n) + 1)
		binCount = int(math.Ceil(math.Log2(float64(len(h.mRawData))) + 1))
		if binCount < 1 {
			binCount = 1
		}
		binWidth = dataRange / float64(binCount)
	}

	bins := make([]HistogramBin, binCount)
	for i := range bins {
		bins[i].Min = dataMin + float64(i)*binWidth
		bins[i].Max = dataMin + float64(i+1)*binWidth
		bins[i].Count = 0
	}

	// Count frequencies
	for _, v := range h.mRawData {
		idx := int((v - dataMin) / binWidth)
		if idx >= binCount {
			idx = binCount - 1 // Edge case: max value falls into last bin
		}
		if idx < 0 {
			idx = 0
		}
		bins[idx].Count++
	}

	h.mBins = bins
	h.generateBinLabels()
}

// generateBinLabels creates readable labels for each bin with a number of
// decimal places congruent with the bin value granularity.
func (h *Histogram) generateBinLabels() {
	if len(h.mBins) == 0 {
		return
	}
	dec := smartDecimals(h.mBins[0].Min, h.mBins[len(h.mBins)-1].Max)
	for i := range h.mBins {
		bin := &h.mBins[i]
		bin.Label = strconv.FormatFloat(bin.Min, 'f', dec, 64) + "-" + strconv.FormatFloat(bin.Max, 'f', dec, 64)
	}
}

// minMax returns the minimum and maximum values in the raw data.
// Returns (0, 0) for empty data.
func (h *Histogram) minMax() (float64, float64) {
	if len(h.mRawData) == 0 {
		return 0, 0
	}
	min := h.mRawData[0]
	max := h.mRawData[0]
	for _, v := range h.mRawData[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max
}

// maxCount returns the maximum count among all bins.
// Returns 1 if no bins or all counts are zero to prevent division by zero.
func (h *Histogram) maxCount() float64 {
	max := 0.0
	for _, b := range h.mBins {
		if float64(b.Count) > max {
			max = float64(b.Count)
		}
	}
	if max == 0 {
		max = 1
	}
	return max
}

// effectiveYScale returns the Y-axis scale to use.
func (h *Histogram) effectiveYScale() float64 {
	if h.mYScaleMax > 0 {
		return h.mYScaleMax
	}
	return h.maxCount()
}

// binColor returns the color for a given bin index.
func (h *Histogram) binColor(index int) color.Color {
	if index >= 0 && index < len(h.mBins) && h.mBins[index].Color != nil {
		return h.mBins[index].Color
	}
	return h.mDefaultColor
}

// animateToCounts starts a smooth animation for all bin counts.
func (h *Histogram) animateToCounts() {
	h.mAnimMutex.Lock()
	if h.mAnimation != nil {
		h.mAnimation.Stop()
	}
	targetCounts := make([]float64, len(h.mBins))
	startCounts := make([]float64, len(h.mBins))

	// Ensure anim slice matches
	if len(h.mAnimCounts) != len(h.mBins) {
		h.mAnimCounts = make([]float64, len(h.mBins))
	}

	for i, b := range h.mBins {
		targetCounts[i] = float64(b.Count)
		startCounts[i] = h.mAnimCounts[i]
	}
	h.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		h.mAnimMutex.Lock()
		for i := range h.mBins {
			h.mAnimCounts[i] = startCounts[i] + float64(v)*(targetCounts[i]-startCounts[i])
		}
		h.mAnimMutex.Unlock()
		h.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	h.mAnimMutex.Lock()
	h.mAnimation = anim
	h.mAnimMutex.Unlock()
	anim.Start()
}

// NewDataReader is called by a DataPublisher when data is available.
func (h *Histogram) NewDataReader() bool {
	if !h.IsListening() {
		return false
	}
	h.Refresh()
	return true
}

// MinSize returns the minimum size of the histogram.
// The width is calculated dynamically based on the number of bins to ensure
// each bin has at least histogramMinBinWidth pixels, keeping content visible.
func (h *Histogram) MinSize() fyne.Size {
	// Calculate required width based on number of bins
	binWidth := float32(len(h.mBins)) * histogramMinBinWidth
	// Add padding and label space
	labelSpace := float32(40)
	pad := theme.Size(theme.SizeNamePadding) * 2
	requiredWidth := binWidth + pad + labelSpace

	minW := float32(histogramMinWidth)
	if requiredWidth > minW {
		minW = requiredWidth
	}
	return fyne.NewSize(minW, histogramMinHeight)
}

// CreateRenderer returns a new renderer for the widget.
func (h *Histogram) CreateRenderer() fyne.WidgetRenderer {
	return &histogramRenderer{
		widget:  h,
		objects: []fyne.CanvasObject{h.mBackground, h.mChartCanvas, h.mTitleLabel},
	}
}

// histogramRenderer is the custom renderer for Histogram.
type histogramRenderer struct {
	widget  *Histogram
	objects []fyne.CanvasObject
}

func (r *histogramRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)

	ts := r.widget.mTitleLabel.MinSize()
	r.widget.mTitleLabel.Move(fyne.NewPos((size.Width-ts.Width)/2, theme.Size(theme.SizeNamePadding)))
	r.widget.mTitleLabel.Resize(ts)

	r.widget.mChartCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mChartCanvas.Resize(size)

	r.renderChart(size)
}

func (r *histogramRenderer) renderChart(size fyne.Size) {
	h := r.widget
	w := int(size.Width)
	hgt := int(size.Height)

	if w <= 0 || hgt <= 0 {
		return
	}

	img := ensureNRGBABounds(h.mChartImage, w, hgt)

	h.mAnimMutex.Lock()
	animCounts := make([]float64, len(h.mAnimCounts))
	copy(animCounts, h.mAnimCounts)
	h.mAnimMutex.Unlock()

	binCount := len(h.mBins)
	// Early return for empty bins - renders empty chart
	if binCount == 0 {
		h.mChartImage = img
		h.mChartCanvas.Resize(fyne.NewSize(float32(w), float32(hgt)))
		return
	}

	yScale := h.effectiveYScale()

	pad := theme.Size(theme.SizeNamePadding) * 2
	labelSpace := float32(40)
	valueSpace := float32(24)
	ts := h.mTitleLabel.MinSize()
	titleH := ts.Height + pad

	cx := pad + labelSpace
	cy := titleH + valueSpace
	cw := size.Width - cx - pad
	ch := size.Height - cy - pad - labelSpace

	// Draw grid
	if h.mShowGrid {
		r.drawGrid(img, cx, cy, cw, ch, h.mGridColor)
	}

	// Draw bars
	r.drawBars(img, cx, cy, cw, ch, animCounts, yScale, h)

	// Draw normal distribution overlay
	if h.mShowNormal && len(h.mRawData) > 1 {
		r.drawNormalCurve(img, cx, cy, cw, ch, yScale, h)
	}

	r.positionLabels(cx, cy, cw, ch, animCounts, yScale, h)

	h.mChartImage = img
	h.mChartCanvas.Resize(fyne.NewSize(float32(w), float32(hgt)))
}

// positionLabels positions bar value, x-axis and y-axis labels as Fyne text objects.
func (r *histogramRenderer) positionLabels(cx, cy, cw, ch float32, counts []float64, yScale float64, h *Histogram) {
	binCount := len(h.mBins)
	if binCount == 0 {
		return
	}
	baseY := cy + ch
	barGroupWidth := SafeDivide(cw, float32(binCount))
	barWidth := barGroupWidth - h.mBarGap

	// Bar value labels
	for len(h.mValueLabels) < binCount {
		txt := canvas.NewText("", h.mLabelColor)
		txt.TextSize = 12
		txt.Alignment = fyne.TextAlignCenter
		h.mValueLabels = append(h.mValueLabels, txt)
	}
	for i := range h.mBins {
		x := cx + float32(i)*barGroupWidth + h.mBarGap/2
		barHeight := counts[i] / yScale * float64(ch)
		if h.mShowValues && counts[i] != 0 && barHeight >= 1 {
			topY := baseY - float32(barHeight)
			valStr := strconv.Itoa(int(math.Round(counts[i])))
			txt := h.mValueLabels[i]
			txt.Text = valStr
			txt.Color = h.mLabelColor
			txt.Resize(fyne.NewSize(barWidth, 16))
			txt.Move(fyne.NewPos(x, topY-16))
		} else {
			h.mValueLabels[i].Text = ""
		}
	}
	for i := binCount; i < len(h.mValueLabels); i++ {
		h.mValueLabels[i].Text = ""
	}

	// X-axis bin labels
	step := 1
	if binCount > 15 {
		step = (binCount + 7) / 8
	}
	xCount := 0
	for i := 0; i < binCount; i += step {
		xCount++
	}
	for len(h.mXAxisLabels) < xCount {
		txt := canvas.NewText("", h.mLabelColor)
		txt.TextSize = 12
		txt.Alignment = fyne.TextAlignCenter
		h.mXAxisLabels = append(h.mXAxisLabels, txt)
	}
	dec := smartDecimals(h.mBins[0].Min, h.mBins[len(h.mBins)-1].Max)
	idx := 0
	for i := 0; i < binCount; i += step {
		bin := h.mBins[i]
		x := cx + float32(i)*barGroupWidth + barGroupWidth/2
		shortLabel := strconv.FormatFloat(bin.Min, 'f', dec, 64)
		if h.mUnit != "" {
			shortLabel += h.mUnit
		}
		txt := h.mXAxisLabels[idx]
		txt.Text = shortLabel
		txt.Color = h.mLabelColor
		txt.Resize(fyne.NewSize(barGroupWidth, 16))
		txt.Move(fyne.NewPos(x-barGroupWidth/2, baseY+4))
		idx++
	}
	for i := idx; i < len(h.mXAxisLabels); i++ {
		h.mXAxisLabels[i].Text = ""
	}

	// Y-axis frequency labels (5 lines)
	for len(h.mYAxisLabels) < 6 {
		txt := canvas.NewText("", h.mLabelColor)
		txt.TextSize = 12
		txt.Alignment = fyne.TextAlignTrailing
		h.mYAxisLabels = append(h.mYAxisLabels, txt)
	}
	lines := 5
	for i := 0; i <= lines; i++ {
		pos := float64(i) / float64(lines)
		countVal := pos * yScale
		y := cy + ch - float32(pos*float64(ch))
		txt := h.mYAxisLabels[i]
		txt.Text = strconv.Itoa(int(math.Round(countVal)))
		txt.Color = h.mLabelColor
		txt.Resize(fyne.NewSize(22, 14))
		txt.Move(fyne.NewPos(cx-24, y-7))
	}
	for i := lines + 1; i < len(h.mYAxisLabels); i++ {
		h.mYAxisLabels[i].Text = ""
	}
}

func (r *histogramRenderer) drawBars(img *image.NRGBA, cx, cy, cw, ch float32,
	counts []float64, yScale float64, h *Histogram) {

	binCount := len(h.mBins)
	// Guard against division by zero
	if binCount == 0 {
		return
	}

	barGroupWidth := SafeDivide(cw, float32(binCount))
	barWidth := barGroupWidth - h.mBarGap
	baseY := cy + ch

	for i := range h.mBins {
		x := cx + float32(i)*barGroupWidth + h.mBarGap/2

		barHeight := counts[i] / yScale * float64(ch)
		if barHeight < 1 {
			continue
		}

		topY := baseY - float32(barHeight)

		// Draw bar with rounded top
		r.fillRectRoundedTop(img, x, topY, barWidth, float32(barHeight), h.mBarRadius, h.binColor(i))
	}
}

func (r *histogramRenderer) drawNormalCurve(img *image.NRGBA, cx, cy, cw, ch float32, yScale float64, h *Histogram) {
	if len(h.mRawData) < 2 {
		return
	}

	dataMin, dataMax := h.minMax()
	dataRange := dataMax - dataMin
	if dataRange == 0 {
		return
	}

	// Calculate mean and std dev
	n := float64(len(h.mRawData))
	mean := 0.0
	for _, v := range h.mRawData {
		mean += v
	}
	mean /= n

	variance := 0.0
	for _, v := range h.mRawData {
		diff := v - mean
		variance += diff * diff
	}
	variance /= n
	stddev := math.Sqrt(variance)
	if stddev == 0 {
		stddev = 1 // Prevent division by zero
	}

	binCount := len(h.mBins)
	if binCount == 0 {
		return
	}
	normalColor := color.NRGBA{R: 220, G: 50, B: 50, A: 200}

	// Draw the normal curve using a line
	prevX := -1
	prevY := -1
	for px := int(cx); px < int(cx+cw); px++ {
		// Map pixel x to data value
		dataVal := dataMin + float64(px-int(cx))/float64(int(cx+cw)-int(cx))*dataRange

		// Normal PDF
		z := (dataVal - mean) / stddev
		pdf := math.Exp(-0.5*z*z) / (stddev * math.Sqrt(2*math.Pi))

		// Scale PDF to match histogram height
		binWidth := dataRange / float64(binCount)
		expectedCount := pdf * binWidth * n

		// Map count to pixel y
		pixelY := int(cy + ch - float32(expectedCount/yScale*float64(ch)))

		if prevX >= 0 && prevY >= 0 {
			r.drawLine(img, float64(prevX), float64(prevY), float64(px), float64(pixelY), normalColor)
		}
		prevX, prevY = px, pixelY
	}
}

func (r *histogramRenderer) drawGrid(img *image.NRGBA, cx, cy, cw, ch float32, c color.Color) {
	lines := 5
	for i := 0; i <= lines; i++ {
		pos := float64(i) / float64(lines)
		y := cy + ch - float32(pos*float64(ch))
		for x := int(cx); x < int(cx+cw); x++ {
			r.setPixel(img, float64(x), float64(y), c)
		}
	}
}

func (r *histogramRenderer) fillRect(img *image.NRGBA, x, y, w, h float32, c color.Color) {
	fillRectPx(img, float64(x), float64(y), float64(w), float64(h), c)
}

// fillRectRoundedTop draws a rectangle with rounded top corners.
func (r *histogramRenderer) fillRectRoundedTop(img *image.NRGBA, x, y, w, h float32, radius float32, c color.Color) {
	if radius <= 0 {
		r.fillRect(img, x, y, w, h, c)
		return
	}

	radius = float32(math.Min(float64(radius), math.Min(float64(w)/2, float64(h)/2)))

	for ix := int(x); ix < int(x+w); ix++ {
		for iy := int(y); iy < int(y+h); iy++ {
			inside := true

			// Check top-left corner
			if ix < int(x+radius) && iy < int(y+radius) {
				dx := float32(ix) - x - radius
				dy := float32(iy) - y - radius
				if dx*dx+dy*dy > radius*radius {
					inside = false
				}
			}
			// Check top-right corner
			if ix >= int(x+w-radius) && iy < int(y+radius) {
				dx := float32(ix) - x - w + radius
				dy := float32(iy) - y - radius
				if dx*dx+dy*dy > radius*radius {
					inside = false
				}
			}

			if inside {
				r.setPixel(img, float64(ix), float64(iy), c)
			}
		}
	}
}

func (r *histogramRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, c color.Color) {
	drawLinePx(img, x1, y1, x2, y2, 1, c)
}

func (r *histogramRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *histogramRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *histogramRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mChartCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *histogramRenderer) Objects() []fyne.CanvasObject {
	h := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(h.mValueLabels)+len(h.mXAxisLabels)+len(h.mYAxisLabels))
	objs = append(objs, r.objects...)
	for _, txt := range h.mValueLabels {
		objs = append(objs, txt)
	}
	for _, txt := range h.mXAxisLabels {
		objs = append(objs, txt)
	}
	for _, txt := range h.mYAxisLabels {
		objs = append(objs, txt)
	}
	return objs
}

func (r *histogramRenderer) Destroy() {}

// Refresh refreshes the widget.
func (h *Histogram) Refresh() {
	h.BaseWidget.Refresh()
}
