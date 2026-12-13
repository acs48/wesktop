// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ScatterPoint is a single X-Y sample.
type ScatterPoint struct {
	T time.Time
	V float64
}

// ScatterPlot is a single widget that plots two time series against each other in an
// X-Y plane. The two series must share the same frequency, start time and length; the
// i-th sample of series B is plotted against the i-th sample of series A. Both axes are
// auto-scaled from the data.
type ScatterPlot struct {
	widget.BaseWidget

	mTitle    string
	mXSeries  []ScatterPoint // X axis series
	mYSeries  []ScatterPoint // Y axis series
	mXTag     string
	mYTag     string
	mXUnit    string
	mYUnit    string
	mPointCol color.Color
	mGridCol  color.Color
	mLabelCol color.Color

	mShowGrid    bool
	mShowLabels  bool
	mPointRadius float64

	// hover state: pixel position of the pointer and the axis transform used to convert
	// it back to data coordinates
	mIsHovered bool
	mHoverX    float64
	mHoverY    float64
	// cached axis transform (set during render, used by hover)
	mXMin, mXMax, mYMin, mYMax         float64
	mChartL, mChartR, mChartT, mChartB float64

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mImg        *image.NRGBA
	mTitleText  *canvas.Text
	mXLabel     *canvas.Text
	mYLabel     *canvas.Text
	mXTicks     []*canvas.Text
	mYTicks     []*canvas.Text
	mHoverText  *canvas.Text
	mHoverBG    *canvas.Rectangle
}

// NewScatterPlot creates a new ScatterPlot widget.
func NewScatterPlot(title string) *ScatterPlot {
	s := &ScatterPlot{
		mTitle:       title,
		mPointCol:    color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		mGridCol:     color.NRGBA{R: 200, G: 200, B: 200, A: 70},
		mLabelCol:    theme.Color(theme.ColorNameForeground),
		mShowGrid:    true,
		mShowLabels:  true,
		mPointRadius: 2.5,
	}

	s.mBackground = canvas.NewRectangle(color.Transparent)
	s.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	s.mCanvas = canvas.NewRaster(NewScalingRasterSource(&s.mImg))

	s.mTitleText = canvas.NewText("", s.mLabelCol)
	s.mTitleText.Alignment = fyne.TextAlignCenter
	s.mTitleText.TextSize = 13
	s.mTitleText.TextStyle = fyne.TextStyle{Bold: true}

	s.mXLabel = canvas.NewText("", s.mLabelCol)
	s.mXLabel.Alignment = fyne.TextAlignCenter
	s.mXLabel.TextSize = 10
	s.mYLabel = canvas.NewText("", s.mLabelCol)
	s.mYLabel.Alignment = fyne.TextAlignCenter
	s.mYLabel.TextSize = 10

	s.mXTicks = make([]*canvas.Text, 0, 6)
	s.mYTicks = make([]*canvas.Text, 0, 6)

	s.mHoverText = canvas.NewText("", s.mLabelCol)
	s.mHoverText.TextSize = 10
	s.mHoverText.Hide()
	s.mHoverBG = canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 150})
	s.mHoverBG.Hide()

	s.ExtendBaseWidget(s)
	return s
}

// SetSeries sets the X and Y time series. Both must have the same length; each pair of
// samples is plotted as one point (X from xSeries, Y from ySeries).
func (s *ScatterPlot) SetSeries(xSeries, ySeries []ScatterPoint) {
	s.mXSeries = xSeries
	s.mYSeries = ySeries
	s.Refresh()
}

// SetTags sets the axis tag labels (e.g. "Temp", "Pressure").
func (s *ScatterPlot) SetTags(xTag, yTag string) {
	s.mXTag = xTag
	s.mYTag = yTag
	s.Refresh()
}

// SetUnits sets the axis unit labels.
func (s *ScatterPlot) SetUnits(xUnit, yUnit string) {
	s.mXUnit = xUnit
	s.mYUnit = yUnit
	s.Refresh()
}

// SetPointColor sets the scatter point color.
func (s *ScatterPlot) SetPointColor(c color.Color) {
	s.mPointCol = c
	s.Refresh()
}

// SetGridColor sets the grid line color.
func (s *ScatterPlot) SetGridColor(c color.Color) {
	s.mGridCol = c
	s.Refresh()
}

// SetPointRadius sets the radius of the plotted points.
func (s *ScatterPlot) SetPointRadius(r float64) {
	s.mPointRadius = r
	s.Refresh()
}

// SetShowGrid toggles grid lines.
func (s *ScatterPlot) SetShowGrid(show bool) {
	s.mShowGrid = show
	s.Refresh()
}

// SetShowLabels toggles axis labels and tick labels.
func (s *ScatterPlot) SetShowLabels(show bool) {
	s.mShowLabels = show
	s.Refresh()
}

// MinSize returns the minimum size.
func (s *ScatterPlot) MinSize() fyne.Size {
	return fyne.NewSize(320, 320)
}

// CreateRenderer returns the renderer.
func (s *ScatterPlot) CreateRenderer() fyne.WidgetRenderer {
	objs := []fyne.CanvasObject{s.mBackground, s.mCanvas, s.mTitleText, s.mXLabel, s.mYLabel, s.mHoverBG, s.mHoverText}
	return &scatterPlotRenderer{widget: s, objects: objs}
}

// Refresh refreshes the widget.
func (s *ScatterPlot) Refresh() {
	s.BaseWidget.Refresh()
}

// --- Renderer ---

type scatterPlotRenderer struct {
	widget  *ScatterPlot
	objects []fyne.CanvasObject
}

func (r *scatterPlotRenderer) Layout(size fyne.Size) {
	s := r.widget
	s.mBackground.Resize(size)
	s.mCanvas.Move(fyne.NewPos(0, 0))
	s.mCanvas.Resize(size)
	r.render(size)
}

func (r *scatterPlotRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *scatterPlotRenderer) Refresh() {
	s := r.widget
	s.mBackground.Refresh()
	s.mCanvas.Refresh()
	r.Layout(s.Size())
}

func (r *scatterPlotRenderer) Objects() []fyne.CanvasObject {
	s := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(s.mXTicks)+len(s.mYTicks))
	objs = append(objs, r.objects...)
	for _, o := range s.mXTicks {
		objs = append(objs, o)
	}
	for _, o := range s.mYTicks {
		objs = append(objs, o)
	}
	return objs
}

func (r *scatterPlotRenderer) Destroy() {}

// minMax returns the min and max of a value slice. Returns zero, zero if empty.
func minMax(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	mn, mx := vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return mn, mx
}

func (r *scatterPlotRenderer) render(size fyne.Size) {
	s := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(s.mImg, w, h)

	// pair up X and Y samples by index
	n := len(s.mXSeries)
	if len(s.mYSeries) < n {
		n = len(s.mYSeries)
	}

	if n == 0 {
		s.mImg = img
		s.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		r.positionTextObjects(size, 0, 0, 1, 1, false)
		return
	}

	xVals := make([]float64, n)
	yVals := make([]float64, n)
	for i := 0; i < n; i++ {
		xVals[i] = s.mXSeries[i].V
		yVals[i] = s.mYSeries[i].V
	}

	// auto-scale both axes with padding
	xMin, xMax := minMax(xVals)
	yMin, yMax := minMax(yVals)
	if xMin == xMax {
		xMin, xMax = xMin-1, xMax+1
	}
	if yMin == yMax {
		yMin, yMax = yMin-1, yMax+1
	}
	xPad := (xMax - xMin) * 0.05
	yPad := (yMax - yMin) * 0.05
	xMin, xMax = xMin-xPad, xMax+xPad
	yMin, yMax = yMin-yPad, yMax+yPad

	// layout geometry
	padLeft := 40.0
	padRight := 14.0
	padTop := 24.0
	if s.mTitle == "" {
		padTop = 8
	}
	padBottom := 30.0
	chartLeft := padLeft
	chartRight := float64(w) - padRight
	chartTop := padTop
	chartBottom := float64(h) - padBottom
	chartWidth := chartRight - chartLeft
	chartHeight := chartBottom - chartTop
	if chartWidth <= 0 || chartHeight <= 0 {
		s.mImg = img
		return
	}

	// cache the axis transform for hover coordinate mapping
	s.mXMin, s.mXMax = xMin, xMax
	s.mYMin, s.mYMax = yMin, yMax
	s.mChartL, s.mChartR = chartLeft, chartRight
	s.mChartT, s.mChartB = chartTop, chartBottom

	xRange := xMax - xMin
	yRange := yMax - yMin
	xToPix := func(v float64) float64 { return chartLeft + (v-xMin)/xRange*chartWidth }
	yToPix := func(v float64) float64 { return chartBottom - (v-yMin)/yRange*chartHeight }

	// grid
	if s.mShowGrid {
		xticks := niceTicks(xMin, xMax, 4)
		for _, tv := range xticks {
			y := yToPix(tv)
			drawHLinePx(img, chartLeft, chartRight, y, s.mGridCol)
		}
		yticks := niceTicks(yMin, yMax, 4)
		for _, tv := range yticks {
			x := xToPix(tv)
			drawVLinePx(img, x, chartTop, chartBottom, s.mGridCol)
		}
	}

	// points
	for i := 0; i < n; i++ {
		fillCirclePx(img, xToPix(xVals[i]), yToPix(yVals[i]), s.mPointRadius, s.mPointCol)
	}

	s.mImg = img
	s.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))

	r.positionTextObjects(size, xMin, xMax, yMin, yMax, true)
	r.positionHover()
}

// positionTextObjects positions the title, axis tags and tick labels.
func (r *scatterPlotRenderer) positionTextObjects(size fyne.Size, xMin, xMax, yMin, yMax float64, hasData bool) {
	s := r.widget
	w := float32(size.Width)

	if s.mTitle != "" {
		s.mTitleText.Text = s.mTitle
		s.mTitleText.Color = s.mLabelCol
		s.mTitleText.Resize(fyne.NewSize(w, 20))
		s.mTitleText.Move(fyne.NewPos(0, 2))
	} else {
		s.mTitleText.Text = ""
	}

	if !hasData {
		for _, t := range s.mXTicks {
			t.Text = ""
		}
		for _, t := range s.mYTicks {
			t.Text = ""
		}
		s.mXLabel.Text = ""
		s.mYLabel.Text = ""
		return
	}

	padLeft := 40.0
	padRight := 14.0
	padTop := 24.0
	if s.mTitle == "" {
		padTop = 8
	}
	padBottom := 30.0
	chartLeft := padLeft
	chartRight := float64(size.Width) - padRight
	chartTop := padTop
	chartBottom := float64(size.Height) - padBottom
	chartWidth := chartRight - chartLeft
	chartHeight := chartBottom - chartTop
	xRange := xMax - xMin
	yRange := yMax - yMin
	xToPix := func(v float64) float64 { return chartLeft + (v-xMin)/xRange*chartWidth }
	yToPix := func(v float64) float64 { return chartBottom - (v-yMin)/yRange*chartHeight }

	// X ticks
	xticks := niceTicks(xMin, xMax, 4)
	for len(s.mXTicks) < len(xticks) {
		txt := canvas.NewText("", s.mLabelCol)
		txt.TextSize = 10
		txt.Alignment = fyne.TextAlignCenter
		s.mXTicks = append(s.mXTicks, txt)
	}
	for i, tv := range xticks {
		txt := s.mXTicks[i]
		txt.Text = smartFormat(xMin, xMax, tv)
		txt.Color = s.mLabelCol
		txt.Resize(fyne.NewSize(70, 12))
		txt.Move(fyne.NewPos(float32(xToPix(tv))-35, float32(chartBottom)+4))
	}
	for i := len(xticks); i < len(s.mXTicks); i++ {
		s.mXTicks[i].Text = ""
	}

	// Y ticks
	yticks := niceTicks(yMin, yMax, 4)
	for len(s.mYTicks) < len(yticks) {
		txt := canvas.NewText("", s.mLabelCol)
		txt.TextSize = 10
		txt.Alignment = fyne.TextAlignTrailing
		s.mYTicks = append(s.mYTicks, txt)
	}
	for i, tv := range yticks {
		txt := s.mYTicks[i]
		txt.Text = smartFormat(yMin, yMax, tv)
		txt.Color = s.mLabelCol
		txt.Resize(fyne.NewSize(float32(padLeft-6), 12))
		txt.Move(fyne.NewPos(0, float32(yToPix(tv))-6))
	}
	for i := len(yticks); i < len(s.mYTicks); i++ {
		s.mYTicks[i].Text = ""
	}

	// axis tags
	xLabel := s.mXTag
	if xLabel == "" {
		xLabel = "X"
	}
	if s.mXUnit != "" {
		xLabel += " (" + s.mXUnit + ")"
	}
	s.mXLabel.Text = xLabel
	s.mXLabel.Color = s.mLabelCol
	s.mXLabel.Resize(fyne.NewSize(float32(chartWidth), 12))
	s.mXLabel.Move(fyne.NewPos(float32(chartLeft), float32(chartBottom)+18))

	yLabel := s.mYTag
	if yLabel == "" {
		yLabel = "Y"
	}
	if s.mYUnit != "" {
		yLabel += " (" + s.mYUnit + ")"
	}
	s.mYLabel.Text = yLabel
	s.mYLabel.Color = s.mLabelCol
	s.mYLabel.Resize(fyne.NewSize(12, float32(chartHeight)))
	s.mYLabel.Move(fyne.NewPos(4, float32(chartTop)+float32(chartHeight)/2-40))
}

// positionHover draws the hover coordinate label at the cached pointer position.
func (r *scatterPlotRenderer) positionHover() {
	s := r.widget
	if !s.mIsHovered {
		s.mHoverText.Hide()
		s.mHoverBG.Hide()
		return
	}
	if s.mXMax == s.mXMin || s.mYMax == s.mYMin || s.mChartR == s.mChartL || s.mChartB == s.mChartT {
		s.mHoverText.Hide()
		s.mHoverBG.Hide()
		return
	}

	xv := s.mXMin + (s.mHoverX-s.mChartL)/(s.mChartR-s.mChartL)*(s.mXMax-s.mXMin)
	yv := s.mYMin + (s.mChartB-s.mHoverY)/(s.mChartB-s.mChartT)*(s.mYMax-s.mYMin)

	text := smartFormat(s.mXMin, s.mXMax, xv) + ", " + smartFormat(s.mYMin, s.mYMax, yv)
	s.mHoverText.Text = text
	s.mHoverText.Color = s.mLabelCol
	s.mHoverText.TextSize = 10
	txtSize := fyne.MeasureText(text, s.mHoverText.TextSize, fyne.TextStyle{})
	pad := float32(4)
	labelW := txtSize.Width + 2*pad
	labelH := txtSize.Height + 2

	px := float32(s.mHoverX) + 10
	if px+labelW > s.Size().Width {
		px = float32(s.mHoverX) - labelW - 10
	}
	py := float32(s.mHoverY) + 10
	if py+labelH > s.Size().Height {
		py = float32(s.mHoverY) - labelH - 10
	}
	if px < 0 {
		px = 0
	}
	if py < 0 {
		py = 0
	}

	s.mHoverText.Resize(txtSize)
	s.mHoverText.Move(fyne.NewPos(px+pad, py))
	s.mHoverText.Show()
	s.mHoverBG.Resize(fyne.NewSize(labelW, labelH))
	s.mHoverBG.Move(fyne.NewPos(px, py))
	s.mHoverBG.Show()
}

// --- Interaction ---

var _ desktop.Hoverable = (*ScatterPlot)(nil)

// MouseIn implements desktop.Hoverable.
func (s *ScatterPlot) MouseIn(*desktop.MouseEvent) {
	s.mIsHovered = true
}

// MouseMoved implements desktop.Hoverable. Tracks the pointer position for the
// coordinate label.
func (s *ScatterPlot) MouseMoved(e *desktop.MouseEvent) {
	if !s.mIsHovered {
		s.mIsHovered = true
	}
	s.mHoverX = float64(e.Position.X)
	s.mHoverY = float64(e.Position.Y)
	s.Refresh()
}

// MouseOut implements desktop.Hoverable.
func (s *ScatterPlot) MouseOut() {
	s.mIsHovered = false
	s.mHoverText.Hide()
	s.mHoverBG.Hide()
	s.Refresh()
}
