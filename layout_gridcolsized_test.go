// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// Unit tests for GridWithSizedColumns. The zero-scaler fallback and the
// proportional split are already pinned in p03_layout_test.go; these cover
// MinSize, the count-mismatch guard, negative weights and visibility.

func TestP15GridWithSizedColumnsMinSize(t *testing.T) {
	d := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{1, 1}}

	if got := d.MinSize(nil); got != (fyne.NewSize(100, 20)) {
		t.Errorf("MinSize(nil) = %v, want 100x20 (documented placeholder)", got)
	}

	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(5, 5)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(9, 25)}
	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(100, 25)) {
		t.Errorf("MinSize = %v, want 100x25 (fixed width, tallest child)", got)
	}

	a.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(100, 25)) {
		t.Errorf("MinSize with hidden = %v, want 100x25 (visibility not applied)", got)
	}
}

func TestP15GridWithSizedColumnsMismatchCollapses(t *testing.T) {
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})
	c := canvas.NewRectangle(color.NRGBA{B: 1})
	a.Resize(fyne.NewSize(10, 10))

	dTooFewSizes := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{1}}
	dTooFewSizes.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 30))
	if a.Size() != (fyne.NewSize(0, 0)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("weights count mismatch: child = %v@%v, want 0x0@(0,0)", a.Size(), a.Position())
	}

	dMismatch := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{1, 1}}
	dMismatch.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 30))
	for i, o := range []fyne.CanvasObject{a, b, c} {
		if o.Size() != (fyne.NewSize(0, 0)) || o.Position() != (fyne.NewPos(0, 0)) {
			t.Errorf("object count mismatch %d: %v@%v, want 0x0@(0,0)", i, o.Size(), o.Position())
		}
	}
}

func TestP15GridWithSizedColumnsNegativeWeightsPinsCurrentBehavior(t *testing.T) {
	// Pins current behavior pending the clamping decision: weights are not
	// clamped, so a negative weight yields a negative column width while the
	// positive sum keeps the layout finite.
	d := &GridWithSizedColumns{Cols: 3, RelativeSizes: []float32{3, -1, 2}}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})
	c := canvas.NewRectangle(color.NRGBA{B: 1})

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 40))

	if a.Size().Width != 75 || a.Position().X != 0 {
		t.Errorf("column 0 = %v@%v, want width 75@0", a.Size(), a.Position())
	}
	if b.Size().Width != -25 || b.Position().X != 75 {
		t.Errorf("column 1 = %v@%v, want width -25@75 (current unclamped behavior)", b.Size(), b.Position())
	}
	if c.Size().Width != 50 || c.Position().X != 50 {
		t.Errorf("column 2 = %v@%v, want width 50@50", c.Size(), c.Position())
	}
}

func TestP15GridWithSizedColumnsZeroColsEmpty(t *testing.T) {
	// Cols=0 with no objects and no weights passes the count guard and hits
	// the zero-scaler empty return.
	d := &GridWithSizedColumns{Cols: 0, RelativeSizes: nil}
	d.Layout(nil, fyne.NewSize(100, 40)) // must not panic
}

func TestP15GridWithSizedColumnsHiddenChildStillGetsColumn(t *testing.T) {
	d := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{1, 1}}
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(5, 5)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(5, 5)}
	a.Hide()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 40))

	if a.Size() != (fyne.NewSize(50, 40)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("hidden child = %v@%v, want 50x40@(0,0) (visibility not applied)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(50, 40)) || b.Position() != (fyne.NewPos(50, 0)) {
		t.Errorf("child = %v@%v, want 50x40@(50,0)", b.Size(), b.Position())
	}
}
