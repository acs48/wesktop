// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"math"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	app := test.NewApp()
	code := m.Run()
	app.Quit()
	os.Exit(code)
}

// --- niceTicks ---

func TestNiceTicksSpan(t *testing.T) {
	ticks := niceTicks(0, 100, 4)
	if len(ticks) < 2 {
		t.Fatalf("expected multiple ticks, got %v", ticks)
	}
	if ticks[0] > 0 {
		t.Errorf("first tick %v should be <= 0", ticks[0])
	}
	last := ticks[len(ticks)-1]
	if last < 100 {
		t.Errorf("last tick %v should be >= 100", last)
	}
	for i := 1; i < len(ticks); i++ {
		if ticks[i] <= ticks[i-1] {
			t.Errorf("ticks not strictly increasing at %d: %v", i, ticks)
		}
	}
}

func TestNiceTicksDegenerate(t *testing.T) {
	ticks := niceTicks(5, 5, 4)
	if len(ticks) != 1 || ticks[0] != 5 {
		t.Errorf("degenerate range = %v, want [5]", ticks)
	}
}

// --- medianValue ---

func TestMedianValue(t *testing.T) {
	if got := medianValue([]float64{3, 1, 2}); got != 2 {
		t.Errorf("median of {1,2,3} = %v, want 2", got)
	}
	if got := medianValue([]float64{3, 1, 2, 4}); got != 2.5 {
		t.Errorf("median of {1,2,3,4} = %v, want 2.5", got)
	}
	if got := medianValue([]float64{7}); got != 7 {
		t.Errorf("median of single = %v, want 7", got)
	}
	if got := medianValue(nil); got != 0 {
		t.Errorf("median of empty = %v, want 0", got)
	}
}

// --- TrendPlotter Y range (auto, common across series) ---

func newTestPlotter(series []TrendSeries) *TrendPlotter {
	m := NewTrendManager()
	p := m.AddPlotter()
	p.SetSeries(series)
	return p
}

func TestTrendPlotterYRangeAuto(t *testing.T) {
	now := time.Now()
	p := newTestPlotter([]TrendSeries{{
		Points: []TrendPoint{
			{T: now, V: 10},
			{T: now.Add(time.Minute), V: 40},
			{T: now.Add(2 * time.Minute), V: 20},
		},
	}})
	r := &trendPlotterRenderer{widget: p}
	minY, maxY := r.paneYRange(now.Add(-time.Hour), now.Add(time.Hour))
	if minY >= 10 {
		t.Errorf("minY = %v, want < 10 (padding below min)", minY)
	}
	if maxY <= 40 {
		t.Errorf("maxY = %v, want > 40 (padding above max)", maxY)
	}
}

func TestTrendPlotterYRangeCommonAcrossSeries(t *testing.T) {
	now := time.Now()
	// Series A spans 0..10, series B spans 100..200. The common scale must cover both.
	p := newTestPlotter([]TrendSeries{
		{Tag: "A", Points: []TrendPoint{{T: now, V: 0}, {T: now.Add(time.Minute), V: 10}}},
		{Tag: "B", Points: []TrendPoint{{T: now, V: 100}, {T: now.Add(time.Minute), V: 200}}},
	})
	r := &trendPlotterRenderer{widget: p}
	minY, maxY := r.paneYRange(now.Add(-time.Hour), now.Add(time.Hour))
	if minY >= 0 {
		t.Errorf("minY = %v, want < 0 (must cover series A)", minY)
	}
	if maxY <= 200 {
		t.Errorf("maxY = %v, want > 200 (must cover series B)", maxY)
	}
}

func TestTrendPlotterYRangeHiddenIgnored(t *testing.T) {
	now := time.Now()
	p := newTestPlotter([]TrendSeries{
		{Tag: "A", Points: []TrendPoint{{T: now, V: 0}, {T: now.Add(time.Minute), V: 10}}},
		{Tag: "B", Hidden: true, Points: []TrendPoint{{T: now, V: 5000}, {T: now.Add(time.Minute), V: 9000}}},
	})
	r := &trendPlotterRenderer{widget: p}
	minY, maxY := r.paneYRange(now.Add(-time.Hour), now.Add(time.Hour))
	if maxY > 100 {
		t.Errorf("maxY = %v, want <= 100 (hidden series must be ignored)", maxY)
	}
	if minY >= 0 {
		t.Errorf("minY = %v, want < 0", minY)
	}
}

func TestTrendPlotterYRangeDegenerate(t *testing.T) {
	now := time.Now()
	p := newTestPlotter([]TrendSeries{{
		Points: []TrendPoint{{T: now, V: 5}, {T: now.Add(time.Minute), V: 5}},
	}})
	r := &trendPlotterRenderer{widget: p}
	minY, maxY := r.paneYRange(now.Add(-time.Hour), now.Add(time.Hour))
	if minY >= maxY {
		t.Errorf("degenerate range must expand, got (%v, %v)", minY, maxY)
	}
}

// --- Per-column aggregation (buildColumns) ---

func TestBuildColumnsMinMaxAvg(t *testing.T) {
	now := time.Now()
	p := newTestPlotter([]TrendSeries{{
		Tag:       "s",
		Aggregate: TrendAggAvg,
		Points: []TrendPoint{
			{T: now, V: 10},
			{T: now.Add(time.Millisecond), V: 30},
			{T: now.Add(2 * time.Millisecond), V: 20},
		},
	}})
	r := &trendPlotterRenderer{widget: p}
	start := now.Add(-time.Minute)
	end := now.Add(time.Minute)

	p.mColumns = make([][]columnSummary, 1)
	p.mColumns[0] = make([]columnSummary, 100)
	r.buildColumns(nil, 0, 100, start, end, 120)

	var col *columnSummary
	for i := range p.mColumns[0] {
		if p.mColumns[0][i].hasData {
			col = &p.mColumns[0][i]
			break
		}
	}
	if col == nil {
		t.Fatal("no column had data")
	}
	if col.count != 3 {
		t.Errorf("count = %d, want 3", col.count)
	}
	if col.min != 10 || col.max != 30 {
		t.Errorf("min/max = (%v, %v), want (10, 30)", col.min, col.max)
	}
	if math.Abs(col.avg-20) > 1e-9 {
		t.Errorf("avg = %v, want 20", col.avg)
	}
}

func TestBuildColumnsMedian(t *testing.T) {
	now := time.Now()
	p := newTestPlotter([]TrendSeries{{
		Tag:       "s",
		Aggregate: TrendAggMedian,
		Points: []TrendPoint{
			{T: now, V: 10},
			{T: now.Add(time.Millisecond), V: 30},
			{T: now.Add(2 * time.Millisecond), V: 20},
		},
	}})
	r := &trendPlotterRenderer{widget: p}
	start := now.Add(-time.Minute)
	end := now.Add(time.Minute)

	p.mColumns = make([][]columnSummary, 1)
	p.mColumns[0] = make([]columnSummary, 100)
	r.buildColumns(nil, 0, 100, start, end, 120)

	var med float64
	for i := range p.mColumns[0] {
		if p.mColumns[0][i].hasData {
			med = p.mColumns[0][i].median
			break
		}
	}
	if med != 20 {
		t.Errorf("median = %v, want 20", med)
	}
}

// --- Aggregation across a large synthetic dataset ---

func TestBuildColumnsLargeDataset(t *testing.T) {
	start := time.Now().Add(-24 * time.Hour)
	const n = 60000
	points := make([]TrendPoint, n)
	for i := 0; i < n; i++ {
		points[i] = TrendPoint{T: start.Add(time.Duration(i) * time.Second / 10), V: float64(i % 100)}
	}
	p := newTestPlotter([]TrendSeries{{Tag: "s", Points: points}})
	r := &trendPlotterRenderer{widget: p}
	end := start.Add(24 * time.Hour)

	p.mColumns = make([][]columnSummary, 1)
	p.mColumns[0] = make([]columnSummary, 500)
	r.buildColumns(nil, 0, 500, start, end, 86400)

	total := 0
	for i := range p.mColumns[0] {
		if p.mColumns[0][i].hasData {
			total += p.mColumns[0][i].count
		}
	}
	if total != n {
		t.Errorf("bucketed %d of %d points", total, n)
	}
}

// --- TrendManager coordination ---

func TestManagerAddPlotterBroadcastsRangeAndCursor(t *testing.T) {
	now := time.Now()
	start, end := now.Add(-time.Hour), now

	m := NewTrendManager()
	m.SetXRange(start, end)
	m.SetCursorTime(now.Add(-30 * time.Minute))

	p1 := m.AddPlotter()
	p1.SetSeries([]TrendSeries{{Points: []TrendPoint{{T: now.Add(-time.Minute), V: 1}}}})
	p2 := m.AddPlotter()
	p2.SetSeries([]TrendSeries{{Points: []TrendPoint{{T: now.Add(-time.Minute), V: 2}}}})

	if m.PlotterCount() != 2 {
		t.Fatalf("PlotterCount = %d, want 2", m.PlotterCount())
	}
	// Both plotters must have received the shared window and cursor.
	for _, p := range []*TrendPlotter{p1, p2} {
		if p.mStartTime.IsZero() || p.mEndTime.IsZero() {
			t.Errorf("plotter missing shared time window")
		}
		if p.mCursorTime.IsZero() {
			t.Errorf("plotter missing shared cursor")
		}
	}
}

func TestManagerAutoFitWindow(t *testing.T) {
	now := time.Now()
	m := NewTrendManager()
	p := m.AddPlotter()
	p.SetSeries([]TrendSeries{{Points: []TrendPoint{
		{T: now, V: 1},
		{T: now.Add(time.Hour), V: 2},
	}}})

	s, e := m.visibleWindow()
	if s.IsZero() || e.IsZero() {
		t.Fatal("auto-fit window should be non-zero")
	}
	if s.After(now) || e.Before(now.Add(time.Hour)) {
		t.Errorf("auto-fit window (%v, %v) should span data [%v, %v]", s, e, now, now.Add(time.Hour))
	}
}

// TestManagerAutoFitRebroadcastOnDataChange verifies that data added AFTER AddPlotter
// re-broadcasts the auto-fit window to the plotter. Otherwise a plotter created before
// its data is set would keep a stale (now-based) window and render nothing.
func TestManagerAutoFitRebroadcastOnDataChange(t *testing.T) {
	now := time.Now()
	m := NewTrendManager()
	p := m.AddPlotter()

	// At this point no data: window must be non-zero but not span the future data yet.
	// Adding data must trigger a re-broadcast.
	p.AddSeries(TrendSeries{Points: []TrendPoint{
		{T: now.Add(-time.Hour), V: 1},
		{T: now, V: 2},
	}})

	if p.mStartTime.IsZero() || p.mEndTime.IsZero() {
		t.Fatal("plotter did not receive a time window")
	}
	if p.mStartTime.After(now.Add(-time.Hour)) || p.mEndTime.Before(now) {
		t.Errorf("plotter window (%v, %v) should span data [%v, %v]",
			p.mStartTime, p.mEndTime, now.Add(-time.Hour), now)
	}
}

func TestManagerSetCursorBroadcasts(t *testing.T) {
	m := NewTrendManager()
	p1 := m.AddPlotter()
	p2 := m.AddPlotter()

	cur := time.Now()
	m.SetCursorTime(cur)
	if p1.mCursorTime != cur || p2.mCursorTime != cur {
		t.Errorf("cursor not broadcast: p1=%v p2=%v", p1.mCursorTime, p2.mCursorTime)
	}

	// Clearing the cursor (zero time) must propagate too.
	m.SetCursorTime(time.Time{})
	if !p1.mCursorTime.IsZero() || !p2.mCursorTime.IsZero() {
		t.Errorf("zero cursor not broadcast: p1=%v p2=%v", p1.mCursorTime, p2.mCursorTime)
	}
}

func TestManagerMaxPlotters(t *testing.T) {
	m := NewTrendManager()
	var last *TrendPlotter
	for i := 0; i < MaxPlotters; i++ {
		last = m.AddPlotter()
		if last == nil {
			t.Fatalf("AddPlotter returned nil at index %d, want success", i)
		}
	}
	if m.PlotterCount() != MaxPlotters {
		t.Fatalf("PlotterCount = %d, want %d", m.PlotterCount(), MaxPlotters)
	}
	if got := m.AddPlotter(); got != nil {
		t.Errorf("AddPlotter past the limit should return nil, got a plotter")
	}
	if m.PlotterCount() != MaxPlotters {
		t.Errorf("PlotterCount after over-limit add = %d, want %d", m.PlotterCount(), MaxPlotters)
	}
}

func TestManagerRemovePlotter(t *testing.T) {
	m := NewTrendManager()
	p1 := m.AddPlotter()
	p2 := m.AddPlotter()
	m.RemovePlotter(p1)

	if m.PlotterCount() != 1 {
		t.Fatalf("PlotterCount = %d, want 1", m.PlotterCount())
	}
	if got := m.PlotterAt(0); got != p2 {
		t.Errorf("remaining plotter is not p2")
	}
	if !p2.isFirstPlot || !p2.isLastPlot {
		t.Errorf("single remaining plotter should be both first and last")
	}
}

// --- Zoom / pan / reset ---

func setupManagerForZoom() *TrendManager {
	m := NewTrendManager()
	m.SetXRange(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2020, 1, 3, 0, 0, 0, 0, time.UTC))
	return m
}

func TestManagerZoomInNarrows(t *testing.T) {
	m := setupManagerForZoom()
	m.ZoomIn()
	s, e := m.visibleWindow()
	orig := 48 * time.Hour
	got := e.Sub(s)
	if got >= orig {
		t.Errorf("ZoomIn span = %v, want < %v", got, orig)
	}
	if got != time.Duration(float64(orig)/goldenRatio) {
		t.Errorf("ZoomIn span = %v, want %v", got, time.Duration(float64(orig)/goldenRatio))
	}
}

func TestManagerZoomOutWidens(t *testing.T) {
	m := setupManagerForZoom()
	m.ZoomOut()
	s, e := m.visibleWindow()
	orig := 48 * time.Hour
	got := e.Sub(s)
	if got <= orig {
		t.Errorf("ZoomOut span = %v, want > %v", got, orig)
	}
	if got != time.Duration(float64(orig)*goldenRatio) {
		t.Errorf("ZoomOut span = %v, want %v", got, time.Duration(float64(orig)*goldenRatio))
	}
}

func TestManagerPanRight(t *testing.T) {
	m := setupManagerForZoom()
	origS, origE := m.visibleWindow()
	origSpan := origE.Sub(origS)

	m.PanRight()
	s, e := m.visibleWindow()
	if e.Sub(s) != origSpan {
		t.Errorf("PanRight changed span: %v -> %v", origSpan, e.Sub(s))
	}
	if !s.After(origS) {
		t.Errorf("PanRight should move window later, got start %v", s)
	}
	if e.Sub(s) != origSpan {
		t.Errorf("PanRight changed span")
	}
}

func TestManagerPanLeft(t *testing.T) {
	m := setupManagerForZoom()
	origS, origE := m.visibleWindow()
	origSpan := origE.Sub(origS)

	m.PanLeft()
	s, e := m.visibleWindow()
	if e.Sub(s) != origSpan {
		t.Errorf("PanLeft changed span: %v -> %v", origSpan, e.Sub(s))
	}
	if !s.Before(origS) {
		t.Errorf("PanLeft should move window earlier, got start %v", s)
	}
}

func TestManagerZoomFullResetsToAutoFit(t *testing.T) {
	m := NewTrendManager()
	p := m.AddPlotter()
	p.AddSeries(TrendSeries{Points: []TrendPoint{
		{T: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), V: 1},
		{T: time.Date(2020, 1, 5, 0, 0, 0, 0, time.UTC), V: 2},
	}})
	// zoom in to a small explicit window, then reset
	m.SetXRange(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC), time.Date(2020, 1, 3, 0, 0, 0, 0, time.UTC))
	m.ZoomFull()
	s, e := m.visibleWindow()
	if s.After(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) || e.Before(time.Date(2020, 1, 5, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("ZoomFull window (%v, %v) should auto-fit the data", s, e)
	}
}
