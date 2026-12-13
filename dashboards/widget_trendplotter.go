// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image"
	"image/color"
	"sort"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// TrendPoint is a single time-series sample.
type TrendPoint struct {
	T time.Time
	V float64
}

// TrendAggregate defines how the plotter summarizes the values that fall within a
// single pixel column when the data is denser than the pixel resolution.
type TrendAggregate int

const (
	// TrendAggAuto uses MinMax when more than one sample falls in a column,
	// otherwise it draws a single point.
	TrendAggAuto TrendAggregate = iota
	// TrendAggMinMax draws a vertical line covering the min..max range of the
	// samples in each column.
	TrendAggMinMax
	// TrendAggAvg draws a single point at the column mean.
	TrendAggAvg
	// TrendAggMedian draws a single point at the column median.
	TrendAggMedian
)

// TrendSeries is one line within a TrendPlotter. All series in a plotter share that
// plotter's single Y axis (auto-scaled from the union of the visible series).
type TrendSeries struct {
	Tag         string
	Description string
	Unit        string
	Color       color.Color // nil = default palette
	Points      []TrendPoint
	Aggregate   TrendAggregate
	Hidden      bool // when true, the series is not rendered (default visible)
}

// label describes a single cursor value readout, anchored at its series trend Y.
type label struct {
	text  string
	color color.Color
	valY  float32
}

// columnSummary is the aggregated value(s) for one series within one pixel column.
type columnSummary struct {
	hasData bool
	count   int
	min     float64
	max     float64
	avg     float64
	median  float64
}

// TrendPlotter is a subwidget of TrendManager. It plots one or more time series on a
// single auto-shared Y axis, plus vertical gridlines, time labels, and a per-series
// value readout at the shared cursor time. It does NOT manage the time (X) axis or the
// cursor itself: those are owned and broadcast by the TrendManager.
type TrendPlotter struct {
	widget.BaseWidget

	mManager *TrendManager

	mSeries []TrendSeries
	mTitle  string
	mUnit   string

	// shared state pushed by the manager (always concrete after a push)
	mTimeFormat string
	mStartTime  time.Time
	mEndTime    time.Time
	mCursorTime time.Time

	// position within the manager stack
	isFirstPlot bool
	isLastPlot  bool

	mShowGrid      bool
	mShowYLabels   bool
	mGridColor     color.Color
	mLabelColor    color.Color
	mBaselineColor color.Color
	mGridCount     int

	// per-column summaries: [series][column]
	mColumns [][]columnSummary

	// rendering
	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mImg        *image.NRGBA
	mTitleText  *canvas.Text
	mYLabels    []*canvas.Text
	mXLabels    []*canvas.Text
	mTimeText   *canvas.Text
	mTimeBG     *canvas.Rectangle
	mDateText   *canvas.Text
	mCursorBar  *canvas.Rectangle
	mValueTexts []*canvas.Text
	mValueBG    []*canvas.Rectangle
}

// NewTrendPlotter creates a new TrendPlotter bound to the given manager. Callers
// normally obtain plotters via TrendManager.AddPlotter instead of directly.
func NewTrendPlotter(manager *TrendManager) *TrendPlotter {
	p := &TrendPlotter{
		mManager:       manager,
		mTimeFormat:    "2006-01-02 15:04:05",
		mShowGrid:      true,
		mShowYLabels:   true,
		mGridColor:     color.NRGBA{R: 200, G: 200, B: 200, A: 70},
		mLabelColor:    theme.Color(theme.ColorNameForeground),
		mBaselineColor: color.NRGBA{R: 160, G: 160, B: 160, A: 180},
		mGridCount:     4,
	}

	p.mBackground = canvas.NewRectangle(color.Transparent)
	p.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	p.mCanvas = canvas.NewRaster(NewScalingRasterSource(&p.mImg))

	p.mTitleText = canvas.NewText("", p.mLabelColor)
	p.mTitleText.Alignment = fyne.TextAlignCenter
	p.mTitleText.TextSize = 12
	p.mTitleText.TextStyle = fyne.TextStyle{Bold: true}

	p.mYLabels = make([]*canvas.Text, 0, 8)
	p.mXLabels = make([]*canvas.Text, 0, 6)
	p.mTimeText = canvas.NewText("", p.mLabelColor)
	p.mTimeText.Alignment = fyne.TextAlignLeading
	p.mTimeText.TextSize = 10
	p.mTimeText.Hide()
	p.mTimeBG = canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 180})
	p.mTimeBG.Hide()
	p.mDateText = canvas.NewText("", p.mLabelColor)
	p.mDateText.Alignment = fyne.TextAlignLeading
	p.mDateText.TextSize = 10
	p.mDateText.Hide()

	p.mCursorBar = canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 120})
	p.mCursorBar.Hide()

	p.mValueTexts = make([]*canvas.Text, 0, 4)
	p.mValueBG = make([]*canvas.Rectangle, 0, 4)

	p.ExtendBaseWidget(p)
	return p
}

// --- Public API ---

// SetSeries replaces all series on this plotter.
func (p *TrendPlotter) SetSeries(series []TrendSeries) {
	p.mSeries = series
	p.ensurePools()
	p.Refresh()
	p.dataChanged()
}

// AddSeries appends a series to this plotter.
func (p *TrendPlotter) AddSeries(s TrendSeries) {
	p.mSeries = append(p.mSeries, s)
	p.ensurePools()
	p.Refresh()
	p.dataChanged()
}

// RemoveSeries removes the series at the given index.
func (p *TrendPlotter) RemoveSeries(index int) {
	if index < 0 || index >= len(p.mSeries) {
		return
	}
	p.mSeries = append(p.mSeries[:index], p.mSeries[index+1:]...)
	p.Refresh()
	p.dataChanged()
}

// dataChanged notifies the manager that this plotter's data changed so it can recompute
// and re-broadcast the auto-fit time window.
func (p *TrendPlotter) dataChanged() {
	if p.mManager != nil {
		p.mManager.notifyDataChanged()
	}
}

// Series returns the current series of this plotter.
func (p *TrendPlotter) Series() []TrendSeries {
	return p.mSeries
}

// SetTitle sets this plotter's title.
func (p *TrendPlotter) SetTitle(title string) {
	p.mTitle = title
	p.Refresh()
}

// Title returns this plotter's title.
func (p *TrendPlotter) Title() string {
	return p.mTitle
}

// SetUnit sets the fallback unit label for this plotter.
func (p *TrendPlotter) SetUnit(unit string) {
	p.mUnit = unit
	p.Refresh()
}

// Unit returns this plotter's fallback unit.
func (p *TrendPlotter) Unit() string {
	return p.mUnit
}

// SetShowGrid toggles horizontal gridlines.
func (p *TrendPlotter) SetShowGrid(show bool) {
	p.mShowGrid = show
	p.Refresh()
}

// SetShowYLabels toggles Y-axis labels.
func (p *TrendPlotter) SetShowYLabels(show bool) {
	p.mShowYLabels = show
	p.Refresh()
}

// SetGridColor sets the gridline color.
func (p *TrendPlotter) SetGridColor(c color.Color) {
	p.mGridColor = c
	p.Refresh()
}

// SetLabelColor sets the label color.
func (p *TrendPlotter) SetLabelColor(c color.Color) {
	p.mLabelColor = c
	p.Refresh()
}

// SetBaselineColor sets the zero-baseline color.
func (p *TrendPlotter) SetBaselineColor(c color.Color) {
	p.mBaselineColor = c
	p.Refresh()
}

// dataTimeRange returns the union time range of this plotter's points, or zero times
// if it has no data.
func (p *TrendPlotter) dataTimeRange() (time.Time, time.Time) {
	var minT, maxT time.Time
	for _, s := range p.mSeries {
		if s.Hidden {
			continue
		}
		for _, pt := range s.Points {
			if minT.IsZero() || pt.T.Before(minT) {
				minT = pt.T
			}
			if maxT.IsZero() || pt.T.After(maxT) {
				maxT = pt.T
			}
		}
	}
	return minT, maxT
}

// MinSize returns the minimum size.
func (p *TrendPlotter) MinSize() fyne.Size {
	return fyne.NewSize(320, 140)
}

// CreateRenderer returns the renderer.
func (p *TrendPlotter) CreateRenderer() fyne.WidgetRenderer {
	objs := []fyne.CanvasObject{p.mBackground, p.mCanvas, p.mTitleText,
		p.mTimeBG, p.mTimeText, p.mDateText, p.mCursorBar}
	return &trendPlotterRenderer{widget: p, objects: objs}
}

// Refresh refreshes the widget.
func (p *TrendPlotter) Refresh() {
	p.BaseWidget.Refresh()
}

// ensurePools grows the native text pools to match the current series layout.
func (p *TrendPlotter) ensurePools() {
	for len(p.mValueTexts) < len(p.mSeries) {
		txt := canvas.NewText("", p.mLabelColor)
		txt.Alignment = fyne.TextAlignLeading
		txt.TextSize = 10
		txt.Hide()
		p.mValueTexts = append(p.mValueTexts, txt)

		bg := canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 150})
		bg.Hide()
		p.mValueBG = append(p.mValueBG, bg)
	}
}

// --- Renderer ---

type trendPlotterRenderer struct {
	widget  *TrendPlotter
	objects []fyne.CanvasObject
}

func (r *trendPlotterRenderer) Layout(size fyne.Size) {
	p := r.widget
	p.mBackground.Resize(size)
	p.mCanvas.Move(fyne.NewPos(0, 0))
	p.mCanvas.Resize(size)
	r.render(size)
}

func (r *trendPlotterRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *trendPlotterRenderer) Refresh() {
	p := r.widget
	p.mBackground.Refresh()
	p.mCanvas.Refresh()
	r.Layout(p.Size())
}

func (r *trendPlotterRenderer) Objects() []fyne.CanvasObject {
	p := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(p.mYLabels)+len(p.mXLabels)+len(p.mValueTexts)+len(p.mValueBG))
	objs = append(objs, r.objects...)
	for _, o := range p.mYLabels {
		objs = append(objs, o)
	}
	for _, o := range p.mXLabels {
		objs = append(objs, o)
	}
	// interleave each value label background BEFORE its text so the text is not covered
	n := len(p.mValueBG)
	if len(p.mValueTexts) > n {
		n = len(p.mValueTexts)
	}
	for i := 0; i < n; i++ {
		if i < len(p.mValueBG) {
			objs = append(objs, p.mValueBG[i])
		}
		if i < len(p.mValueTexts) {
			objs = append(objs, p.mValueTexts[i])
		}
	}
	return objs
}

func (r *trendPlotterRenderer) Destroy() {}

// effectiveWindow returns the plotter's visible time window. The manager always pushes
// a concrete window, but this guards against zero values.
func (r *trendPlotterRenderer) effectiveWindow() (time.Time, time.Time) {
	p := r.widget
	if !p.mStartTime.IsZero() && !p.mEndTime.IsZero() && !p.mEndTime.Equal(p.mStartTime) {
		return p.mStartTime, p.mEndTime
	}
	minT, maxT := p.dataTimeRange()
	if minT.IsZero() || maxT.Equal(minT) {
		now := time.Now()
		return now.Add(-time.Hour), now
	}
	pad := maxT.Sub(minT) / 20
	return minT.Add(-pad), maxT.Add(pad)
}

// paneYRange returns the [min,max] Y range for this plotter, auto-scaled from the union
// of all visible series within the visible window.
func (r *trendPlotterRenderer) paneYRange(start, end time.Time) (float64, float64) {
	p := r.widget
	var minY, maxY float64
	found := false
	for si := range p.mSeries {
		s := &p.mSeries[si]
		if s.Hidden {
			continue
		}
		for _, pt := range s.Points {
			if pt.T.Before(start) || pt.T.After(end) {
				continue
			}
			if !found {
				minY, maxY = pt.V, pt.V
				found = true
			} else {
				if pt.V < minY {
					minY = pt.V
				}
				if pt.V > maxY {
					maxY = pt.V
				}
			}
		}
	}
	if !found {
		return -1, 1
	}
	if minY == maxY {
		minY, maxY = minY-1, maxY+1
	}
	pad := (maxY - minY) * 0.05
	return minY - pad, maxY + pad
}

type plotGeom struct {
	top, bottom float64
	minY, maxY  float64
	yRange      float64
}

func (g plotGeom) yToPix(v float64) float64 {
	if g.yRange <= 0 {
		return g.bottom
	}
	frac := (v - g.minY) / g.yRange
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	return g.bottom - frac*(g.bottom-g.top)
}

func (r *trendPlotterRenderer) render(size fyne.Size) {
	p := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(p.mImg, w, h)

	if len(p.mSeries) == 0 {
		p.mImg = img
		p.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		r.positionTextObjects(size, plotGeom{}, false)
		return
	}

	// Layout geometry
	padLeft := float32(14)
	if p.mShowYLabels {
		padLeft = 56
	}
	padRight := float32(14)
	// the title is overlaid on the plot area (top-center) rather than reserving a strip
	padTop := float32(4)
	padBottom := float32(16) // room for time/date row
	chartLeft := float64(padLeft)
	chartRight := float64(size.Width) - float64(padRight)
	chartTop := float64(padTop)
	chartBottom := float64(size.Height) - float64(padBottom)
	if chartRight <= chartLeft || chartBottom <= chartTop {
		p.mImg = img
		p.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
		return
	}

	start, end := r.effectiveWindow()
	xSec := end.Sub(start).Seconds()
	if xSec <= 0 {
		xSec = 1
	}

	minY, maxY := r.paneYRange(start, end)
	g := plotGeom{
		top:    chartTop,
		bottom: chartBottom,
		minY:   minY,
		maxY:   maxY,
		yRange: maxY - minY,
	}

	// Build per-column summaries
	r.buildColumns(img, chartLeft, chartRight, start, end, xSec)

	// Draw grid + baseline + data
	r.drawGridAndData(img, g, chartLeft, chartRight, start, end, xSec)

	p.mImg = img
	p.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))

	r.positionTextObjects(size, g, true)
}

// buildColumns aggregates each series into per-column summaries for rendering and
// cursor hit-testing.
func (r *trendPlotterRenderer) buildColumns(img *image.NRGBA, chartLeft, chartRight float64, start, end time.Time, xSec float64) {
	p := r.widget
	colCount := int(chartRight - chartLeft)
	if colCount < 1 {
		colCount = 1
	}

	p.mColumns = make([][]columnSummary, len(p.mSeries))
	xToCol := func(tm time.Time) int {
		frac := tm.Sub(start).Seconds() / xSec
		c := int(frac * float64(colCount))
		if c < 0 {
			c = 0
		}
		if c >= colCount {
			c = colCount - 1
		}
		return c
	}

	for si := range p.mSeries {
		s := &p.mSeries[si]
		p.mColumns[si] = make([]columnSummary, colCount)
		if s.Hidden {
			continue
		}
		var medianBuf [][]float64
		if s.Aggregate == TrendAggMedian {
			medianBuf = make([][]float64, colCount)
		}
		for _, pt := range s.Points {
			if pt.T.Before(start) || pt.T.After(end) {
				continue
			}
			c := xToCol(pt.T)
			col := &p.mColumns[si][c]
			if !col.hasData {
				col.hasData = true
				col.min = pt.V
				col.max = pt.V
				col.avg = pt.V
				col.count = 1
			} else {
				col.count++
				if pt.V < col.min {
					col.min = pt.V
				}
				if pt.V > col.max {
					col.max = pt.V
				}
				col.avg += pt.V
			}
			if medianBuf != nil {
				medianBuf[c] = append(medianBuf[c], pt.V)
			}
		}
		for c := range p.mColumns[si] {
			col := &p.mColumns[si][c]
			if !col.hasData {
				continue
			}
			col.avg /= float64(col.count)
			if medianBuf != nil {
				col.median = medianValue(medianBuf[c])
			}
		}
	}
}

// medianValue returns the median of the given values. It sorts the slice in place.
// Returns 0 for an empty slice.
func medianValue(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	mid := len(vals) / 2
	if len(vals)%2 == 0 {
		return (vals[mid-1] + vals[mid]) / 2
	}
	return vals[mid]
}

// drawGridAndData draws gridlines, baselines, and the per-series data.
func (r *trendPlotterRenderer) drawGridAndData(img *image.NRGBA, g plotGeom, chartLeft, chartRight float64, start, end time.Time, xSec float64) {
	p := r.widget
	if p.mShowGrid {
		ticks := niceTicks(g.minY, g.maxY, p.mGridCount)
		for _, tv := range ticks {
			y := g.yToPix(tv)
			drawHLinePx(img, chartLeft, chartRight, y, p.mGridColor)
		}
	}
	if g.minY <= 0 && g.maxY >= 0 {
		y := g.yToPix(0)
		drawHLinePx(img, chartLeft, chartRight, y, p.mBaselineColor)
	}

	// vertical time gridlines (drawn by every plotter so they align)
	for _, tv := range r.timeTicks(start, end, 8) {
		frac := tv.Sub(start).Seconds() / xSec
		if frac < 0 || frac > 1 {
			continue
		}
		x := chartLeft + frac*(chartRight-chartLeft)
		drawVLinePx(img, x, g.top, g.bottom, p.mGridColor)
	}

	for si := range p.mSeries {
		s := &p.mSeries[si]
		if s.Hidden {
			continue
		}
		c := s.Color
		if c == nil {
			c = defaultSeriesColor(si)
		}
		r.drawSeries(img, g, si, s, chartLeft, chartRight, c)
	}
}

// timeTicks returns up to maxTicks evenly spaced times across [start, end].
func (r *trendPlotterRenderer) timeTicks(start, end time.Time, maxTicks int) []time.Time {
	dur := end.Sub(start)
	if dur <= 0 || maxTicks < 2 {
		return []time.Time{start}
	}
	ticks := make([]time.Time, 0, maxTicks)
	for i := 0; i < maxTicks; i++ {
		f := float64(i) / float64(maxTicks-1)
		ticks = append(ticks, start.Add(time.Duration(float64(dur)*f)))
	}
	return ticks
}

// drawSeries draws one series using its per-column summaries.
func (r *trendPlotterRenderer) drawSeries(img *image.NRGBA, g plotGeom, si int, series *TrendSeries, chartLeft, chartRight float64, lineColor color.Color) {
	p := r.widget
	cols := p.mColumns[si]
	agg := series.Aggregate
	if agg == TrendAggAuto {
		multi := false
		for _, c := range cols {
			if c.hasData && c.count > 1 {
				multi = true
				break
			}
		}
		if multi {
			agg = TrendAggMinMax
		} else {
			agg = TrendAggAvg
		}
	}

	// representative Y per column (used to connect columns into a trend line)
	rep := func(col *columnSummary) float64 {
		switch agg {
		case TrendAggMinMax:
			return (col.min + col.max) / 2
		default:
			return col.avg
		}
	}

	// marker radius: use a larger circle when the series is sparse (few data columns) so
	// the real data points stand out; dense series keep small dots to avoid a solid band.
	dataCols := 0
	for c := range cols {
		if cols[c].hasData {
			dataCols++
		}
	}
	markerR := 1.5
	if dataCols > 0 && dataCols*3 < len(cols) {
		markerR = 4
	}

	prevCol := -1
	var prevX, prevY float64
	for c, col := range cols {
		if !col.hasData {
			continue
		}
		x := chartLeft + float64(c) + 0.5
		switch agg {
		case TrendAggMinMax:
			yMax := g.yToPix(col.max)
			yMin := g.yToPix(col.min)
			drawVLinePx(img, x, yMin, yMax, lineColor)
		case TrendAggAvg:
			fillCirclePx(img, x, g.yToPix(col.avg), markerR, lineColor)
		case TrendAggMedian:
			fillCirclePx(img, x, g.yToPix(col.median), markerR, lineColor)
		}
		// connect consecutive data columns into a line so sparse and dense data both show
		// a trend. Connecting across gaps (sparse series) links the scattered points.
		curY := g.yToPix(rep(&col))
		if prevCol >= 0 {
			drawLinePx(img, prevX, prevY, x, curY, 1, lineColor)
		}
		prevCol = c
		prevX = x
		prevY = curY
	}
}

// positionTextObjects positions the title, axis labels, time/date rows, and the cursor
// bar and per-series value readouts.
func (r *trendPlotterRenderer) positionTextObjects(size fyne.Size, g plotGeom, hasData bool) {
	p := r.widget

	if p.mTitle != "" {
		p.mTitleText.Text = p.mTitle
		p.mTitleText.Color = p.mLabelColor
		// overlay centered over the chart area, at the top of the plot region
		titleW := fyne.MeasureText(p.mTitle, p.mTitleText.TextSize, p.mTitleText.TextStyle).Width + 8
		padL := float32(14)
		if p.mShowYLabels {
			padL = 56
		}
		cx := padL + (size.Width-padL-14)/2
		p.mTitleText.Resize(fyne.NewSize(titleW, 18))
		p.mTitleText.Move(fyne.NewPos(cx-titleW/2, 2))
		p.mTitleText.Show()
	} else {
		p.mTitleText.Text = ""
		p.mTitleText.Hide()
	}

	if !hasData {
		for _, txt := range p.mYLabels {
			txt.Text = ""
		}
		for _, txt := range p.mXLabels {
			txt.Text = ""
		}
		p.mTimeText.Hide()
		p.mTimeBG.Hide()
		p.mDateText.Hide()
		p.mCursorBar.Hide()
		r.hideValueReadouts(0)
		return
	}

	start, end := r.effectiveWindow()
	xSec := end.Sub(start).Seconds()
	if xSec <= 0 {
		xSec = 1
	}

	padLeft := float32(14)
	if p.mShowYLabels {
		padLeft = 56
	}
	padRight := float32(14)
	chartLeft := float64(padLeft)
	chartRight := float64(size.Width) - float64(padRight)

	// Y labels from nice ticks
	ticks := niceTicks(g.minY, g.maxY, p.mGridCount)
	for len(p.mYLabels) < len(ticks) {
		txt := canvas.NewText("", p.mLabelColor)
		txt.TextSize = 10
		txt.Alignment = fyne.TextAlignTrailing
		p.mYLabels = append(p.mYLabels, txt)
	}
	for i, tv := range ticks {
		y := g.yToPix(tv)
		txt := p.mYLabels[i]
		txt.Text = smartFormat(g.minY, g.maxY, tv)
		txt.Color = p.mLabelColor
		txt.Resize(fyne.NewSize(padLeft-4, 14))
		txt.Move(fyne.NewPos(0, float32(y)-7))
	}
	for i := len(ticks); i < len(p.mYLabels); i++ {
		p.mYLabels[i].Text = ""
	}

	// mTimeText is used for the cursor timestamp (drawn in positionCursor)

	if p.isLastPlot {
		xticks := r.timeTicks(start, end, 6)
		for len(p.mXLabels) < len(xticks) {
			txt := canvas.NewText("", p.mLabelColor)
			txt.TextSize = 10
			txt.Alignment = fyne.TextAlignCenter
			p.mXLabels = append(p.mXLabels, txt)
		}
		for i, tv := range xticks {
			frac := tv.Sub(start).Seconds() / xSec
			x := float32(chartLeft) + float32(frac)*(float32(chartRight)-float32(chartLeft))
			txt := p.mXLabels[i]
			txt.Text = tv.Format("02-Jan-06 15:04")
			txt.Color = p.mLabelColor
			txt.Resize(fyne.NewSize(110, 12))
			txt.Move(fyne.NewPos(x-55, float32(g.bottom)+4))
		}
		for i := len(xticks); i < len(p.mXLabels); i++ {
			p.mXLabels[i].Text = ""
		}
		p.mDateText.Hide()
	} else {
		p.mDateText.Hide()
		for _, txt := range p.mXLabels {
			txt.Text = ""
		}
	}

	r.positionCursor(g, chartLeft, chartRight, start, end, xSec, size)
}

// positionCursor draws the shared cursor bar and per-series value readouts.
func (r *trendPlotterRenderer) positionCursor(g plotGeom, chartLeft, chartRight float64, start, end time.Time, xSec float64, size fyne.Size) {
	p := r.widget
	if p.mCursorTime.IsZero() {
		p.mCursorBar.Hide()
		p.mTimeText.Hide()
		p.mTimeBG.Hide()
		r.hideValueReadouts(len(p.mValueTexts))
		return
	}

	frac := p.mCursorTime.Sub(start).Seconds() / xSec
	if frac < 0 || frac > 1 {
		p.mCursorBar.Hide()
		p.mTimeText.Hide()
		p.mTimeBG.Hide()
		r.hideValueReadouts(len(p.mValueTexts))
		return
	}
	x := float32(chartLeft) + float32(frac)*(float32(chartRight)-float32(chartLeft))

	p.mCursorBar.Resize(fyne.NewSize(1, float32(g.bottom-g.top)))
	p.mCursorBar.Move(fyne.NewPos(x, float32(g.top)))
	p.mCursorBar.Show()

	// timestamp readout at the top, next to the cursor line: only on the first plot so
	// it is not repeated on every stacked plotter
	if p.isFirstPlot {
		ts := p.mCursorTime.Format(p.mTimeFormat)
		p.mTimeText.Text = ts
		p.mTimeText.Color = p.mLabelColor
		p.mTimeText.TextSize = 10
		tsSize := fyne.MeasureText(ts, p.mTimeText.TextSize, p.mTimeText.TextStyle)
		tsPad := float32(4)
		tsW := tsSize.Width + 2*tsPad
		tsH := tsSize.Height + 2
		tsX := x + 6
		if tsX+tsW > float32(size.Width) {
			tsX = x - tsW - 6
		}
		if tsX < 0 {
			tsX = 0
		}
		p.mTimeText.Resize(tsSize)
		p.mTimeText.Move(fyne.NewPos(tsX+tsPad, float32(g.top)+2))
		p.mTimeText.Show()
		p.mTimeBG.Resize(fyne.NewSize(tsW, tsH))
		p.mTimeBG.Move(fyne.NewPos(tsX, float32(g.top)))
		p.mTimeBG.Show()
	} else {
		p.mTimeText.Hide()
		p.mTimeBG.Hide()
	}

	// Per-series value readouts. For dense series the column at the cursor is used
	// directly; for sparse series (few data columns) we snap to the nearest data column
	// within a pixel tolerance so the value is easy to reach.
	colIdx := int(frac * float64(r.columnCount(chartLeft, chartRight)-1))
	tolerance := 6 // pixel tolerance for snapping to nearby data points

	// First pass: collect the label for every visible series, anchored at its own trend Y.
	labels := make([]label, 0, len(p.mSeries))
	for si := range p.mSeries {
		s := &p.mSeries[si]
		if s.Hidden || si >= len(p.mColumns) {
			continue
		}
		cols := p.mColumns[si]
		if len(cols) == 0 {
			continue
		}
		target := colIdx
		if target < 0 {
			target = 0
		}
		if target >= len(cols) {
			target = len(cols) - 1
		}
		if !cols[target].hasData {
			target = r.nearestDataCol(cols, colIdx, tolerance)
		}
		if target < 0 || !cols[target].hasData {
			continue
		}
		col := cols[target]

		name := s.Tag
		if name == "" {
			name = s.Description
		}
		if name == "" {
			name = "Series " + strconv.Itoa(si+1)
		}
		unit := s.Unit
		if unit == "" {
			unit = p.mUnit
		}
		text := name + ": " + r.colValue(col, s.Aggregate)
		if unit != "" {
			text += " " + unit
		}
		c := s.Color
		if c == nil {
			c = defaultSeriesColor(si)
		}
		labels = append(labels, label{text: text, color: c, valY: float32(g.yToPix(r.colValueFloat(col, s.Aggregate)))})
	}

	// Second pass: sort labels top-to-bottom by their trend Y so each stays as close as
	// possible to its own line, then push apart only the ones that actually overlap.
	sortLabelsByY(labels)
	used := 0
	var prevBottom float32 = -1000
	for i := range labels {
		txt := p.mValueTexts[used]
		bg := p.mValueBG[used]
		used++

		txt.Text = labels[i].text
		txt.Color = labels[i].color
		txt.TextSize = 11
		txt.Resize(fyne.NewSize(0, 0))
		txt.Move(fyne.NewPos(0, 0))
		txt.Refresh()
		txtSize := fyne.MeasureText(labels[i].text, txt.TextSize, fyne.TextStyle{})
		padding := float32(4)
		labelW := txtSize.Width + 2*padding
		labelH := txtSize.Height + 2

		valY := labels[i].valY
		// only nudge when it would actually overlap the previous (topmost) label
		if valY < prevBottom+2 {
			valY = prevBottom + 2
		}
		prevBottom = valY + labelH

		txt.Resize(txtSize)
		txt.Move(fyne.NewPos(x+8, valY))

		bg.FillColor = color.NRGBA{R: 30, G: 30, B: 30, A: 150}
		bg.Resize(fyne.NewSize(labelW, labelH))
		bg.Move(fyne.NewPos(x+8-padding, valY-1))
		bg.Show()

		txt.Show()
	}
	r.hideValueReadouts(used)
}

// sortLabelsByY sorts labels top-to-bottom by their trend Y position (stable so labels
// with equal Y keep a deterministic order).
func sortLabelsByY(labels []label) {
	for i := 1; i < len(labels); i++ {
		for j := i; j > 0 && labels[j].valY < labels[j-1].valY; j-- {
			labels[j], labels[j-1] = labels[j-1], labels[j]
		}
	}
}

// nearestDataCol returns the index of the nearest column with data, searching outward
// from center up to tolerance columns. Returns -1 if none is found.
func (r *trendPlotterRenderer) nearestDataCol(cols []columnSummary, center, tolerance int) int {
	if tolerance < 0 {
		tolerance = 0
	}
	for d := 0; d <= tolerance; d++ {
		lo := center - d
		hi := center + d
		if lo >= 0 && lo < len(cols) && cols[lo].hasData {
			return lo
		}
		if hi >= 0 && hi < len(cols) && cols[hi].hasData {
			return hi
		}
	}
	return -1
}

func (r *trendPlotterRenderer) hideValueReadouts(from int) {
	p := r.widget
	for i := from; i < len(p.mValueTexts); i++ {
		p.mValueTexts[i].Hide()
		p.mValueBG[i].Hide()
	}
}

func (r *trendPlotterRenderer) columnCount(chartLeft, chartRight float64) int {
	n := int(chartRight - chartLeft)
	if n < 1 {
		n = 1
	}
	return n
}

func (r *trendPlotterRenderer) colValue(col columnSummary, agg TrendAggregate) string {
	switch agg {
	case TrendAggMinMax:
		return smartFormat(col.min, col.max, col.min) + "\u2026" + smartFormat(col.min, col.max, col.max)
	case TrendAggAvg:
		return smartFormat(col.min, col.max, col.avg)
	case TrendAggMedian:
		return smartFormat(col.min, col.max, col.median)
	default:
		return smartFormat(col.min, col.max, col.avg)
	}
}

func (r *trendPlotterRenderer) colValueFloat(col columnSummary, agg TrendAggregate) float64 {
	switch agg {
	case TrendAggMinMax:
		return (col.min + col.max) / 2
	case TrendAggAvg:
		return col.avg
	case TrendAggMedian:
		return col.median
	default:
		return col.avg
	}
}

// --- Interaction ---

var (
	_ desktop.Hoverable = (*TrendPlotter)(nil)
	_ fyne.Focusable    = (*TrendPlotter)(nil)
)

// MouseIn implements desktop.Hoverable. Focus the plotter so it can receive keyboard
// zoom/pan commands.
func (p *TrendPlotter) MouseIn(*desktop.MouseEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		c.Focus(p)
	}
}

// FocusGained implements fyne.Focusable.
func (p *TrendPlotter) FocusGained() {}

// FocusLost implements fyne.Focusable.
func (p *TrendPlotter) FocusLost() {}

// TypedRune implements fyne.Focusable. Captures +/- for zoom in/out.
func (p *TrendPlotter) TypedRune(r rune) {
	if p.mManager == nil {
		return
	}
	switch r {
	case '+':
		p.mManager.ZoomIn()
	case '-':
		p.mManager.ZoomOut()
	}
}

// TypedKey implements fyne.Focusable. Captures left/right arrows to pan and up to reset.
func (p *TrendPlotter) TypedKey(ev *fyne.KeyEvent) {
	if p.mManager == nil {
		return
	}
	switch ev.Name {
	case fyne.KeyLeft:
		p.mManager.PanLeft()
	case fyne.KeyRight:
		p.mManager.PanRight()
	case fyne.KeyUp:
		p.mManager.ZoomFull()
	}
}

// MouseMoved implements desktop.Hoverable. It computes a cursor time from the X
// position and forwards it to the manager so all plotters share the cursor.
func (p *TrendPlotter) MouseMoved(e *desktop.MouseEvent) {
	if p.mManager == nil {
		return
	}
	start, end := p.mManager.visibleWindow()
	chartLeft := float32(14)
	if p.mShowYLabels {
		chartLeft = 56
	}
	chartRight := p.Size().Width - 14
	if e.Position.X < chartLeft || e.Position.X > chartRight || chartRight <= chartLeft {
		p.mManager.setCursorTime(time.Time{})
		return
	}
	frac := (e.Position.X - chartLeft) / (chartRight - chartLeft)
	span := end.Sub(start)
	cursor := start.Add(time.Duration(float64(span) * float64(frac)))
	p.mManager.setCursorTime(cursor)
}

// MouseOut implements desktop.Hoverable.
func (p *TrendPlotter) MouseOut() {
	if p.mManager != nil {
		p.mManager.setCursorTime(time.Time{})
	}
}
