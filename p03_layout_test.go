// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Regression harness for backlog item P0-3 (layout sites): the divide-by-zero
// NaN paths in GridWithSizedColumns and the StackFixedRatio layouts.

type fixedMinObject struct {
	*canvas.Rectangle
	min fyne.Size
}

func (f *fixedMinObject) MinSize() fyne.Size { return f.min }

func assertFiniteSize(t *testing.T, label string, s fyne.Size) {
	t.Helper()
	if math.IsNaN(float64(s.Width)) || math.IsNaN(float64(s.Height)) ||
		math.IsInf(float64(s.Width), 0) || math.IsInf(float64(s.Height), 0) ||
		s.Width < 0 || s.Height < 0 {
		t.Fatalf("%s produced non-finite/negative size %v", label, s)
	}
}

func assertFinitePos(t *testing.T, label string, p fyne.Position) {
	t.Helper()
	if math.IsNaN(float64(p.X)) || math.IsNaN(float64(p.Y)) ||
		math.IsInf(float64(p.X), 0) || math.IsInf(float64(p.Y), 0) {
		t.Fatalf("%s produced non-finite position %v", label, p)
	}
}

func TestP03GridWithSizedColumnsZeroScaler(t *testing.T) {
	d := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{0, 0}}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(200, 50))

	assertFiniteSize(t, "GridWithSizedColumns", a.Size())
	assertFiniteSize(t, "GridWithSizedColumns", b.Size())
	assertFinitePos(t, "GridWithSizedColumns", a.Position())
	assertFinitePos(t, "GridWithSizedColumns", b.Position())
	if a.Size().Width != 100 || b.Size().Width != 100 {
		t.Errorf("zero relative sizes must distribute equally, got %v / %v", a.Size(), b.Size())
	}
}

func TestP03GridWithSizedColumnsProportional(t *testing.T) {
	d := &GridWithSizedColumns{Cols: 2, RelativeSizes: []float32{1, 3}}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(200, 50))

	if a.Size().Width != 50 || b.Size().Width != 150 {
		t.Errorf("proportional layout = %v / %v, want 50 / 150", a.Size(), b.Size())
	}
}

func TestP03StackKeepRatioZeroMinSize(t *testing.T) {
	// A 0x0 MinSize made the ratio layout divide by zero (0*Inf → NaN).
	unpadded := &StackFixedRatioUnpadded{}
	r1 := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(0, 0)}
	unpadded.Layout([]fyne.CanvasObject{r1}, fyne.NewSize(100, 50))
	assertFiniteSize(t, "StackFixedRatioUnpadded", r1.Size())
	assertFinitePos(t, "StackFixedRatioUnpadded", r1.Position())
	if r1.Size() != (fyne.NewSize(100, 50)) {
		t.Errorf("zero-MinSize object = %v, want to fill the container (100,50)", r1.Size())
	}

	padded := &StackFixedRatioPadded{}
	r2 := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(0, 0)}
	padded.Layout([]fyne.CanvasObject{r2}, fyne.NewSize(100, 50))
	assertFiniteSize(t, "StackFixedRatioPadded", r2.Size())
	assertFinitePos(t, "StackFixedRatioPadded", r2.Position())
	want := fyne.NewSize(100-theme.Padding()*2, 50-theme.Padding()*2)
	if r2.Size() != want {
		t.Errorf("zero-MinSize padded object = %v, want %v", r2.Size(), want)
	}

	// Zero available space must not yield NaN either.
	r3 := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(0, 0)}
	unpadded.Layout([]fyne.CanvasObject{r3}, fyne.NewSize(0, 0))
	assertFiniteSize(t, "StackFixedRatioUnpadded(0x0 avail)", r3.Size())
}

func TestP03StackKeepRatioNormalPath(t *testing.T) {
	// The guard must not change behavior for positive MinSize objects.
	l := &StackFixedRatioUnpadded{}
	obj := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(10, 20)}
	l.Layout([]fyne.CanvasObject{obj}, fyne.NewSize(100, 40))
	// min(100/10, 40/20) = 2 → 20x40, centered.
	if obj.Size() != (fyne.NewSize(20, 40)) {
		t.Errorf("kept-ratio size = %v, want (20,40)", obj.Size())
	}
	if obj.Position() != (fyne.NewPos(40, 0)) {
		t.Errorf("kept-ratio position = %v, want (40,0)", obj.Position())
	}
}
