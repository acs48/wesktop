// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"math"
	"strconv"
)

// smartDecimals calculates appropriate decimal places based on the value range.
// Small ranges get more decimals to show meaningful precision.
func smartDecimals(minVal, maxVal float64) int {
	range_ := maxVal - minVal
	if range_ <= 0 {
		return 2 // Default for zero range
	}
	if range_ >= 100 {
		return 0
	}
	if range_ >= 10 {
		return 1
	}
	if range_ >= 1 {
		return 2
	}
	if range_ >= 0.1 {
		return 3
	}
	if range_ >= 0.01 {
		return 4
	}
	return 5
}

// smartFormat formats a value with appropriate decimal places based on its range context.
func smartFormat(minVal, maxVal, value float64) string {
	decimals := smartDecimals(minVal, maxVal)
	return strconv.FormatFloat(value, 'f', decimals, 64)
}

// niceTickStep returns a "nice" step size (1/2/5 × 10^n) such that roughly
// target intervals span the range [min, max].
func niceTickStep(minVal, maxVal float64, target int) float64 {
	if target < 1 {
		target = 1
	}
	range_ := maxVal - minVal
	if range_ <= 0 {
		return 1
	}
	rawStep := range_ / float64(target)
	magnitude := math.Pow(10, math.Floor(math.Log10(rawStep)))
	normalized := rawStep / magnitude
	var nice float64
	switch {
	case normalized < 1.5:
		nice = 1
	case normalized < 3:
		nice = 2
	case normalized < 7:
		nice = 5
	default:
		nice = 10
	}
	return nice * magnitude
}

// niceTicks returns a slice of "nice" tick values (1/2/5 × 10^n steps) spanning
// [min, max], with approximately target intervals. The endpoints are included.
// If min and max are equal (or the range is degenerate), a single value is returned.
func niceTicks(minVal, maxVal float64, target int) []float64 {
	if target < 1 {
		target = 4
	}
	if maxVal < minVal {
		minVal, maxVal = maxVal, minVal
	}
	if minVal == maxVal {
		return []float64{minVal}
	}
	step := niceTickStep(minVal, maxVal, target)
	start := math.Floor(minVal/step) * step
	var ticks []float64
	for v := start; v <= maxVal+step*0.001; v += step {
		// Snap floating point rounding noise.
		rounded := math.Round(v/step) * step
		if len(ticks) > 0 && math.Abs(rounded-ticks[len(ticks)-1]) < step*1e-9 {
			continue
		}
		ticks = append(ticks, rounded)
	}
	return ticks
}
