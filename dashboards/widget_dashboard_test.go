// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"math"
	"testing"
)

// --- smartDecimals / smartFormat ---

func TestSmartDecimals(t *testing.T) {
	tests := []struct {
		name   string
		minVal float64
		maxVal float64
		want   int
	}{
		{"zero range", 5, 5, 2},
		{"negative range treated as zero", 5, 3, 2},
		{"large range", 0, 1000, 0},
		{"hundreds", 0, 100, 0},
		{"tens", 0, 10, 1},
		{"units", 0, 1, 2},
		{"tenths", 0, 0.5, 3},
		{"hundredths", 0, 0.05, 4},
		{"sub hundredth", 0, 0.005, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := smartDecimals(tt.minVal, tt.maxVal); got != tt.want {
				t.Errorf("smartDecimals(%v, %v) = %v, want %v", tt.minVal, tt.maxVal, got, tt.want)
			}
		})
	}
}

func TestSmartFormat(t *testing.T) {
	got := smartFormat(0, 1, 0.5)
	// smartDecimals(0,1)=2 -> "0.50"
	if got != "0.50" {
		t.Errorf("smartFormat = %q, want %q", got, "0.50")
	}
}

// --- Histogram.computeBins ---

func TestHistogramComputeBinsEmpty(t *testing.T) {
	h := &Histogram{}
	h.computeBins()
	if h.mBins != nil {
		t.Errorf("expected nil bins for empty data, got %v", h.mBins)
	}
}

func TestHistogramComputeBinsAllSame(t *testing.T) {
	h := &Histogram{mRawData: []float64{7, 7, 7, 7}}
	h.computeBins()
	if len(h.mBins) != 1 {
		t.Fatalf("expected 1 bin for constant data, got %d", len(h.mBins))
	}
	if h.mBins[0].Count != 4 {
		t.Errorf("expected count 4, got %d", h.mBins[0].Count)
	}
	if h.mBins[0].Min != 6.5 || h.mBins[0].Max != 7.5 {
		t.Errorf("expected [6.5, 7.5] bounds, got [%v, %v]", h.mBins[0].Min, h.mBins[0].Max)
	}
}

func TestHistogramComputeBinsSturges(t *testing.T) {
	// n=8 -> ceil(log2(8)+1) = ceil(4) = 4 bins
	data := []float64{1, 2, 3, 4, 5, 6, 7, 8}
	h := &Histogram{mRawData: data}
	h.computeBins()
	if len(h.mBins) != 4 {
		t.Fatalf("Sturges expected 4 bins, got %d", len(h.mBins))
	}
	// range = 7, binWidth = 7/4 = 1.75
	total := 0
	for _, b := range h.mBins {
		total += b.Count
		if b.Min >= b.Max {
			t.Errorf("bin [%v, %v] has inverted bounds", b.Min, b.Max)
		}
	}
	if total != len(data) {
		t.Errorf("bin counts sum to %d, want %d", total, len(data))
	}
}

func TestHistogramComputeBinsFixedCount(t *testing.T) {
	h := &Histogram{mRawData: []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, mBinCount: 5}
	h.computeBins()
	if len(h.mBins) != 5 {
		t.Fatalf("expected 5 bins, got %d", len(h.mBins))
	}
}

func TestHistogramComputeBinsFixedWidth(t *testing.T) {
	h := &Histogram{mRawData: []float64{0, 1, 2, 3, 4}, mBinWidth: 2}
	h.computeBins()
	// range = 4, ceil(4/2) = 2 bins
	if len(h.mBins) != 2 {
		t.Fatalf("expected 2 bins, got %d", len(h.mBins))
	}
}

func TestHistogramMinMax(t *testing.T) {
	h := &Histogram{mRawData: []float64{3, 1, 4, 1, 5, 9}}
	min, max := h.minMax()
	if min != 1 || max != 9 {
		t.Errorf("minMax = (%v, %v), want (1, 9)", min, max)
	}
	empty := &Histogram{}
	mn, mx := empty.minMax()
	if mn != 0 || mx != 0 {
		t.Errorf("empty minMax = (%v, %v), want (0, 0)", mn, mx)
	}
}

func TestHistogramMaxCountAndYScale(t *testing.T) {
	h := &Histogram{mBins: []HistogramBin{{Count: 2}, {Count: 5}, {Count: 3}}}
	if got := h.maxCount(); got != 5 {
		t.Errorf("maxCount = %v, want 5", got)
	}
	if got := h.effectiveYScale(); got != 5 {
		t.Errorf("effectiveYScale = %v, want 5", got)
	}
	h.mYScaleMax = 10
	if got := h.effectiveYScale(); got != 10 {
		t.Errorf("effectiveYScale with override = %v, want 10", got)
	}
	// Zero counts must not divide by zero
	zero := &Histogram{mBins: []HistogramBin{{Count: 0}}}
	if got := zero.maxCount(); got != 1 {
		t.Errorf("maxCount on zero bins = %v, want 1", got)
	}
}

// --- Tachometer.angleInArc ---

func TestAngleInArc(t *testing.T) {
	tac := &Tachometer{}
	tests := []struct {
		name         string
		angle, start float64
		end          float64
		want         bool
	}{
		{"inside non-wrapping", 1.5, 1, 2, true},
		{"outside non-wrapping low", 0.5, 1, 2, false},
		{"outside non-wrapping high", 2.5, 1, 2, false},
		{"boundary start", 1, 1, 2, true},
		{"boundary end", 2, 1, 2, true},
		{"wrapping inside low", 0.5, 5, 1, true}, // wraps: [5, 2π] ∪ [0, 1]
		{"wrapping inside high", 0.8, 5, 1, true},
		{"wrapping outside", 3, 5, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tac.angleInArc(tt.angle, tt.start, tt.end); got != tt.want {
				t.Errorf("angleInArc(%v, %v, %v) = %v, want %v", tt.angle, tt.start, tt.end, got, tt.want)
			}
		})
	}
}

// --- DonutChart.angleInSlice ---

func TestAngleInSlice(t *testing.T) {
	r := &donutChartRenderer{}
	tests := []struct {
		name             string
		angle, start, sw float64
		want             bool
	}{
		{"inside", math.Pi, 0, 2 * math.Pi, true},
		{"non-wrapping inside", 1.5, 1, 1, true},
		{"non-wrapping outside", 0.5, 1, 1, false},
		{"wrapping slice inside", 0.5, 5, 2, true}, // [5, 7] wraps to [5,2π]∪[0,1]
		{"wrapping slice outside", 3, 5, 2, false},
		{"negative angle normalizes", -0.5, 5, 2, true}, // -0.5 -> ~5.78, within [5,7]
		{"full circle contains all", 0, 0, 2 * math.Pi, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.angleInSlice(tt.angle, tt.start, tt.sw); got != tt.want {
				t.Errorf("angleInSlice(%v, %v, %v) = %v, want %v", tt.angle, tt.start, tt.sw, got, tt.want)
			}
		})
	}
}

// --- RangeRadar.normalizeValue / axisRange ---

func TestRangeRadarNormalizeValue(t *testing.T) {
	r := &rangeRadarRenderer{}
	axis := RangeRadarAxis{RangeMin: 0, RangeMax: 100}
	tests := []struct {
		name  string
		value float64
		want  float64
	}{
		{"at min", 0, 0},
		{"mid", 50, 0.5},
		{"at max", 100, 1},
		{"below min clamped", -10, 0},
		{"above max clamped", 200, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.normalizeValue(tt.value, axis); got != tt.want {
				t.Errorf("normalizeValue(%v) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestRangeRadarAxisRange(t *testing.T) {
	r := &rangeRadarRenderer{}
	if got := r.axisRange(RangeRadarAxis{RangeMin: 10, RangeMax: 60}); got != 50 {
		t.Errorf("axisRange = %v, want 50", got)
	}
	// Degenerate/zero range must fall back to 100 to avoid division by zero
	if got := r.axisRange(RangeRadarAxis{RangeMin: 5, RangeMax: 5}); got != 100 {
		t.Errorf("axisRange zero = %v, want 100", got)
	}
	if got := r.axisRange(RangeRadarAxis{RangeMin: 5, RangeMax: 1}); got != 100 {
		t.Errorf("axisRange negative = %v, want 100", got)
	}
}

// --- SafeDivide (raster_helper) ---

func TestSafeDivide(t *testing.T) {
	if got := SafeDivide(10, 2); got != 5 {
		t.Errorf("SafeDivide(10,2) = %v, want 5", got)
	}
	if got := SafeDivide(10, 0); got != 0 {
		t.Errorf("SafeDivide(10,0) = %v, want 0 (no panic)", got)
	}
}

// --- CircularProgress.angleInArc ---

func TestCircularProgressAngleInArc(t *testing.T) {
	r := &circularProgressRenderer{}
	if got := r.angleInArc(1.5, 1, 2); !got {
		t.Errorf("angleInArc inside = %v, want true", got)
	}
	if got := r.angleInArc(2.5, 1, 2); got {
		t.Errorf("angleInArc outside = %v, want false", got)
	}
	// Wrapping arc
	if got := r.angleInArc(0.5, 5, 1); !got {
		t.Errorf("angleInArc wrapping inside = %v, want true", got)
	}
}
