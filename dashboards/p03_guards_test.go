// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"testing"
	"unicode/utf8"

	"fyne.io/fyne/v2"
)

// Regression harness for backlog item P0-3 (dashboards sites): every case
// must go red-then-green, no exported API change.

func TestP03RadarChartSetValueShortSeries(t *testing.T) {
	r := NewRadarChart("t")
	r.SetAxes([]RadarAxis{{Label: "A"}, {Label: "B"}, {Label: "C"}})
	// A series with fewer Values than axes is legal input (AddSeries does not
	// pad); SetValue must not index past its end.
	r.AddSeries(RadarSeries{Name: "S", Values: []float64{1, 2}})

	r.SetValue(0, 2, 99)

	if got := r.GetSeries()[0].Values; len(got) != 2 {
		t.Fatalf("out-of-range SetValue mutated or grew the series: %v", got)
	}
	r.SetValue(0, 1, 5)
	if got := r.GetSeries()[0].Values[1]; got != 5 {
		t.Errorf("valid SetValue ignored: Values[1] = %v, want 5", got)
	}
}

func TestP03RangeRadarHoverShortValues(t *testing.T) {
	r := NewRangeRadar("t")
	r.SetAxes([]RangeRadarAxis{
		{Label: "A", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "B", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
		{Label: "C", RangeMin: 0, RangeMax: 10, BandMin: 2, BandMax: 8},
	})
	// Stale/short status: axes were added after the last SetStatus.
	r.SetStatus(RangeRadarStatus{Name: "cur", Values: []float64{1, 2}})
	r.mDataPoints = []point2D{{X: 10, Y: 10}, {X: 50, Y: 50}, {X: 90, Y: 90}}

	fired := 0
	r.OnPointHover = func(int, float64, bool) { fired++ }

	// Hit the point whose axis has no status value slot.
	r.handleMouseMove(fyne.NewPos(90, 90))
	if fired != 0 {
		t.Errorf("OnPointHover fired for axis without a status value")
	}
	if r.mIsHovered || r.mHoveredPoint >= 0 {
		t.Errorf("hover armed on point without a status value: hovered=%v point=%d", r.mIsHovered, r.mHoveredPoint)
	}

	// A point with a backing value must still work.
	r.handleMouseMove(fyne.NewPos(10, 10))
	if fired != 1 {
		t.Errorf("OnPointHover fired %d times for a backed point, want 1", fired)
	}
	if r.mHoveredPoint != 0 {
		t.Errorf("mHoveredPoint = %d, want 0", r.mHoveredPoint)
	}
}

func TestP03BulletGraphDecimalPlacesClamp(t *testing.T) {
	b := NewBulletGraph("T", 0, 100, 42)

	// -2 must not reach strconv.FormatFloat (panics on precision < -1):
	// exercise the render path that formats the value label.
	b.SetDecimalPlaces(-2)
	b.CreateRenderer().Layout(fyne.NewSize(300, 60))

	if b.mDecimalPlaces != -1 {
		t.Errorf("mDecimalPlaces = %d after SetDecimalPlaces(-2), want -1", b.mDecimalPlaces)
	}
	if got := b.mValueLabel.Text; got != "42" {
		t.Errorf("value label = %q, want %q", got, "42")
	}

	// Documented and valid precisions pass through untouched.
	b.SetDecimalPlaces(-1)
	if b.mDecimalPlaces != -1 {
		t.Errorf("mDecimalPlaces = %d after SetDecimalPlaces(-1), want -1", b.mDecimalPlaces)
	}
	b.SetDecimalPlaces(2)
	if b.mDecimalPlaces != 2 {
		t.Errorf("mDecimalPlaces = %d after SetDecimalPlaces(2), want 2", b.mDecimalPlaces)
	}
	b.CreateRenderer().Layout(fyne.NewSize(300, 60))
	if got := b.mValueLabel.Text; got != "42.00" {
		t.Errorf("value label = %q, want %q", got, "42.00")
	}
}

func TestP03TruncateStringNegative(t *testing.T) {
	if got := TruncateString("hello", -1); got != "…" {
		t.Errorf("TruncateString(hello, -1) = %q, want %q", got, "…")
	}
	if got := TruncateString("", -5); got != "" {
		t.Errorf("TruncateString(empty, -5) = %q, want %q", got, "")
	}
}

func TestP03TruncateStringRuneSafe(t *testing.T) {
	s := "héllo wörld"
	for n := 0; n <= len(s)+2; n++ {
		got := TruncateString(s, n)
		if !utf8.ValidString(got) {
			t.Errorf("TruncateString(maxLen=%d) produced invalid UTF-8 %q", n, got)
		}
		if n < len(s) && len(got) > n+utf8.RuneLen('…') {
			t.Errorf("TruncateString(maxLen=%d) = %q exceeds maxLen + ellipsis", n, got)
		}
	}
	if got := TruncateString(s, len(s)); got != s {
		t.Errorf("TruncateString(maxLen=%d) = %q, want the input unchanged", len(s), got)
	}
	if got := TruncateString(s, len(s)+10); got != s {
		t.Errorf("TruncateString(maxLen>len) = %q, want the input unchanged", got)
	}
}
