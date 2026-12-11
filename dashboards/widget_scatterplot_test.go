// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

func TestMinMax(t *testing.T) {
	mn, mx := minMax([]float64{3, 1, 4, 1, 5, 9})
	if mn != 1 || mx != 9 {
		t.Errorf("minMax = (%v, %v), want (1, 9)", mn, mx)
	}
	mn, mx = minMax([]float64{7})
	if mn != 7 || mx != 7 {
		t.Errorf("single minMax = (%v, %v), want (7, 7)", mn, mx)
	}
	mn, mx = minMax(nil)
	if mn != 0 || mx != 0 {
		t.Errorf("empty minMax = (%v, %v), want (0, 0)", mn, mx)
	}
}

func TestScatterPlotRendersPoints(t *testing.T) {
	now := time.Now()
	// a perfect diagonal: y = x. Every point should be on the diagonal line.
	x := make([]ScatterPoint, 100)
	y := make([]ScatterPoint, 100)
	for i := range x {
		v := float64(i)
		x[i] = ScatterPoint{T: now.Add(time.Duration(i) * time.Second), V: v}
		y[i] = ScatterPoint{T: now.Add(time.Duration(i) * time.Second), V: v}
	}

	s := NewScatterPlot("diagonal")
	s.SetSeries(x, y)

	size := fyne.NewSize(400, 300)
	s.Resize(size)
	r := s.CreateRenderer()
	r.Layout(size)

	if len(s.mXSeries) != 100 || len(s.mYSeries) != 100 {
		t.Fatalf("series lengths = (%d, %d), want (100, 100)", len(s.mXSeries), len(s.mYSeries))
	}
	// the raster should contain non-background pixels (the plotted points)
	nonBg := 0
	bounds := s.mImg.Bounds()
	for yy := bounds.Min.Y; yy < bounds.Max.Y; yy++ {
		for xx := bounds.Min.X; xx < bounds.Max.X; xx++ {
			if _, _, _, a := s.mImg.At(xx, yy).RGBA(); a > 0 {
				nonBg++
			}
		}
	}
	if nonBg == 0 {
		t.Error("expected rendered points, got all transparent pixels")
	}
}

func TestScatterPlotDegenerateAxes(t *testing.T) {
	now := time.Now()
	// constant series: both axes degenerate (single value). Must not panic or divide by zero.
	x := make([]ScatterPoint, 5)
	y := make([]ScatterPoint, 5)
	for i := range x {
		x[i] = ScatterPoint{T: now.Add(time.Duration(i) * time.Second), V: 42}
		y[i] = ScatterPoint{T: now.Add(time.Duration(i) * time.Second), V: 42}
	}
	s := NewScatterPlot("const")
	s.SetSeries(x, y)

	size := fyne.NewSize(300, 300)
	s.Resize(size)
	r := s.CreateRenderer()
	r.Layout(size)

	if math.IsNaN(s.mXSeries[0].V) {
		t.Error("x value became NaN")
	}
}
