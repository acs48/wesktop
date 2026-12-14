// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"math"
	"sync/atomic"

	"fyne.io/fyne/v2"

	"github.com/acs48/logutil"
)

// GridWithSizedColumns is a Fyne-compatible single-row grid layout: Cols cells
// laid out side by side filling the container height, each column's width
// proportional to its RelativeSizes weight (width_i = RelativeSizes_i /
// sum(RelativeSizes) * container width). RelativeSizes must have Cols entries
// and the container must hold exactly Cols objects, otherwise Layout collapses
// all children to 0x0 at the origin (warned once through logutil, source
// "layout"). When the weights sum to zero or less there is no ratio to keep
// and the width is split equally. Individual weights are not clamped, but the
// resulting column sizes clamp at zero (positions keep the computed offsets).
//
// MinSize() is a fixed 100 width (a hint, not derived from the weights) and
// the tallest child's MinSize height; an empty container reports (100, 20).
// Visibility does not affect either MinSize() or Layout().
type GridWithSizedColumns struct {
	Cols          int
	RelativeSizes []float32

	misconfigWarned atomic.Bool
}

// MinSize returns a fixed 100 width and the tallest child's MinSize height,
// or (100, 20) for an empty container.
func (d *GridWithSizedColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(100, 20)
	}
	minh := float32(math.Inf(-1))
	for _, o := range objects {
		if h := o.MinSize().Height; h > minh {
			minh = h
		}
	}
	return fyne.NewSize(100, minh)
}

// Layout lays the Cols objects out in one row, column widths proportional to
// RelativeSizes; falls back to an equal split when the weights sum to zero or
// less, and collapses all children to 0x0 when the object or weight count does
// not match Cols.
func (d *GridWithSizedColumns) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	w, h := containerSize.Width, containerSize.Height
	if len(objects) != d.Cols || len(d.RelativeSizes) != d.Cols {
		d.warnMisconfig(len(objects), len(d.RelativeSizes))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}

	scaler := float32(0.)
	for _, s := range d.RelativeSizes {
		scaler += s
	}

	if scaler <= 0 {
		// All relative sizes zero (or negative): no ratio to keep — fall
		// back to an equal split instead of dividing by zero (NaN layout).
		if len(objects) == 0 {
			return
		}
		equal := w / float32(len(objects))
		for i, o := range objects {
			o.Move(fyne.NewPos(float32(i)*equal, 0.))
			o.Resize(fyne.NewSize(equal, h))
		}
		return
	}

	comScaled := float32(0.)
	for i, o := range objects {
		o.Move(fyne.NewPos(comScaled, 0.))
		o.Resize(nonNegativeSize(d.RelativeSizes[i]/scaler*w, h))
		comScaled += d.RelativeSizes[i] / scaler * w
	}

}

// warnMisconfig logs the first count-mismatch usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *GridWithSizedColumns) warnMisconfig(objs, sizes int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "GridWithSizedColumns: Cols=%d but got %d objects and %d relative sizes: children collapsed to 0x0", d.Cols, objs, sizes)
	}
}
