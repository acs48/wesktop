// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Regression harness for backlog item P0-4 (dead interaction callbacks).
// Verified against fyne.io/fyne/v2 v2.7.4: the GLFW driver dispatches left
// clicks only through fyne.Tappable.Tapped (internal/driver/glfw/window.go,
// mouseClickedHandleTapDoubleTap); the legacy MouseClicked(*desktop.MouseEvent)
// method on BarGraph/LinearRange is not part of any dispatched interface
// (desktop.Mouseable is MouseDown/MouseUp), so OnBarClick/OnStatusClick could
// never fire. These tests drive clicks through the fyne.Tappable interface,
// exactly as the driver does, and pin the hit-test geometry to what the
// renderer draws. Red before the fix.

func tappableOf(t *testing.T, obj any, name string) fyne.Tappable {
	t.Helper()
	tap, ok := obj.(fyne.Tappable)
	if !ok {
		t.Fatalf("%s must implement fyne.Tappable: Fyne v2.7 dispatches clicks only via Tapped", name)
	}
	return tap
}

func TestP04BarGraphClickFiresOnBarClick(t *testing.T) {
	g := NewBarGraph("V", BarOrientationVertical)
	g.SetEntriesNoAnim([]BarEntry{
		{Label: "A", Value: 10},
		{Label: "B", Value: 20},
		{Label: "C", Value: 30},
	})
	g.Resize(fyne.NewSize(400, 300))

	gotIndex, gotLabel, calls := -1, "", 0
	g.OnBarClick = func(i int, e BarEntry) { gotIndex, gotLabel, calls = i, e.Label, calls+1 }

	tap := tappableOf(t, g, "BarGraph")

	// Middle of the widget is inside the chart band (title/value area on top,
	// label area below) and inside column 1 of the three columns.
	test.TapAt(tap, fyne.NewPos(200, 150))
	if calls != 1 || gotIndex != 1 || gotLabel != "B" {
		t.Errorf("center click: calls=%d index=%d label=%q, want 1/1/B", calls, gotIndex, gotLabel)
	}

	// Clicks below the chart area (bottom label strip) must not fire.
	test.TapAt(tap, fyne.NewPos(200, 298))
	if calls != 1 {
		t.Errorf("click in bottom margin fired OnBarClick (%d calls), want 1", calls)
	}
}

func TestP04BarGraphHorizontalHitTestAlignsWithRender(t *testing.T) {
	g := NewBarGraph("H", BarOrientationHorizontal)
	g.SetEntriesNoAnim([]BarEntry{
		{Label: "Alpha", Value: 10},
		{Label: "Beta", Value: 20},
		{Label: "Gamma", Value: 30},
	})
	size := fyne.NewSize(400, 200)
	g.Resize(size)

	gotIndex, calls := -1, 0
	g.OnBarClick = func(i int, _ BarEntry) { gotIndex, calls = i, calls+1 }

	tap := tappableOf(t, g, "BarGraph")

	// Chart area as the renderer computes it in renderChart (horizontal):
	// bars start at x=pad (labels overlap the bars), value labels reserve
	// space on the RIGHT, the bottom label strip stays outside.
	pad := theme.Size(theme.SizeNamePadding) * 2
	labelSpace := float32(40)
	valueSpace := float32(24)
	cx := pad
	cy := g.mTitleLabel.MinSize().Height + pad
	cw := size.Width - cx - pad - valueSpace
	ch := size.Height - cy - pad - labelSpace
	groupH := ch / 3

	// Left edge of row 0: drawn bar area starts here; must hit bar 0.
	test.TapAt(tap, fyne.NewPos(cx+4, cy+groupH*0.5))
	if calls != 1 || gotIndex != 0 {
		t.Errorf("left-strip click row 0: calls=%d index=%d, want 1/0", calls, gotIndex)
	}

	// Right end of row 2 (inside the value reserve): must hit bar 2.
	test.TapAt(tap, fyne.NewPos(cx+cw-2, cy+groupH*2.5))
	if calls != 2 || gotIndex != 2 {
		t.Errorf("right click row 2: calls=%d index=%d, want 2/2", calls, gotIndex)
	}

	// Below the chart area (bottom label strip): must not fire.
	test.TapAt(tap, fyne.NewPos(cx+cw/2, size.Height-2))
	if calls != 2 {
		t.Errorf("click below chart fired OnBarClick (calls=%d), want 2", calls)
	}
}

func TestP04LinearRangeClickFiresOnStatusClick(t *testing.T) {
	l := NewLinearRange("cols")
	l.SetAxes([]RangeRadarAxis{
		{Label: "A", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "B", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "C", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
	})
	l.Resize(fyne.NewSize(300, 250))

	gotAxis, calls := -1, 0
	l.OnStatusClick = func(i int) { gotAxis, calls = i, calls+1 }

	tap := tappableOf(t, l, "LinearRange")

	// Column geometry as the renderer lays it out (padLeft/padRight = 16).
	padLeft, padRight := float32(16), float32(16)
	colW := (float32(300) - padLeft - padRight) / 3

	test.TapAt(tap, fyne.NewPos(padLeft+colW*0.5, 125))
	if calls != 1 || gotAxis != 0 {
		t.Errorf("column 0 click: calls=%d axis=%d, want 1/0", calls, gotAxis)
	}

	test.TapAt(tap, fyne.NewPos(padLeft+colW*1.5, 125))
	if calls != 2 || gotAxis != 1 {
		t.Errorf("column 1 click: calls=%d axis=%d, want 2/1", calls, gotAxis)
	}
}

func TestP04LinearRangeClickOutsideColumnsMisses(t *testing.T) {
	l := NewLinearRange("cols")
	l.SetAxes([]RangeRadarAxis{
		{Label: "A", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "B", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "C", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
	})
	l.Resize(fyne.NewSize(300, 250))

	calls := 0
	l.OnStatusClick = func(int) { calls++ }

	tap := tappableOf(t, l, "LinearRange")

	// In the left/right padding outside the column grid: no column owns
	// these clicks. (Left margin currently truncates to column 0.)
	test.TapAt(tap, fyne.NewPos(6, 125))
	test.TapAt(tap, fyne.NewPos(296, 125))
	if calls != 0 {
		t.Errorf("margin clicks fired OnStatusClick %d times, want 0", calls)
	}
}
