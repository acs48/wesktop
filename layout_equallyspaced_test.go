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

// Unit tests for the equally-spaced layouts: pure layout math, pinning the
// documented MinSize/Layout contracts, including invisible-object handling and
// current unclamped sizes for undersized containers.

func eqObjs() (*fixedMinObject, *fixedMinObject, *fixedMinObject) {
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(30, 10)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(40, 20)}
	c := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(50, 30)}
	return a, b, c
}

func TestP15EquallySpacedUnpaddedVBoxMinSize(t *testing.T) {
	d := &EquallySpacedUnpaddedVBox{}
	a, b, c := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(50, 60)) {
		t.Errorf("MinSize = %v, want 50x60 (max width, sum heights)", got)
	}

	b.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(50, 40)) {
		t.Errorf("MinSize with hidden middle = %v, want 50x40 (hidden excluded)", got)
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(nil) = %v, want 0x0", got)
	}
}

func TestP15EquallySpacedUnpaddedVBoxLayout(t *testing.T) {
	d := &EquallySpacedUnpaddedVBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(90, 60))

	want := []struct {
		size fyne.Size
		pos  fyne.Position
	}{
		{fyne.NewSize(90, 20), fyne.NewPos(0, 0)},
		{fyne.NewSize(90, 20), fyne.NewPos(0, 20)},
		{fyne.NewSize(90, 20), fyne.NewPos(0, 40)},
	}
	for i, o := range []fyne.CanvasObject{a, b, c} {
		if o.Size() != want[i].size || o.Position() != want[i].pos {
			t.Errorf("object %d = %v@%v, want %v@%v", i, o.Size(), o.Position(), want[i].size, want[i].pos)
		}
	}
}

func TestP15EquallySpacedUnpaddedVBoxHiddenCollapsed(t *testing.T) {
	d := &EquallySpacedUnpaddedVBox{}
	a, b, c := eqObjs()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(90, 60))

	if a.Size() != (fyne.NewSize(90, 30)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 90x30@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(0, 0)) || b.Position() != (fyne.NewPos(0, 30)) {
		t.Errorf("hidden object = %v@%v, want 0x0@(0,30) (collapsed, slot not consumed)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(90, 30)) || c.Position() != (fyne.NewPos(0, 30)) {
		t.Errorf("object 2 = %v@%v, want 90x30@(0,30)", c.Size(), c.Position())
	}
}

func TestP15EquallySpacedUnpaddedHBoxMinSize(t *testing.T) {
	d := &EquallySpacedUnpaddedHBox{}
	a, b, c := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(120, 30)) {
		t.Errorf("MinSize = %v, want 120x30 (sum widths, max height)", got)
	}
	a.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(90, 30)) {
		t.Errorf("MinSize with hidden first = %v, want 90x30 (hidden excluded)", got)
	}
}

func TestP15EquallySpacedUnpaddedHBoxLayout(t *testing.T) {
	d := &EquallySpacedUnpaddedHBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(90, 60))

	for i, o := range []fyne.CanvasObject{a, b, c} {
		wantSize := fyne.NewSize(30, 60)
		wantPos := fyne.NewPos(float32(i)*30, 0)
		if o.Size() != wantSize || o.Position() != wantPos {
			t.Errorf("object %d = %v@%v, want %v@%v", i, o.Size(), o.Position(), wantSize, wantPos)
		}
	}
}

func TestP15EquallySpacedPaddedVBoxMinSize(t *testing.T) {
	d := &EquallySpacedPaddedVBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(40, 30+theme.Padding())) {
		t.Errorf("MinSize = %v, want 40x%v (heights + one gap)", got, 30+theme.Padding())
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(nil) = %v, want 0x0 (no negative gap)", got)
	}
}

func TestP15EquallySpacedPaddedVBoxLayout(t *testing.T) {
	d := &EquallySpacedPaddedVBox{}
	a, b, _ := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(80, 42+p))

	// common = (42+p - p) / 2 = 21
	if a.Size() != (fyne.NewSize(80, 21)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 80x21@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(80, 21)) || b.Position() != (fyne.NewPos(0, 21+p)) {
		t.Errorf("object 1 = %v@%v, want 80x21@(0,%v)", b.Size(), b.Position(), 21+p)
	}
}

func TestP15EquallySpacedPaddedVBoxTinyContainerNegative(t *testing.T) {
	// Pins current behavior: with a container smaller than the total gaps the
	// common height is negative — sizes are not clamped (pending decision).
	d := &EquallySpacedPaddedVBox{}
	a, b, _ := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(80, 0))

	want := -p / 2
	if a.Size().Height != want || b.Size().Height != want {
		t.Errorf("heights = %v/%v, want %v/%v (current unclamped behavior)", a.Size().Height, b.Size().Height, want, want)
	}
}

func TestP15EquallySpacedAllHiddenYieldZeroSlots(t *testing.T) {
	// All-hidden pins the visible-count-zero guards: no division happens and
	// every child collapses to 0x0.
	a, b, _ := eqObjs()
	a.Hide()
	b.Hide()
	objs := []fyne.CanvasObject{a, b}

	(&EquallySpacedUnpaddedVBox{}).Layout(objs, fyne.NewSize(90, 60))
	(&EquallySpacedUnpaddedHBox{}).Layout(objs, fyne.NewSize(90, 60))
	(&EquallySpacedPaddedVBox{}).Layout(objs, fyne.NewSize(90, 60))
	(&EquallySpacedPaddedHBox{}).Layout(objs, fyne.NewSize(90, 60))

	for i, o := range objs {
		if o.Size() != (fyne.NewSize(0, 0)) || o.Position() != (fyne.NewPos(0, 0)) {
			t.Errorf("all-hidden object %d = %v@%v, want 0x0@(0,0)", i, o.Size(), o.Position())
		}
	}
}

func TestP15EquallySpacedPaddedHBoxMinSize(t *testing.T) {
	d := &EquallySpacedPaddedHBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(70+theme.Padding(), 20)) {
		t.Errorf("MinSize = %v, want %vx20 (widths + one gap)", got, 70+theme.Padding())
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(nil) = %v, want 0x0 (no negative gap)", got)
	}
}

func TestP15EquallySpacedPaddedHBoxLayout(t *testing.T) {
	d := &EquallySpacedPaddedHBox{}
	a, b, c := eqObjs()
	p := theme.Padding()
	c.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(72+p, 60))

	// common = (72+p - p) / 2 = 36 for the two visible objects.
	if a.Size() != (fyne.NewSize(36, 60)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 36x60@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(36, 60)) || b.Position() != (fyne.NewPos(36+p, 0)) {
		t.Errorf("object 1 = %v@%v, want 36x60@(%v,0)", b.Size(), b.Position(), 36+p)
	}
	if c.Size() != (fyne.NewSize(0, 0)) || c.Position() != (fyne.NewPos(72+2*p, 0)) {
		t.Errorf("hidden object = %v@%v, want 0x0@(%v,0) (collapsed, moved to current pos)", c.Size(), c.Position(), 72+2*p)
	}
}
