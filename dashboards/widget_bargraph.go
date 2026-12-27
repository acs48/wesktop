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
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// BarOrientation defines the direction of the bars
type BarOrientation int

const (
	// BarOrientationVertical renders bars vertically (bottom to top)
	BarOrientationVertical BarOrientation = iota
	// BarOrientationHorizontal renders bars horizontally (left to right)
	BarOrientationHorizontal
)

const (
	bargraphMinWidth     = 300 // Base minimum width
	bargraphMinHeight    = 200 // Base minimum height
	bargraphMinBarWidth  = 35  // Minimum horizontal space per bar to keep content visible
	bargraphMinBarHeight = 30  // Minimum vertical space per bar (horizontal mode) to keep content visible
)

// BarEntry represents a single bar in the chart
type BarEntry struct {
	Label string      // Label for the bar
	Value float64     // Numerical value
	Color color.Color // Bar color (optional, uses default if nil)
}

// BarGraph is a bar chart widget supporting vertical and horizontal orientations.
// It features smooth animations, hover effects, and live data updates via
// the DataListener interface.
type BarGraph struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	// Data
	mEntries   []BarEntry
	mPublisher dataconnector.DataPublisher

	// Configuration
	mOrientation  BarOrientation
	mTitle        string
	mUnit         string
	mDefaultColor color.Color
	mLabelColor   color.Color
	mGridColor    color.Color
	mBgColor      color.Color

	// Layout
	mShowLabels bool
	mShowGrid   bool
	mShowValues bool
	mBarGap     float32
	mBarRadius  float32

	// Scale
	mScaleMax float64 // 0 = auto (based on max bar value), >0 = fixed scale

	// Animation
	mAnimValues []float64
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	// Rendering
	mBackground  *canvas.Rectangle
	mChartCanvas *canvas.Raster
	mChartImage  *image.NRGBA
	mTitleLabel  *canvas.Text
	mBarLabels   []*canvas.Text      // Label text objects (grows with entry count)
	mBarLabelBGs []*canvas.Rectangle // Semi-transparent backgrounds behind bar labels (horizontal mode)
	mValueLabels []*canvas.Text      // Value text objects (grows with entry count)

	// Callback
	OnBarClick func(index int, entry BarEntry)
}

// NewBarGraph creates a new BarGraph widget.
func NewBarGraph(title string, orientation BarOrientation) *BarGraph {
	g := &BarGraph{
		mOrientation:  orientation,
		mTitle:        title,
		mDefaultColor: theme.Color(theme.ColorNamePrimary),
		mLabelColor:   theme.Color(theme.ColorNameForeground),
		mGridColor:    theme.Color(theme.ColorNameInputBorder),
		mBgColor:      color.Transparent,
		mShowLabels:   true,
		mShowGrid:     true,
		mShowValues:   true,
		mBarGap:       8,
		mBarRadius:    2,
	}

	g.mBackground = canvas.NewRectangle(g.mBgColor)

	// Create raster with generator that uses stored image
	g.mChartImage = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	g.mChartCanvas = canvas.NewRaster(NewScalingRasterSource(&g.mChartImage))

	g.mTitleLabel = canvas.NewText(title, g.mLabelColor)
	g.mTitleLabel.TextSize = 16
	g.mTitleLabel.Alignment = fyne.TextAlignCenter
	g.mTitleLabel.TextStyle = fyne.TextStyle{Bold: true}

	// Bar and value label pools are created lazily as entries are added.
	g.mBarLabels = make([]*canvas.Text, 0, 8)
	g.mBarLabelBGs = make([]*canvas.Rectangle, 0, 8)
	g.mValueLabels = make([]*canvas.Text, 0, 8)

	g.ExtendBaseWidget(g)
	return g
}

// SetPublisher sets the data publisher for receiving live updates.
func (g *BarGraph) SetPublisher(publisher dataconnector.DataPublisher) {
	if g.mPublisher != nil && g.mPublisher != publisher {
		g.mPublisher.RemoveListener(g)
	}
	g.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(g)
	}
}

// SetEntries sets all bar entries at once and animates to the new values.
func (g *BarGraph) SetEntries(entries []BarEntry) {
	g.mEntries = entries
	// Ensure anim values slice matches entry count, preserving current displayed values
	// so the animation starts from the currently rendered state.
	if len(g.mAnimValues) != len(entries) {
		newVals := make([]float64, len(entries))
		// Copy existing anim values where they overlap
		copyLen := len(g.mAnimValues)
		if copyLen > len(entries) {
			copyLen = len(entries)
		}
		copy(newVals, g.mAnimValues[:copyLen])
		// For new entries, initialize from their target values (no animation for new bars)
		for i := copyLen; i < len(entries); i++ {
			newVals[i] = entries[i].Value
		}
		g.mAnimValues = newVals
	}
	g.animateToValues()
}

// SetEntriesNoAnim sets all bar entries without animation.
func (g *BarGraph) SetEntriesNoAnim(entries []BarEntry) {
	g.mEntries = entries
	g.mAnimValues = make([]float64, len(entries))
	for i, e := range entries {
		g.mAnimValues[i] = e.Value
	}
	g.Refresh()
}

// GetEntries returns the current bar entries.
func (g *BarGraph) GetEntries() []BarEntry {
	return g.mEntries
}

// AddEntry appends a bar entry and animates to the new value.
func (g *BarGraph) AddEntry(entry BarEntry) {
	g.mEntries = append(g.mEntries, entry)
	// Start new bars at 0 so they animate up to their target value
	g.mAnimValues = append(g.mAnimValues, 0)
	g.animateToValues()
}

// RemoveEntry removes a bar entry by index.
func (g *BarGraph) RemoveEntry(index int) {
	if index >= 0 && index < len(g.mEntries) {
		g.mEntries = append(g.mEntries[:index], g.mEntries[index+1:]...)
		g.mAnimValues = append(g.mAnimValues[:index], g.mAnimValues[index+1:]...)
		g.animateToValues()
	}
}

// UpdateEntry updates a single bar entry by index.
func (g *BarGraph) UpdateEntry(index int, entry BarEntry) {
	if index >= 0 && index < len(g.mEntries) {
		g.mEntries[index] = entry
		g.animateToValues()
	}
}

// SetValue updates the value of a single bar by index with animation.
func (g *BarGraph) SetValue(index int, value float64) {
	if index >= 0 && index < len(g.mEntries) {
		g.mEntries[index].Value = value
		g.animateToValues()
	}
}

// SetTitle sets the chart title.
func (g *BarGraph) SetTitle(title string) {
	g.mTitle = title
	g.mTitleLabel.Text = title
	g.Refresh()
}

// SetUnit sets the unit suffix for value labels.
func (g *BarGraph) SetUnit(unit string) {
	g.mUnit = unit
	g.Refresh()
}

// SetOrientation sets the bar orientation.
func (g *BarGraph) SetOrientation(orientation BarOrientation) {
	g.mOrientation = orientation
	g.Refresh()
}

// SetDefaultColor sets the default bar color.
func (g *BarGraph) SetDefaultColor(c color.Color) {
	g.mDefaultColor = c
	g.Refresh()
}

// SetShowLabels enables or disables bar labels.
func (g *BarGraph) SetShowLabels(show bool) {
	g.mShowLabels = show
	g.Refresh()
}

// SetShowGrid enables or disables grid lines.
func (g *BarGraph) SetShowGrid(show bool) {
	g.mShowGrid = show
	g.Refresh()
}

// SetShowValues enables or disables value labels above bars.
func (g *BarGraph) SetShowValues(show bool) {
	g.mShowValues = show
	g.Refresh()
}

// SetBarGap sets the gap between bars in pixels.
func (g *BarGraph) SetBarGap(gap float32) {
	g.mBarGap = gap
	g.Refresh()
}

// SetBackgroundColor sets the background color.
func (g *BarGraph) SetBackgroundColor(c color.Color) {
	g.mBgColor = c
	g.mBackground.FillColor = c
	g.Refresh()
}

// animateToValues starts a smooth animation for all bar values.
func (g *BarGraph) animateToValues() {
	g.mAnimMutex.Lock()
	if g.mAnimation != nil {
		g.mAnimation.Stop()
	}
	targetValues := make([]float64, len(g.mEntries))
	startValues := make([]float64, len(g.mEntries))
	for i, e := range g.mEntries {
		targetValues[i] = e.Value
		startValues[i] = g.mAnimValues[i]
	}
	g.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		g.mAnimMutex.Lock()
		for i := range g.mEntries {
			g.mAnimValues[i] = startValues[i] + float64(v)*(targetValues[i]-startValues[i])
		}
		g.mAnimMutex.Unlock()
		g.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	g.mAnimMutex.Lock()
	g.mAnimation = anim
	g.mAnimMutex.Unlock()
	anim.Start()
}

// NewDataReader is called by a DataPublisher when data is available.
func (g *BarGraph) NewDataReader() bool {
	if !g.IsListening() {
		return false
	}
	g.Refresh()
	return true
}

// maxValue returns the maximum absolute value among all entries.
func (g *BarGraph) maxValue() float64 {
	max := 0.0
	for _, e := range g.mEntries {
		if math.Abs(e.Value) > max {
			max = math.Abs(e.Value)
		}
	}
	if max == 0 {
		max = 1
	}
	return max
}

// effectiveScale returns the scale to use for bar heights.
// If mScaleMax is set (>0) it uses that, otherwise auto-calculates from data.
func (g *BarGraph) effectiveScale() float64 {
	if g.mScaleMax > 0 {
		return g.mScaleMax
	}
	return g.maxValue()
}

// SetScaleMax sets a fixed maximum scale value for the chart axis.
// Use 0 to return to automatic scaling based on the highest bar value.
func (g *BarGraph) SetScaleMax(scale float64) {
	g.mScaleMax = scale
	g.Refresh()
}

// barColor returns the color for a given bar index.
func (g *BarGraph) barColor(index int) color.Color {
	if index >= 0 && index < len(g.mEntries) && g.mEntries[index].Color != nil {
		return g.mEntries[index].Color
	}
	return g.mDefaultColor
}

// chartArea returns the plot rectangle for the current orientation and widget
// size. It is the single source of truth shared by the renderer and the click
// hit-test so advertised clicks always align with what is drawn.
func (g *BarGraph) chartArea() (cx, cy, cw, ch float32) {
	pad := theme.Size(theme.SizeNamePadding) * 2
	labelSpace := float32(40)
	valueSpace := float32(24) // Reserve space for value labels beside the longest bars
	ts := g.mTitleLabel.MinSize()
	titleH := ts.Height + pad
	size := g.Size()

	if g.mOrientation == BarOrientationVertical {
		cx = pad + labelSpace
		cy = titleH + valueSpace // Chart starts below reserved value-space
		cw = size.Width - cx - pad
		ch = size.Height - cy - pad - labelSpace
	} else {
		// Horizontal: labels overlap bars, so no label space reserved on left;
		// value labels reserve valueSpace on the right instead.
		cx = pad
		cy = titleH
		cw = size.Width - cx - pad - valueSpace
		ch = size.Height - cy - pad - labelSpace
	}
	return cx, cy, cw, ch
}

// MinSize returns the minimum size of the bar graph.
// The size is calculated dynamically based on the number of entries to ensure
// each bar has enough space to keep labels and values readable.
func (g *BarGraph) MinSize() fyne.Size {
	entryCount := len(g.mEntries)
	labelSpace := float32(40)
	pad := theme.Size(theme.SizeNamePadding) * 2

	if g.mOrientation == BarOrientationVertical {
		// Width grows with entry count
		requiredWidth := float32(entryCount)*bargraphMinBarWidth + pad + labelSpace
		minW := float32(bargraphMinWidth)
		if requiredWidth > minW {
			minW = requiredWidth
		}
		return fyne.NewSize(minW, bargraphMinHeight)
	}

	// Horizontal: height grows with entry count, width is fixed
	requiredHeight := float32(entryCount)*bargraphMinBarHeight + pad + labelSpace
	minH := float32(bargraphMinHeight)
	if requiredHeight > minH {
		minH = requiredHeight
	}
	return fyne.NewSize(float32(bargraphMinWidth), minH)
}

// CreateRenderer returns a new renderer for the widget.
func (g *BarGraph) CreateRenderer() fyne.WidgetRenderer {
	return &barGraphRenderer{
		widget:  g,
		objects: []fyne.CanvasObject{g.mBackground, g.mChartCanvas, g.mTitleLabel},
	}
}

// barGraphRenderer is the custom renderer for BarGraph.
type barGraphRenderer struct {
	widget  *BarGraph
	objects []fyne.CanvasObject
}

func (r *barGraphRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)

	// Title positioning
	ts := r.widget.mTitleLabel.MinSize()
	r.widget.mTitleLabel.Move(fyne.NewPos((size.Width-ts.Width)/2, theme.Size(theme.SizeNamePadding)))
	r.widget.mTitleLabel.Resize(ts)

	// Chart area
	r.widget.mChartCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mChartCanvas.Resize(size)

	// Render chart
	r.renderChart(size)
}

func (r *barGraphRenderer) renderChart(size fyne.Size) {
	g := r.widget
	w := int(size.Width)
	h := int(size.Height)

	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(g.mChartImage, w, h)

	g.mAnimMutex.Lock()
	animValues := make([]float64, len(g.mAnimValues))
	copy(animValues, g.mAnimValues)
	g.mAnimMutex.Unlock()

	maxVal := g.effectiveScale()
	entryCount := len(g.mEntries)

	if entryCount == 0 {
		g.mChartImage = img
		g.mChartCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		return
	}

	cx, cy, cw, ch := g.chartArea()

	// Draw grid
	if g.mShowGrid {
		r.drawGrid(img, cx, cy, cw, ch, g.mOrientation == BarOrientationVertical, g.mGridColor)
	}

	if g.mOrientation == BarOrientationVertical {
		r.drawVertBars(img, cx, cy, cw, ch, animValues, maxVal, g)
	} else {
		r.drawHorzBars(img, cx, cy, cw, ch, animValues, maxVal, g)
	}
	r.positionBarLabels(cx, cy, cw, ch, animValues, maxVal, g)

	g.mChartImage = img
	g.mChartCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// ensureLabelPools grows the label pools to cover the given entry count.
func (g *BarGraph) ensureLabelPools(count int) {
	for len(g.mBarLabels) < count {
		lbl := canvas.NewText("", g.mLabelColor)
		lbl.TextSize = 12
		lbl.Alignment = fyne.TextAlignCenter
		g.mBarLabels = append(g.mBarLabels, lbl)

		bg := canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 170})
		bg.Hide()
		g.mBarLabelBGs = append(g.mBarLabelBGs, bg)

		val := canvas.NewText("", g.mLabelColor)
		val.TextSize = 12
		val.Alignment = fyne.TextAlignCenter
		g.mValueLabels = append(g.mValueLabels, val)
	}
}

// positionBarLabels positions Fyne text objects for bar labels and value labels.
func (r *barGraphRenderer) positionBarLabels(cx, cy, cw, ch float32,
	values []float64, maxVal float64, g *BarGraph) {

	entryCount := len(g.mEntries)
	g.ensureLabelPools(entryCount)

	// Clear/hide labels for entries that are no longer present.
	for i := entryCount; i < len(g.mBarLabels); i++ {
		g.mBarLabels[i].Text = ""
		g.mValueLabels[i].Text = ""
		g.mBarLabelBGs[i].Hide()
	}

	if g.mOrientation == BarOrientationVertical {
		barGroupWidth := cw / float32(entryCount)
		barWidth := barGroupWidth - g.mBarGap
		baseY := cy + ch
		for i, entry := range g.mEntries {
			barHeight := math.Abs(values[i]) / maxVal * float64(ch)
			topY := baseY
			if values[i] >= 0 {
				topY = baseY - float32(barHeight)
			}
			x := cx + float32(i)*barGroupWidth + g.mBarGap/2
			cxBar := x + barWidth/2

			// Value label above bar
			valLbl := g.mValueLabels[i]
			if g.mShowValues && values[i] != 0 {
				valLbl.Text = g.formatValue(values[i])
				valLbl.Color = g.mLabelColor
				valLbl.Alignment = fyne.TextAlignCenter
				valLbl.Resize(fyne.NewSize(barWidth, 16))
				valLbl.Move(fyne.NewPos(cxBar-valLbl.Size().Width/2, topY-16))
			} else {
				valLbl.Text = ""
			}

			// Label below the baseline (no background in vertical mode)
			g.mBarLabelBGs[i].Hide()
			barLbl := g.mBarLabels[i]
			if g.mShowLabels && entry.Label != "" {
				barLbl.Text = entry.Label
				barLbl.Color = g.mLabelColor
				barLbl.Alignment = fyne.TextAlignCenter
				barLbl.Resize(fyne.NewSize(barGroupWidth, 16))
				barLbl.Move(fyne.NewPos(cxBar-barLbl.Size().Width/2, baseY+4))
			} else {
				barLbl.Text = ""
			}
		}
	} else {
		barGroupHeight := ch / float32(entryCount)
		barHeight := barGroupHeight - g.mBarGap
		for i, entry := range g.mEntries {
			y := cy + float32(i)*barGroupHeight + g.mBarGap/2
			barWidthCalc := math.Abs(values[i]) / maxVal * float64(cw)

			// Label overlaid on the bar (left-aligned, vertically centered),
			// with a semi-transparent background sized to the text only.
			barLbl := g.mBarLabels[i]
			bg := g.mBarLabelBGs[i]
			if g.mShowLabels && entry.Label != "" {
				barLbl.Text = entry.Label
				barLbl.Color = g.mLabelColor
				barLbl.Alignment = fyne.TextAlignLeading
				lblW := barLbl.MinSize().Width
				lblH := barLbl.MinSize().Height
				if lblH > barHeight {
					lblH = barHeight
				}
				barLbl.Resize(fyne.NewSize(lblW, barHeight))
				barLbl.Move(fyne.NewPos(cx+4, y))

				bg.Resize(fyne.NewSize(lblW+8, lblH))
				bg.Move(fyne.NewPos(cx+4, y+(barHeight-lblH)/2))
				bg.Show()
			} else {
				barLbl.Text = ""
				bg.Hide()
			}

			// Value at the right end after the bar, not overlapping it
			valLbl := g.mValueLabels[i]
			if g.mShowValues && values[i] != 0 {
				valLbl.Text = g.formatValue(values[i])
				valLbl.Color = g.mLabelColor
				valLbl.Alignment = fyne.TextAlignLeading
				valLbl.Resize(fyne.NewSize(cw, barHeight))
				valLbl.Move(fyne.NewPos(cx+float32(barWidthCalc)+6, y))
			} else {
				valLbl.Text = ""
			}
		}
	}
}

func (r *barGraphRenderer) drawVertBars(img *image.NRGBA, cx, cy, cw, ch float32,
	values []float64, maxVal float64, g *BarGraph) {

	entryCount := len(g.mEntries)
	barGroupWidth := cw / float32(entryCount)
	barWidth := barGroupWidth - g.mBarGap
	baseY := cy + ch

	for i := range g.mEntries {
		x := cx + float32(i)*barGroupWidth + g.mBarGap/2

		barHeight := math.Abs(values[i]) / maxVal * float64(ch)
		if barHeight < 1 {
			continue
		}

		var topY float32
		if values[i] >= 0 {
			topY = baseY - float32(barHeight)
		} else {
			topY = baseY
		}

		r.fillRect(img, x, topY, barWidth, float32(barHeight), g.barColor(i))
	}
}

func (r *barGraphRenderer) drawHorzBars(img *image.NRGBA, cx, cy, cw, ch float32,
	values []float64, maxVal float64, g *BarGraph) {

	entryCount := len(g.mEntries)
	barGroupHeight := ch / float32(entryCount)
	barHeight := barGroupHeight - g.mBarGap

	for i := range g.mEntries {
		y := cy + float32(i)*barGroupHeight + g.mBarGap/2

		barWidthCalc := math.Abs(values[i]) / maxVal * float64(cw)

		r.fillRect(img, cx, y, float32(barWidthCalc), barHeight, g.barColor(i))
	}
}

func (r *barGraphRenderer) drawGrid(img *image.NRGBA, cx, cy, cw, ch float32, vertical bool, c color.Color) {
	lines := 5
	for i := 0; i <= lines; i++ {
		pos := float64(i) / float64(lines)
		if vertical {
			y := cy + ch - float32(pos*float64(ch))
			for x := int(cx); x < int(cx+cw); x++ {
				r.setPixel(img, float64(x), float64(y), c)
			}
		} else {
			x := cx + float32(pos*float64(cw))
			for y := int(cy); y < int(cy+ch); y++ {
				r.setPixel(img, float64(x), float64(y), c)
			}
		}
	}
}

func (r *barGraphRenderer) fillRect(img *image.NRGBA, x, y, w, h float32, c color.Color) {
	fillRectPx(img, float64(x), float64(y), float64(w), float64(h), c)
}

func (r *barGraphRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *barGraphRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *barGraphRenderer) Refresh() {
	r.widget.mBackground.FillColor = r.widget.mBgColor
	r.widget.mBackground.Refresh()
	r.widget.mChartCanvas.Refresh()
	r.widget.mTitleLabel.Refresh()
	r.Layout(r.widget.Size())
}

func (r *barGraphRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(r.widget.mBarLabels)+len(r.widget.mBarLabelBGs)+len(r.widget.mValueLabels))
	objs = append(objs, r.objects...)
	for _, bg := range r.widget.mBarLabelBGs {
		objs = append(objs, bg)
	}
	for _, txt := range r.widget.mBarLabels {
		objs = append(objs, txt)
	}
	for _, txt := range r.widget.mValueLabels {
		objs = append(objs, txt)
	}
	return objs
}

func (r *barGraphRenderer) Destroy() {}

// formatValue formats a value with the unit suffix.
func (g *BarGraph) formatValue(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	if g.mUnit != "" {
		s += g.mUnit
	}
	return s
}

var _ fyne.Tappable = (*BarGraph)(nil)

// Tapped implements fyne.Tappable: it fires OnBarClick for the bar whose slot
// contains the click position.
func (g *BarGraph) Tapped(e *fyne.PointEvent) {
	g.barClickAt(e.Position)
}

// MouseClicked delegates to the Tapped handler. Deprecated: Fyne v2 never
// dispatches MouseClicked — desktop.Mouseable is MouseDown/MouseUp and clicks
// arrive via fyne.Tappable (see Tapped, which fires OnBarClick). Kept only for
// source compatibility.
func (g *BarGraph) MouseClicked(e *desktop.MouseEvent) {
	g.barClickAt(e.Position)
}

func (g *BarGraph) barClickAt(pos fyne.Position) {
	index := g.getBarIndexAtPosition(pos)
	if index >= 0 && index < len(g.mEntries) && g.OnBarClick != nil {
		g.OnBarClick(index, g.mEntries[index])
	}
}

// getBarIndexAtPosition determines which bar is at the given position, using
// the same chart area the renderer draws into.
func (g *BarGraph) getBarIndexAtPosition(pos fyne.Position) int {
	if len(g.mEntries) == 0 {
		return -1
	}

	count := len(g.mEntries)
	cx, cy, cw, ch := g.chartArea()
	if cw <= 0 || ch <= 0 {
		return -1
	}

	if pos.X < cx || pos.X > cx+cw || pos.Y < cy || pos.Y > cy+ch {
		return -1
	}

	if g.mOrientation == BarOrientationVertical {
		barGroupWidth := cw / float32(count)
		index := int((pos.X - cx) / barGroupWidth)
		if index >= 0 && index < count {
			return index
		}
	} else {
		barGroupHeight := ch / float32(count)
		index := int((pos.Y - cy) / barGroupHeight)
		if index >= 0 && index < count {
			return index
		}
	}
	return -1
}

// Refresh refreshes the widget.
func (g *BarGraph) Refresh() {
	g.BaseWidget.Refresh()
}

// StopListening stops receiving data updates.
func (g *BarGraph) StopListening() {
	g.DataListenerBase.StopListening()
}
