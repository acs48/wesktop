// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

// TrendManager stacks TrendPlotter widgets vertically and coordinates the features they
// share: a single time (X) span and a single cursor time. It does not render any plot
// itself; each plotter draws its own axes and data.
type TrendManager struct {
	widget.BaseWidget

	mTimeFormat string

	// shared time window; zero times => auto-fit to the union of all plotter data
	mXStart time.Time
	mXEnd   time.Time

	// shared cursor time (zero = no cursor)
	mCursorTime time.Time

	mContainer      *fyne.Container
	mPlotsContainer *fyne.Container

	// OnPlotterClick is called when a plotter is tapped.
	OnPlotterClick func(p *TrendPlotter)
}

// NewTrendManager creates a new TrendManager widget.
func NewTrendManager() *TrendManager {
	m := &TrendManager{
		mTimeFormat:     "2006-01-02 15:04:05",
		mContainer:      container.NewStack(),
		mPlotsContainer: container.New(&wesktop.EquallySpacedUnpaddedVBox{}),
	}
	m.ExtendBaseWidget(m)

	// No inner scroll: the manager sizes to its content (see MinSize) and relies on the
	// surrounding layout to scroll. A nested VScroll here would swallow mouse wheel
	// events and block the page scroll whenever the pointer is over the chart.
	m.mContainer.Add(m.mPlotsContainer)

	return m
}

// CreateRenderer creates the widget renderer.
func (m *TrendManager) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(m.mContainer)
}

// --- Public API ---

// MaxPlotters is the maximum number of plotters a manager will stack, to avoid an
// oversized widget. AddPlotter returns nil once this limit is reached.
const MaxPlotters = 8

// AddPlotter appends a new plotter to the stack and returns it. Returns nil if the
// manager already has MaxPlotters plotters.
func (m *TrendManager) AddPlotter() *TrendPlotter {
	if len(m.mPlotsContainer.Objects) >= MaxPlotters {
		return nil
	}
	p := NewTrendPlotter(m)
	p.isFirstPlot = len(m.mPlotsContainer.Objects) == 0
	p.isLastPlot = true

	// mark the previous last plot as no-longer-last
	for _, o := range m.mPlotsContainer.Objects {
		if plot, ok := o.(*TrendPlotter); ok {
			plot.isLastPlot = false
		}
	}

	m.mPlotsContainer.Add(p)
	m.syncStackFlags()
	m.propagateRangeTo(p)
	m.propagateCursorTo(p)
	p.Refresh()
	return p
}

// RemovePlotter removes the given plotter from the stack.
func (m *TrendManager) RemovePlotter(p *TrendPlotter) {
	for i, o := range m.mPlotsContainer.Objects {
		if o == p {
			m.mPlotsContainer.Objects = append(m.mPlotsContainer.Objects[:i], m.mPlotsContainer.Objects[i+1:]...)
			m.syncStackFlags()
			m.Refresh()
			return
		}
	}
}

// PlotterCount returns the number of plotters in the stack.
func (m *TrendManager) PlotterCount() int {
	return len(m.mPlotsContainer.Objects)
}

// PlotterAt returns the plotter at the given index, or nil if out of range.
func (m *TrendManager) PlotterAt(i int) *TrendPlotter {
	if i < 0 || i >= len(m.mPlotsContainer.Objects) {
		return nil
	}
	return m.mPlotsContainer.Objects[i].(*TrendPlotter)
}

// Plotters returns a copy of the current plotters.
func (m *TrendManager) Plotters() []*TrendPlotter {
	out := make([]*TrendPlotter, 0, len(m.mPlotsContainer.Objects))
	for _, o := range m.mPlotsContainer.Objects {
		out = append(out, o.(*TrendPlotter))
	}
	return out
}

// SetXRange sets the visible time window shared by all plotters. Passing zero times
// auto-fits to the union of all plotter data.
func (m *TrendManager) SetXRange(start, end time.Time) {
	m.mXStart = start
	m.mXEnd = end
	m.Refresh()
}

// SetTimeFormat sets the format used for the shared cursor timestamp and time labels.
func (m *TrendManager) SetTimeFormat(format string) {
	if format != "" {
		m.mTimeFormat = format
	}
	m.Refresh()
}

// SetCursorTime sets the shared cursor time across all plotters. Passing the zero time
// clears the cursor.
func (m *TrendManager) SetCursorTime(t time.Time) {
	m.setCursorTime(t)
}

// goldenRatio is the zoom factor used by ZoomIn/ZoomOut.
const goldenRatio = 1.618033988749895

// ZoomIn narrows the visible time window around its center by the golden ratio.
func (m *TrendManager) ZoomIn() {
	start, end := m.visibleWindow()
	span := end.Sub(start)
	newSpan := time.Duration(float64(span) / goldenRatio)
	m.applyRange(start.Add((span-newSpan)/2), start.Add((span-newSpan)/2+newSpan))
}

// ZoomOut widens the visible time window around its center by the golden ratio.
func (m *TrendManager) ZoomOut() {
	start, end := m.visibleWindow()
	span := end.Sub(start)
	newSpan := time.Duration(float64(span) * goldenRatio)
	m.applyRange(start.Add((span-newSpan)/2), start.Add((span-newSpan)/2+newSpan))
}

// PanLeft shifts the visible time window to earlier times by 10% of its span.
func (m *TrendManager) PanLeft() {
	start, end := m.visibleWindow()
	shift := end.Sub(start) / 10
	m.applyRange(start.Add(-shift), end.Add(-shift))
}

// PanRight shifts the visible time window to later times by 10% of its span.
func (m *TrendManager) PanRight() {
	start, end := m.visibleWindow()
	shift := end.Sub(start) / 10
	m.applyRange(start.Add(shift), end.Add(shift))
}

// ZoomFull resets the visible time window to auto-fit the union of all plotter data.
func (m *TrendManager) ZoomFull() {
	m.mXStart = time.Time{}
	m.mXEnd = time.Time{}
	m.Refresh()
}

// applyRange sets and broadcasts a concrete time window.
func (m *TrendManager) applyRange(start, end time.Time) {
	m.mXStart = start
	m.mXEnd = end
	m.Refresh()
}

// visibleWindow returns the effective time window [start, end].
func (m *TrendManager) visibleWindow() (time.Time, time.Time) {
	if !m.mXStart.IsZero() && !m.mXEnd.IsZero() && !m.mXEnd.Equal(m.mXStart) {
		s, e := m.mXStart, m.mXEnd
		if e.Before(s) {
			s, e = e, s
		}
		return s, e
	}
	var minT, maxT time.Time
	for _, o := range m.mPlotsContainer.Objects {
		plot := o.(*TrendPlotter)
		pm, pM := plot.dataTimeRange()
		if pm.IsZero() {
			continue
		}
		if minT.IsZero() || pm.Before(minT) {
			minT = pm
		}
		if maxT.IsZero() || pM.After(maxT) {
			maxT = pM
		}
	}
	if minT.IsZero() || maxT.Equal(minT) {
		now := time.Now()
		return now.Add(-time.Hour), now
	}
	pad := maxT.Sub(minT) / 20
	return minT.Add(-pad), maxT.Add(pad)
}

// --- Internal coordination ---

// setCursorTime broadcasts the shared cursor time to all plotters.
func (m *TrendManager) setCursorTime(t time.Time) {
	m.mCursorTime = t
	m.propagateCursorTo(nil)
}

// setTimeRange broadcasts the shared time window to all plotters.
func (m *TrendManager) setTimeRange(start, end time.Time) {
	m.mXStart = start
	m.mXEnd = end
	m.propagateRangeTo(nil)
}

// propagateRangeTo pushes the shared time window to every plotter, or only to p if it is
// non-nil.
func (m *TrendManager) propagateRangeTo(p *TrendPlotter) {
	start, end := m.visibleWindow()
	push := func(plot *TrendPlotter) {
		plot.mStartTime = start
		plot.mEndTime = end
		plot.mTimeFormat = m.mTimeFormat
		plot.Refresh()
	}
	if p != nil {
		push(p)
		return
	}
	for _, o := range m.mPlotsContainer.Objects {
		push(o.(*TrendPlotter))
	}
}

// propagateCursorTo pushes the shared cursor time to every plotter, or only to p if it is
// non-nil.
func (m *TrendManager) propagateCursorTo(p *TrendPlotter) {
	push := func(plot *TrendPlotter) {
		plot.mCursorTime = m.mCursorTime
		plot.Refresh()
	}
	if p != nil {
		push(p)
		return
	}
	for _, o := range m.mPlotsContainer.Objects {
		push(o.(*TrendPlotter))
	}
}

// notifyDataChanged is called by a plotter when its data changes. If the manager is in
// auto-fit mode (no explicit X range), it recomputes the window from the union of all
// plotter data and re-broadcasts it.
func (m *TrendManager) notifyDataChanged() {
	if !m.mXStart.IsZero() || !m.mXEnd.IsZero() {
		// explicit range set by the user; keep it
		return
	}
	m.propagateRangeTo(nil)
}

// syncStackFlags recomputes the isFirstPlot/isLastPlot flags for all plotters so the
// time/date rows are drawn only at the edges of the stack.
func (m *TrendManager) syncStackFlags() {
	n := len(m.mPlotsContainer.Objects)
	for i, o := range m.mPlotsContainer.Objects {
		plot := o.(*TrendPlotter)
		plot.isFirstPlot = i == 0
		plot.isLastPlot = i == n-1
	}
}

// Refresh refreshes the widget and pushes current shared state to all plotters.
func (m *TrendManager) Refresh() {
	m.propagateRangeTo(nil)
	m.BaseWidget.Refresh()
}

// MinSize returns the minimum size. The manager is sized for a nominal stack of four
// plotters: with fewer plotters the equal-spacing layout expands them to fill the height,
// and with more plotters the height grows to fit them all.
func (m *TrendManager) MinSize() fyne.Size {
	const plotterHeight = float32(140)
	const nominalPlotters = 4
	n := len(m.mPlotsContainer.Objects)
	if n < nominalPlotters {
		n = nominalPlotters
	}
	return fyne.NewSize(480, float32(n)*plotterHeight)
}
