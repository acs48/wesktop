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

// DonutSegment represents a single segment of the donut chart.
type DonutSegment struct {
	Label string      // Label for the segment
	Value float64     // Numerical value (positive)
	Color color.Color // Segment color
}

// DonutChart is a donut/ring chart widget showing proportional segments.
// It supports smooth animation, hover effects, legend, and a center label.
type DonutChart struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mSegments  []DonutSegment
	mPublisher dataconnector.DataPublisher

	mTitle       string
	mCenterText  string
	mCenterColor color.Color
	mTrackColor  color.Color
	mStrokeWidth float32
	mShowLegend  bool
	mShowValues  bool
	mLegendColor color.Color

	mAnimValues []float64
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex

	mHoveredIndex int
	mIsHovered    bool

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mCenterImg  *image.NRGBA

	mCenterLabel  *canvas.Text
	mValueLabels  []*canvas.Text
	mLegendLabels []*canvas.Text
	mLegendBoxes  []*canvas.Rectangle

	OnSegmentClick func(index int, segment DonutSegment)
}

// NewDonutChart creates a new DonutChart widget.
func NewDonutChart(title string) *DonutChart {
	d := &DonutChart{
		mTitle:        title,
		mCenterColor:  theme.Color(theme.ColorNameForeground),
		mTrackColor:   theme.Color(theme.ColorNameInputBorder),
		mStrokeWidth:  24,
		mShowLegend:   true,
		mShowValues:   true,
		mLegendColor:  theme.Color(theme.ColorNameForeground),
		mHoveredIndex: -1,
	}

	d.mBackground = canvas.NewRectangle(color.Transparent)
	d.mCenterImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	d.mCanvas = canvas.NewRaster(NewScalingRasterSource(&d.mCenterImg))

	d.mCenterLabel = canvas.NewText("", d.mCenterColor)
	d.mCenterLabel.TextSize = 16
	d.mCenterLabel.Alignment = fyne.TextAlignCenter
	d.mCenterLabel.TextStyle = fyne.TextStyle{Bold: true}
	d.mValueLabels = make([]*canvas.Text, 0, 8)
	d.mLegendLabels = make([]*canvas.Text, 0, 8)
	d.mLegendBoxes = make([]*canvas.Rectangle, 0, 8)

	d.ExtendBaseWidget(d)
	return d
}

// SetSegments sets all segments and animates to new values.
func (d *DonutChart) SetSegments(segments []DonutSegment) {
	d.mSegments = segments
	if len(d.mAnimValues) != len(segments) {
		newVals := make([]float64, len(segments))
		copyLen := len(d.mAnimValues)
		if copyLen > len(segments) {
			copyLen = len(segments)
		}
		copy(newVals, d.mAnimValues[:copyLen])
		for i := copyLen; i < len(segments); i++ {
			newVals[i] = segments[i].Value
		}
		d.mAnimValues = newVals
	}
	d.animateToValues()
}

// GetSegments returns the current segments.
func (d *DonutChart) GetSegments() []DonutSegment {
	return d.mSegments
}

// AddSegment appends a segment.
func (d *DonutChart) AddSegment(seg DonutSegment) {
	d.mSegments = append(d.mSegments, seg)
	d.mAnimValues = append(d.mAnimValues, 0)
	d.animateToValues()
}

// RemoveSegment removes a segment by index.
func (d *DonutChart) RemoveSegment(index int) {
	if index >= 0 && index < len(d.mSegments) {
		d.mSegments = append(d.mSegments[:index], d.mSegments[index+1:]...)
		d.mAnimValues = append(d.mAnimValues[:index], d.mAnimValues[index+1:]...)
		d.animateToValues()
	}
}

// SetTitle sets the chart title (shown in the center).
func (d *DonutChart) SetTitle(title string) {
	d.mTitle = title
	d.Refresh()
}

// SetCenterText sets custom center text. Empty string shows total.
func (d *DonutChart) SetCenterText(text string) {
	d.mCenterText = text
	d.Refresh()
}

// SetCenterColor sets the center text color.
func (d *DonutChart) SetCenterColor(clr color.Color) {
	d.mCenterColor = clr
	d.Refresh()
}

// SetStrokeWidth sets the ring thickness in pixels.
func (d *DonutChart) SetStrokeWidth(w float32) {
	d.mStrokeWidth = w
	d.Refresh()
}

// SetShowLegend toggles the legend.
func (d *DonutChart) SetShowLegend(show bool) {
	d.mShowLegend = show
	d.Refresh()
}

// SetShowValues toggles the value labels on segments.
func (d *DonutChart) SetShowValues(show bool) {
	d.mShowValues = show
	d.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (d *DonutChart) SetPublisher(publisher dataconnector.DataPublisher) {
	if d.mPublisher != nil && d.mPublisher != publisher {
		d.mPublisher.RemoveListener(d)
	}
	d.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(d)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (d *DonutChart) NewDataReader() bool {
	if !d.IsListening() {
		return false
	}
	d.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (d *DonutChart) StopListening() {
	d.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (d *DonutChart) MinSize() fyne.Size {
	// Extra width for the legend on the right (~120px for legend column)
	return fyne.NewSize(340, 200)
}

// CreateRenderer returns the renderer.
func (d *DonutChart) CreateRenderer() fyne.WidgetRenderer {
	return &donutChartRenderer{
		widget:  d,
		objects: []fyne.CanvasObject{d.mBackground, d.mCanvas, d.mCenterLabel},
	}
}

// donutChartRenderer renders the DonutChart widget.
type donutChartRenderer struct {
	widget  *DonutChart
	objects []fyne.CanvasObject
}

func (r *donutChartRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *donutChartRenderer) render(size fyne.Size) {
	d := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(d.mCenterImg, w, h)

	// Reserve ~120px on the right for the legend column
	legendColWidth := 120
	legendMargin := 10
	chartWidth := w - legendColWidth - legendMargin
	if chartWidth < 0 {
		chartWidth = 0
	}

	// Use the most constraining axis so the donut never overflows
	chartSize := chartWidth
	if h < chartSize {
		chartSize = h
	}

	// Center the donut in the available square area (leaving room for legend)
	cx := float64(chartSize) / 2
	cy := float64(h) / 2

	radius := float64(chartSize) / 2
	sw := float64(d.mStrokeWidth)
	radius -= sw / 2

	if radius < 10 {
		radius = 10
	}

	d.mAnimMutex.Lock()
	values := make([]float64, len(d.mAnimValues))
	copy(values, d.mAnimValues)
	d.mAnimMutex.Unlock()

	total := 0.0
	for _, v := range values {
		if v > total {
			total = v
		}
	}
	// total is sum of all values
	totalSum := 0.0
	for _, v := range values {
		totalSum += v
	}

	if totalSum > 0 {
		startAngle := -math.Pi / 2.0 // Start from top

		for i, seg := range d.mSegments {
			fraction := values[i] / totalSum
			sweep := fraction * 2 * math.Pi

			segColor := seg.Color
			if segColor == nil {
				segColor = r.defaultColor(i)
			}

			// Hover effect: lighten
			if d.mHoveredIndex == i {
				segColor = r.lighten(segColor, 0.2)
			}

			r.drawArcSlice(img, cx, cy, radius, sw, startAngle, sweep, segColor)
			startAngle += sweep
		}
	}

	// Center text
	if d.mCenterText != "" {
		d.mCenterLabel.Text = d.mCenterText
	} else if totalSum > 0 {
		d.mCenterLabel.Text = strconv.FormatFloat(totalSum, 'f', 0, 64)
	} else {
		d.mCenterLabel.Text = ""
	}
	d.mCenterLabel.Color = d.mCenterColor
	d.mCenterLabel.Resize(fyne.NewSize(float32(chartSize), 24))
	d.mCenterLabel.Move(fyne.NewPos(float32(cx)-float32(chartSize)/2, float32(cy)-12))

	r.positionLabels(cx, cy, radius, values, w)

	d.mCenterImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// positionLabels positions segment value labels and legend rows as Fyne objects
// for native Unicode support.
func (r *donutChartRenderer) positionLabels(cx, cy, radius float64, values []float64, w int) {
	d := r.widget
	n := len(d.mSegments)

	// Segment value labels at arc midpoints
	for len(d.mValueLabels) < n {
		txt := canvas.NewText("", color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		txt.TextSize = 11
		txt.Alignment = fyne.TextAlignCenter
		d.mValueLabels = append(d.mValueLabels, txt)
	}
	total := 0.0
	for _, v := range values {
		total += v
	}
	startAngle := -math.Pi / 2.0
	for i := 0; i < n; i++ {
		fraction := 0.0
		if total > 0 {
			fraction = values[i] / total
		}
		sweep := fraction * 2 * math.Pi
		midAngle := startAngle + sweep/2
		lx := cx + math.Cos(midAngle)*radius
		ly := cy + math.Sin(midAngle)*radius
		if d.mShowValues && values[i] > 0 {
			pct := int(fraction * 100)
			d.mValueLabels[i].Text = strconv.Itoa(pct) + "%"
			d.mValueLabels[i].Resize(fyne.NewSize(40, 14))
			d.mValueLabels[i].Move(fyne.NewPos(float32(lx)-20, float32(ly)-7))
		} else {
			d.mValueLabels[i].Text = ""
		}
		startAngle += sweep
	}
	for i := n; i < len(d.mValueLabels); i++ {
		d.mValueLabels[i].Text = ""
	}

	// Legend rows
	for len(d.mLegendLabels) < n {
		d.mLegendLabels = append(d.mLegendLabels, canvas.NewText("", d.mLegendColor))
		d.mLegendBoxes = append(d.mLegendBoxes, canvas.NewRectangle(color.Transparent))
	}
	if d.mShowLegend && n > 0 {
		itemHeight := 16.0
		boxSize := 10.0
		sw := float64(d.mStrokeWidth)
		legendX := cx + radius + sw/2 + 16
		legendStartY := cy - float64(n)*itemHeight/2
		if legendStartY < 5 {
			legendStartY = 5
		}
		for i, seg := range d.mSegments {
			y := legendStartY + float64(i)*itemHeight
			rowCenter := y + itemHeight/2

			segColor := seg.Color
			if segColor == nil {
				segColor = r.defaultColor(i)
			}
			box := d.mLegendBoxes[i]
			box.FillColor = segColor
			box.Resize(fyne.NewSize(float32(boxSize), float32(boxSize)))
			box.Move(fyne.NewPos(float32(legendX), float32(rowCenter-boxSize/2)))

			label := seg.Label
			if total > 0 && values[i] > 0 {
				pct := int(values[i] / total * 100)
				label = label + " " + strconv.Itoa(pct) + "%"
			}
			txt := d.mLegendLabels[i]
			txt.Text = label
			txt.Color = d.mLegendColor
			txt.TextSize = 11
			txt.Resize(fyne.NewSize(float32(w)-float32(legendX)-float32(boxSize)-14, 16))
			txt.Move(fyne.NewPos(float32(legendX+boxSize+6), float32(rowCenter-8)))
		}
	}
	for i := n; i < len(d.mLegendLabels); i++ {
		d.mLegendLabels[i].Text = ""
		d.mLegendBoxes[i].Hide()
	}
}

func (r *donutChartRenderer) drawArcSlice(img *image.NRGBA, cx, cy, radius, strokeWidth, startAngle, sweep float64, c color.Color) {
	halfSW := strokeWidth / 2
	innerR := radius - halfSW
	outerR := radius + halfSW
	innerSq := innerR * innerR
	outerSq := outerR * outerR

	bounds := img.Bounds()
	xMin := int(cx - outerR)
	xMax := int(cx + outerR)
	yMin := int(cy - outerR)
	yMax := int(cy + outerR)

	if xMin < bounds.Min.X {
		xMin = bounds.Min.X
	}
	if yMin < bounds.Min.Y {
		yMin = bounds.Min.Y
	}
	if xMax >= bounds.Max.X {
		xMax = bounds.Max.X - 1
	}
	if yMax >= bounds.Max.Y {
		yMax = bounds.Max.Y - 1
	}

	for y := yMin; y <= yMax; y++ {
		for x := xMin; x <= xMax; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			distSq := dx*dx + dy*dy

			if distSq >= innerSq && distSq <= outerSq {
				angle := math.Atan2(dy, dx)
				if r.angleInSlice(angle, startAngle, sweep) {
					r.setPixel(img, float64(x), float64(y), c)
				}
			}
		}
	}
}

func (r *donutChartRenderer) angleInSlice(angle, startAngle, sweep float64) bool {
	// Normalize
	norm := func(a float64) float64 {
		a = math.Remainder(a, 2*math.Pi)
		if a < 0 {
			a += 2 * math.Pi
		}
		return a
	}

	a := norm(angle)
	s := norm(startAngle)
	e := norm(startAngle + sweep)

	if s < e {
		return a >= s && a <= e
	}
	return a >= s || a <= e
}

func (r *donutChartRenderer) defaultColor(index int) color.Color {
	colors := []color.Color{
		color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		color.NRGBA{R: 100, G: 180, B: 100, A: 255},
		color.NRGBA{R: 255, G: 180, B: 50, A: 255},
		color.NRGBA{R: 255, G: 100, B: 100, A: 255},
		color.NRGBA{R: 180, G: 100, B: 255, A: 255},
		color.NRGBA{R: 50, G: 200, B: 200, A: 255},
	}
	return colors[index%len(colors)]
}

func (r *donutChartRenderer) lighten(c color.Color, amount float64) color.Color {
	rr, gg, bb, aa := c.RGBA()
	rv := int(rr >> 8)
	gv := int(gg >> 8)
	bv := int(bb >> 8)
	av := uint8(aa >> 8)
	// Lighten by mixing with white, clamping to avoid uint8 wrap-around.
	mix := func(ch int) uint8 {
		ch += int(float64(255-ch) * amount)
		if ch > 255 {
			ch = 255
		}
		return uint8(ch)
	}
	return color.NRGBA{R: mix(rv), G: mix(gv), B: mix(bv), A: av}
}

func (r *donutChartRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *donutChartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 200)
}

func (r *donutChartRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *donutChartRenderer) Objects() []fyne.CanvasObject {
	d := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(d.mValueLabels)+len(d.mLegendLabels)+len(d.mLegendBoxes))
	objs = append(objs, r.objects...)
	for _, txt := range d.mValueLabels {
		objs = append(objs, txt)
	}
	for _, txt := range d.mLegendLabels {
		objs = append(objs, txt)
	}
	for _, box := range d.mLegendBoxes {
		objs = append(objs, box)
	}
	return objs
}

func (r *donutChartRenderer) Destroy() {}

// animateToValues animates segment values.
func (d *DonutChart) animateToValues() {
	d.mAnimMutex.Lock()
	if d.mAnimation != nil {
		d.mAnimation.Stop()
	}
	targetValues := make([]float64, len(d.mSegments))
	startValues := make([]float64, len(d.mSegments))
	for i, s := range d.mSegments {
		targetValues[i] = s.Value
		startValues[i] = d.mAnimValues[i]
	}
	d.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(v float32) {
		d.mAnimMutex.Lock()
		for i := range d.mSegments {
			d.mAnimValues[i] = startValues[i] + float64(v)*(targetValues[i]-startValues[i])
		}
		d.mAnimMutex.Unlock()
		d.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	d.mAnimMutex.Lock()
	d.mAnimation = anim
	d.mAnimMutex.Unlock()
	anim.Start()
}

// Refresh refreshes the widget.
func (d *DonutChart) Refresh() {
	d.BaseWidget.Refresh()
}
