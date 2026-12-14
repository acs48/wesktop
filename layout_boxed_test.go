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
	"fyne.io/fyne/v2/theme"
)

// Unit tests for the boxed layouts (PaddedBox, MaxMinBox, MaxMaxBox): pure
// layout math, pinning the documented MinSize/Layout contracts.

func TestP15PaddedBoxMinSize(t *testing.T) {
	d := &PaddedBox{}
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(30, 20)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}

	got := d.MinSize([]fyne.CanvasObject{a, b})
	want := fyne.NewSize(10+theme.Padding(), 8+theme.Padding())
	if got != want {
		t.Errorf("PaddedBox.MinSize(2 objs) = %v, want %v (object 1 + padding)", got, want)
	}

	if got := d.MinSize([]fyne.CanvasObject{a}); got != (fyne.NewSize(0, 0)) {
		t.Errorf("PaddedBox.MinSize(1 obj) = %v, want 0x0", got)
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("PaddedBox.MinSize(0 objs) = %v, want 0x0", got)
	}
}

func TestP15PaddedBoxLayout(t *testing.T) {
	d := &PaddedBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 60))

	if a.Size() != (fyne.NewSize(100, 60)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x60@(0,0) filling the container", a.Size(), a.Position())
	}
	wantSize := fyne.NewSize(100-p, 60-p)
	wantPos := fyne.NewPos(p/2, p/2)
	if b.Size() != wantSize || b.Position() != wantPos {
		t.Errorf("object 1 = %v@%v, want %v@%v", b.Size(), b.Position(), wantSize, wantPos)
	}
}

func TestP15PaddedBoxWrongCountCollapses(t *testing.T) {
	d := &PaddedBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})
	c := canvas.NewRectangle(color.NRGBA{B: 1})
	a.Resize(fyne.NewSize(10, 10))
	a.Move(fyne.NewPos(5, 5))

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 60))

	for i, o := range []fyne.CanvasObject{a, b, c} {
		if o.Size() != (fyne.NewSize(0, 0)) || o.Position() != (fyne.NewPos(0, 0)) {
			t.Errorf("object %d with 3-object misconfig = %v@%v, want 0x0@(0,0)", i, o.Size(), o.Position())
		}
	}
}

func TestP15PaddedBoxTinyContainerClampsZero(t *testing.T) {
	d := &PaddedBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(1, 1))

	assertFiniteSize(t, "PaddedBox tiny", b.Size())
	if b.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("foreground in 1x1 container = %v, want clamped 0x0", b.Size())
	}
	if a.Size() != (fyne.NewSize(1, 1)) {
		t.Errorf("background = %v, want 1x1 (container size as given)", a.Size())
	}
}

func TestP15MaxMinBoxMinSize(t *testing.T) {
	d := &MaxMinBox{}
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(30, 20)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(10, 8)) {
		t.Errorf("MaxMinBox.MinSize = %v, want 10x8 (object 1 MinSize only)", got)
	}
	if got := d.MinSize([]fyne.CanvasObject{a}); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MaxMinBox.MinSize(1 obj) = %v, want 0x0", got)
	}
}

func TestP15MaxMinBoxLayout(t *testing.T) {
	d := &MaxMinBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 60))

	if a.Size() != (fyne.NewSize(100, 60)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x60@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(10, 8)) || b.Position() != (fyne.NewPos(45, 26)) {
		t.Errorf("object 1 = %v@%v, want 10x8@(45,26) centered at MinSize", b.Size(), b.Position())
	}
}

func TestP15MaxMinBoxUndersizedCentersNegative(t *testing.T) {
	// Pins current behavior: the centering offset is not clamped when the
	// container is smaller than object 1's MinSize.
	d := &MaxMinBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(40, 40)}

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(20, 20))

	if b.Position() != (fyne.NewPos(-10, -10)) {
		t.Errorf("undersized object 1 pos = %v, want (-10,-10) (current unclamped behavior)", b.Position())
	}
}

func TestP15MaxMinBoxWrongCountCollapses(t *testing.T) {
	d := &MaxMinBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	a.Resize(fyne.NewSize(10, 10))

	d.Layout([]fyne.CanvasObject{a}, fyne.NewSize(100, 60))

	if a.Size() != (fyne.NewSize(0, 0)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("misconfigured single child = %v@%v, want 0x0@(0,0)", a.Size(), a.Position())
	}
}

func TestP15MaxMaxBoxMinSize(t *testing.T) {
	d := &MaxMaxBox{}
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(30, 20)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 8)}

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(10, 8)) {
		t.Errorf("MaxMaxBox.MinSize = %v, want 10x8 (object 1 MinSize only)", got)
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MaxMaxBox.MinSize(0 objs) = %v, want 0x0", got)
	}
}

func TestP15MaxMaxBoxLayout(t *testing.T) {
	d := &MaxMaxBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 60))

	for i, o := range []fyne.CanvasObject{a, b} {
		if o.Size() != (fyne.NewSize(100, 60)) || o.Position() != (fyne.NewPos(0, 0)) {
			t.Errorf("object %d = %v@%v, want 100x60@(0,0) (both fill)", i, o.Size(), o.Position())
		}
	}
}

func TestP15MaxMaxBoxWrongCountCollapses(t *testing.T) {
	d := &MaxMaxBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	a.Resize(fyne.NewSize(7, 7))

	d.Layout([]fyne.CanvasObject{a}, fyne.NewSize(100, 60))

	if a.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("misconfigured single child = %v, want 0x0", a.Size())
	}
}
