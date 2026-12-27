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

// SparkLineMode defines how the sparkline is rendered.
type SparkLineMode int

// SparkLineMode values.
const (
	SparkLineModeLine       SparkLineMode = iota // Line chart with points
	SparkLineModeArea                            // Area chart with gradient fill
	SparkLineModeSmooth                          // Smooth curved line
	SparkLineModeSmoothArea                      // Smooth line with area fill
)

// SparkLine is a compact trend chart widget.
// Displays a series of data points as a line, area, or smooth curve.
// Supports animation, tooltips, grid lines, and axis labels.
// Ideal for dashboards to show trends alongside KPI values.
type SparkLine struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mPublisher dataconnector.DataPublisher

	mTitle      string        // Title/label
	mData       []float64     // Data points
	mLabels     []string      // Optional x-axis labels (nil = auto)
	mMode       SparkLineMode // Rendering mode
	mLineColor  color.Color   // Line/point color
	mAreaColor  color.Color   // Area fill color (top, fades to transparent)
	mPointColor color.Color   // Point marker color
	mGridColor  color.Color   // Grid line color
	mLabelColor color.Color   // Axis label color
	mTitleColor color.Color   // Title color

	mShowPoints  bool // Show point markers
	mShowArea    bool // Show area fill under line
	mShowGrid    bool // Show horizontal grid lines
	mShowXLabels bool // Show x-axis labels
	mShowYLabels bool // Show y-axis labels
	mShowTooltip bool // Show tooltip on hover
	mShowMinMax  bool // Show min/max labels on y-axis
	mAnimateDraw bool // Animate line drawing on data change
	mAnimationMs int  // Animation duration in ms

	mMinY float64 // Manual min y (0 = auto)
	mMaxY float64 // Manual max y (0 = auto)

	mPointRadius float64 // Radius of point markers

	// Internal state
	mAnimValue  float64 // Animation progress 0..1
	mAnimation  *fyne.Animation
	mAnimMutex  sync.Mutex
	mRenderer   *sparkLineRenderer // Stored renderer reference for animations
	mHoveredIdx int                // Currently hovered point index (-1 = none)
	mHoverPos   fyne.Position      // Hover position for tooltip

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mSparkImg   *image.NRGBA

	mTitleLabel *canvas.Text
	mYMinLabel  *canvas.Text
	mYMaxLabel  *canvas.Text
	mXLabels    []*canvas.Text
}

// NewSparkLine creates a new SparkLine widget.
func NewSparkLine(title string, data []float64) *SparkLine {
	s := &SparkLine{
		mTitle:       title,
		mData:        data,
		mMode:        SparkLineModeLine,
		mLineColor:   color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		mAreaColor:   color.NRGBA{R: 70, G: 130, B: 180, A: 80},
		mPointColor:  color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		mGridColor:   color.NRGBA{R: 200, G: 200, B: 200, A: 100},
		mLabelColor:  theme.Color(theme.ColorNameForeground),
		mTitleColor:  theme.Color(theme.ColorNameForeground),
		mShowPoints:  false,
		mShowArea:    false,
		mShowGrid:    true,
		mShowXLabels: true,
		mShowYLabels: true,
		mShowTooltip: true,
		mShowMinMax:  true,
		mAnimateDraw: true,
		mAnimationMs: 500,
		mPointRadius: 3,
		mAnimValue:   1,
		mHoveredIdx:  -1,
	}

	s.mBackground = canvas.NewRectangle(color.Transparent)
	s.mSparkImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	s.mCanvas = canvas.NewRaster(NewScalingRasterSource(&s.mSparkImg))

	s.mTitleLabel = canvas.NewText("", s.mTitleColor)
	s.mTitleLabel.TextSize = 13
	s.mYMinLabel = canvas.NewText("", s.mLabelColor)
	s.mYMinLabel.TextSize = 10
	s.mYMinLabel.Alignment = fyne.TextAlignTrailing
	s.mYMaxLabel = canvas.NewText("", s.mLabelColor)
	s.mYMaxLabel.TextSize = 10
	s.mYMaxLabel.Alignment = fyne.TextAlignTrailing
	s.mXLabels = make([]*canvas.Text, 0, 8)

	s.ExtendBaseWidget(s)
	return s
}

// SetValue sets the data points and triggers animation.
func (s *SparkLine) SetValue(data []float64) {
	s.mData = data
	s.mHoveredIdx = -1
	s.animateDraw()
}

// GetValue returns the current data points.
func (s *SparkLine) GetValue() []float64 {
	return s.mData
}

// SetTitle sets the title label.
func (s *SparkLine) SetTitle(title string) {
	s.mTitle = title
	s.Refresh()
}

// SetMode sets the rendering mode.
func (s *SparkLine) SetMode(mode SparkLineMode) {
	s.mMode = mode
	if mode == SparkLineModeArea || mode == SparkLineModeSmoothArea {
		s.mShowArea = true
	}
	s.Refresh()
}

// SetLineColor sets the line and point color.
func (s *SparkLine) SetLineColor(c color.Color) {
	s.mLineColor = c
	s.Refresh()
}

// SetAreaColor sets the area fill color.
func (s *SparkLine) SetAreaColor(c color.Color) {
	s.mAreaColor = c
	s.Refresh()
}

// SetShowPoints toggles point markers.
func (s *SparkLine) SetShowPoints(show bool) {
	s.mShowPoints = show
	s.Refresh()
}

// SetShowArea toggles area fill.
func (s *SparkLine) SetShowArea(show bool) {
	s.mShowArea = show
	s.Refresh()
}

// SetShowGrid toggles grid lines.
func (s *SparkLine) SetShowGrid(show bool) {
	s.mShowGrid = show
	s.Refresh()
}

// SetShowXLabels toggles x-axis labels.
func (s *SparkLine) SetShowXLabels(show bool) {
	s.mShowXLabels = show
	s.Refresh()
}

// SetShowYLabels toggles y-axis labels.
func (s *SparkLine) SetShowYLabels(show bool) {
	s.mShowYLabels = show
	s.Refresh()
}

// SetShowTooltip toggles hover tooltips.
func (s *SparkLine) SetShowTooltip(show bool) {
	s.mShowTooltip = show
	s.Refresh()
}

// SetShowMinMax toggles min/max y-axis labels.
func (s *SparkLine) SetShowMinMax(show bool) {
	s.mShowMinMax = show
	s.Refresh()
}

// SetAnimateDraw toggles draw animation.
func (s *SparkLine) SetAnimateDraw(animate bool) {
	s.mAnimateDraw = animate
	s.Refresh()
}

// SetAnimationDuration sets the animation duration in milliseconds.
func (s *SparkLine) SetAnimationDuration(ms int) {
	s.mAnimationMs = ms
}

// SetPointRadius sets the radius of point markers.
func (s *SparkLine) SetPointRadius(r float64) {
	s.mPointRadius = r
	s.Refresh()
}

// SetYRange sets manual y-axis range. Use (0, 0) for auto-scaling.
func (s *SparkLine) SetYRange(minY, maxY float64) {
	s.mMinY = minY
	s.mMaxY = maxY
	s.Refresh()
}

// SetLabels sets optional x-axis labels.
func (s *SparkLine) SetLabels(labels []string) {
	s.mLabels = labels
	s.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (s *SparkLine) SetPublisher(publisher dataconnector.DataPublisher) {
	if s.mPublisher != nil && s.mPublisher != publisher {
		s.mPublisher.RemoveListener(s)
	}
	s.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(s)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (s *SparkLine) NewDataReader() bool {
	if !s.IsListening() {
		return false
	}
	s.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (s *SparkLine) StopListening() {
	s.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (s *SparkLine) MinSize() fyne.Size {
	return fyne.NewSize(200, 200)
}

// CreateRenderer returns the renderer.
func (s *SparkLine) CreateRenderer() fyne.WidgetRenderer {
	r := &sparkLineRenderer{
		widget:  s,
		objects: []fyne.CanvasObject{s.mBackground, s.mCanvas, s.mTitleLabel, s.mYMinLabel, s.mYMaxLabel},
	}
	s.mRenderer = r
	return r
}

// sparkLineRenderer renders the SparkLine widget.
type sparkLineRenderer struct {
	widget  *SparkLine
	objects []fyne.CanvasObject
}

func (r *sparkLineRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *sparkLineRenderer) render(size fyne.Size) {
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(r.widget.mSparkImg, w, h)

	data := r.widget.mData
	if len(data) == 0 {
		r.widget.mSparkImg = img
		r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		return
	}

	// Layout margins
	paddingLeft := 10.0
	paddingRight := 10.0
	paddingTop := 10.0
	paddingBottom := 20.0

	if r.widget.mShowYLabels {
		paddingLeft = 40
	}
	if r.widget.mShowXLabels {
		paddingBottom = 30
	}
	if r.widget.mTitle != "" {
		paddingTop = 24
	}

	chartLeft := paddingLeft
	chartRight := float64(w) - paddingRight
	chartTop := paddingTop
	chartBottom := float64(h) - paddingBottom
	chartWidth := chartRight - chartLeft
	chartHeight := chartBottom - chartTop

	if chartWidth <= 0 || chartHeight <= 0 {
		r.widget.mSparkImg = img
		r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		return
	}

	// Compute y-range
	minY, maxY := r.computeYRange(data)
	if maxY == minY {
		yRange := math.Abs(minY)
		if yRange == 0 {
			yRange = 1
		}
		minY -= yRange
		maxY += yRange
	}
	yRange := maxY - minY

	// Animation: how many points to show
	r.widget.mAnimMutex.Lock()
	animProgress := r.widget.mAnimValue
	r.widget.mAnimMutex.Unlock()
	totalPoints := len(data)
	visiblePoints := int(math.Ceil(float64(totalPoints) * animProgress))
	if visiblePoints < 1 {
		visiblePoints = 1
	}
	visibleData := data[:visiblePoints]

	// Compute point positions
	var points []sparkPoint
	for i, v := range visibleData {
		x := chartLeft + float64(i)/float64(len(visibleData)-1)*chartWidth
		if len(visibleData) == 1 {
			x = chartLeft + chartWidth/2
		}
		normalizedY := (v - minY) / yRange
		y := chartBottom - normalizedY*chartHeight
		points = append(points, sparkPoint{x: x, y: y, val: v})
	}

	// Grid lines
	if r.widget.mShowGrid {
		gridCount := 4
		for i := 0; i <= gridCount; i++ {
			frac := float64(i) / float64(gridCount)
			yPos := chartTop + frac*chartHeight
			r.drawLine(img, chartLeft, yPos, chartRight, yPos, 1, r.widget.mGridColor)
		}
	}

	// Area fill
	if r.widget.mShowArea && len(points) > 1 {
		r.drawArea(img, points, chartBottom, r.widget.mAreaColor)
	}

	// Line
	if len(points) > 1 {
		smooth := r.widget.mMode == SparkLineModeSmooth || r.widget.mMode == SparkLineModeSmoothArea
		r.drawLineSeries(img, points, r.widget.mLineColor, 2, smooth)
	} else if len(points) == 1 {
		r.fillCircle(img, points[0].x, points[0].y, 2, r.widget.mLineColor)
	}

	// Point markers
	if r.widget.mShowPoints {
		for _, p := range points {
			radius := r.widget.mPointRadius
			r.fillCircle(img, p.x, p.y, radius, r.widget.mPointColor)
			// Border
			r.drawCircle(img, p.x, p.y, radius, 1, r.widget.mLineColor)
		}
	}

	r.positionLabels(chartLeft, chartTop, chartBottom, minY, maxY, points)

	r.widget.mSparkImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// positionLabels positions the title, y-axis and x-axis labels as Fyne text objects
// for native Unicode support.
func (r *sparkLineRenderer) positionLabels(chartLeft, chartTop, chartBottom, minY, maxY float64, points []sparkPoint) {
	s := r.widget

	// Title
	if s.mTitle != "" {
		s.mTitleLabel.Text = s.mTitle
		s.mTitleLabel.Color = s.mTitleColor
		s.mTitleLabel.Resize(fyne.NewSize(float32(s.mCanvas.Size().Width), 20))
		s.mTitleLabel.Move(fyne.NewPos(float32(chartLeft), 0))
	} else {
		s.mTitleLabel.Text = ""
	}

	// Y-axis labels (min/max)
	if s.mShowMinMax && s.mShowYLabels {
		s.mYMinLabel.Text = r.formatNumber(minY)
		s.mYMinLabel.Color = s.mLabelColor
		s.mYMinLabel.Resize(fyne.NewSize(36, 14))
		s.mYMinLabel.Move(fyne.NewPos(0, float32(chartTop)-2))

		s.mYMaxLabel.Text = r.formatNumber(maxY)
		s.mYMaxLabel.Color = s.mLabelColor
		s.mYMaxLabel.Resize(fyne.NewSize(36, 14))
		s.mYMaxLabel.Move(fyne.NewPos(0, float32(chartBottom)-10))
	} else {
		s.mYMinLabel.Text = ""
		s.mYMaxLabel.Text = ""
	}

	// X-axis labels
	labels := s.mLabels
	data := s.mData
	xCount := 0
	if s.mShowXLabels && len(points) > 0 {
		maxLabels := 6
		labelStep := 1
		if len(points) > maxLabels {
			labelStep = len(points) / maxLabels
		}
		for i := range points {
			if i%labelStep != 0 && i != len(points)-1 {
				continue
			}
			xCount++
		}
	}
	for len(s.mXLabels) < xCount {
		txt := canvas.NewText("", s.mLabelColor)
		txt.TextSize = 10
		txt.Alignment = fyne.TextAlignCenter
		s.mXLabels = append(s.mXLabels, txt)
	}
	idx := 0
	if s.mShowXLabels && len(points) > 0 {
		step := len(data) / len(points)
		maxLabels := 6
		labelStep := 1
		if len(points) > maxLabels {
			labelStep = len(points) / maxLabels
		}
		for i, p := range points {
			if i%labelStep != 0 && i != len(points)-1 {
				continue
			}
			var label string
			if labels != nil && i*step < len(labels) {
				label = labels[i*step]
			} else {
				label = strconv.Itoa(i * step)
			}
			txt := s.mXLabels[idx]
			txt.Text = label
			txt.Color = s.mLabelColor
			txt.Resize(fyne.NewSize(60, 14))
			txt.Move(fyne.NewPos(float32(p.x-30), float32(chartBottom+2)))
			idx++
		}
	}
	for i := idx; i < len(s.mXLabels); i++ {
		s.mXLabels[i].Text = ""
	}
}

// computeYRange determines the y-axis range.
func (r *sparkLineRenderer) computeYRange(data []float64) (float64, float64) {
	if r.widget.mMinY != 0 || r.widget.mMaxY != 0 {
		minY := r.widget.mMinY
		maxY := r.widget.mMaxY
		if minY == 0 {
			minY = r.minValue(data)
		}
		if maxY == 0 {
			maxY = r.maxValue(data)
		}
		return minY, maxY
	}
	minY := r.minValue(data)
	maxY := r.maxValue(data)
	// Add 5% padding
	padding := (maxY - minY) * 0.05
	if padding == 0 {
		padding = 1
	}
	return minY - padding, maxY + padding
}

func (r *sparkLineRenderer) minValue(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	min := data[0]
	for _, v := range data[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func (r *sparkLineRenderer) maxValue(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func (r *sparkLineRenderer) formatNumber(v float64) string {
	if math.Abs(v) >= 1000 {
		return strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
	}
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// sparkPoint represents a rendered point position.
type sparkPoint struct {
	x, y float64
	val  float64
}

// drawArea draws a filled area under the line with gradient fade.
func (r *sparkLineRenderer) drawArea(img *image.NRGBA, points []sparkPoint, bottomY float64, baseColor color.Color) {
	if len(points) < 2 {
		return
	}
	bounds := img.Bounds()
	maxW := bounds.Max.X

	for x := int(points[0].x); x < int(points[len(points)-1].x)+1; x++ {
		if x < bounds.Min.X || x >= maxW {
			continue
		}
		// Find which segment this x falls in
		segIdx := 0
		for i := 0; i < len(points)-1; i++ {
			if float64(x) >= points[i].x && float64(x) <= points[i+1].x {
				segIdx = i
				break
			}
		}
		if float64(x) > points[len(points)-1].x {
			segIdx = len(points) - 2
		}

		segW := points[segIdx+1].x - points[segIdx].x
		if segW == 0 {
			segW = 1
		}
		t := (float64(x) - points[segIdx].x) / segW
		lineY := points[segIdx].y + (points[segIdx+1].y-points[segIdx].y)*t

		// Gradient: full alpha at line, fading toward bottom
		for y := int(lineY); y < int(bottomY); y++ {
			if y < bounds.Min.Y || y >= bounds.Max.Y {
				continue
			}
			dist := (float64(y) - lineY) / (bottomY - lineY)
			alpha := uint8(255 * (1 - dist))
			if bc, ok := baseColor.(color.NRGBA); ok {
				faded := color.NRGBA{R: bc.R, G: bc.G, B: bc.B, A: alpha}
				img.Set(x, y, faded)
			}
		}
	}
}

// drawLineSeries draws a connected line through points.
func (r *sparkLineRenderer) drawLineSeries(img *image.NRGBA, points []sparkPoint, c color.Color, width float64, smooth bool) {
	if len(points) < 2 {
		return
	}
	if !smooth {
		for i := 0; i < len(points)-1; i++ {
			r.drawLine(img, points[i].x, points[i].y, points[i+1].x, points[i+1].y, width, c)
		}
		return
	}
	// Smooth curve using Catmull-Rom spline
	for i := 0; i < len(points)-1; i++ {
		p0Idx := i - 1
		if p0Idx < 0 {
			p0Idx = 0
		}
		p3Idx := i + 2
		if p3Idx >= len(points) {
			p3Idx = len(points) - 1
		}
		p0 := points[p0Idx]
		p1 := points[i]
		p2 := points[i+1]
		p3 := points[p3Idx]
		r.drawCatmullRomSegment(img, p0, p1, p2, p3, width, c)
	}
}

// drawCatmullRomSegment draws a smooth Catmull-Rom spline segment.
func (r *sparkLineRenderer) drawCatmullRomSegment(img *image.NRGBA, p0, p1, p2, p3 sparkPoint, width float64, c color.Color) {
	steps := 20
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		t2 := t * t
		t3 := t2 * t

		x := 0.5 * ((2 * p1.x) + (-p0.x+p2.x)*t + (2*p0.x-5*p1.x+4*p2.x-p3.x)*t2 + (-p0.x+3*p1.x-3*p2.x+p3.x)*t3)
		y := 0.5 * ((2 * p1.y) + (-p0.y+p2.y)*t + (2*p0.y-5*p1.y+4*p2.y-p3.y)*t2 + (-p0.y+3*p1.y-3*p2.y+p3.y)*t3)

		if i == 0 {
			r.setPixel(img, x, y, c)
		}
		// Draw with width
		for wx := -width / 2; wx <= width/2; wx++ {
			for wy := -width / 2; wy <= width/2; wy++ {
				r.setPixel(img, x+float64(wx), y+float64(wy), c)
			}
		}
	}
}

// drawLine draws a line between two points.
func (r *sparkLineRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, width float64, c color.Color) {
	drawLinePx(img, x1, y1, x2, y2, width, c)
}

// fillCircle draws a filled circle.
func (r *sparkLineRenderer) fillCircle(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	fillCirclePx(img, cx, cy, radius, c)
}

// drawCircle draws a circle outline.
func (r *sparkLineRenderer) drawCircle(img *image.NRGBA, cx, cy, radius float64, width float64, c color.Color) {
	drawCircleOutlinePx(img, cx, cy, radius, width, c)
}

// setPixel sets a single pixel with bounds checking.
func (r *sparkLineRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *sparkLineRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 100)
}

func (r *sparkLineRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *sparkLineRenderer) Objects() []fyne.CanvasObject {
	s := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(s.mXLabels))
	objs = append(objs, r.objects...)
	for _, txt := range s.mXLabels {
		objs = append(objs, txt)
	}
	return objs
}

func (r *sparkLineRenderer) Destroy() {}

// animateDraw animates the line drawing from left to right.
func (s *SparkLine) animateDraw() {
	if !s.mAnimateDraw {
		s.mAnimMutex.Lock()
		s.mAnimValue = 1
		s.mAnimMutex.Unlock()
		s.Refresh()
		return
	}

	s.mAnimMutex.Lock()
	if s.mAnimation != nil {
		s.mAnimation.Stop()
	}
	startVal := s.mAnimValue
	s.mAnimMutex.Unlock()

	duration := time.Duration(s.mAnimationMs) * time.Millisecond
	if duration <= 0 {
		duration = 500 * time.Millisecond
	}

	anim := fyne.NewAnimation(duration, func(v float32) {
		s.mAnimMutex.Lock()
		s.mAnimValue = startVal + float64(v)*(1-startVal)
		s.mAnimMutex.Unlock()
		if s.mRenderer != nil {
			s.mRenderer.Layout(s.Size())
			s.mCanvas.Refresh()
		}
	})
	anim.Curve = fyne.AnimationEaseOut

	s.mAnimMutex.Lock()
	s.mAnimation = anim
	s.mAnimMutex.Unlock()
	anim.Start()
}

// Refresh refreshes the widget.
func (s *SparkLine) Refresh() {
	s.BaseWidget.Refresh()
}
