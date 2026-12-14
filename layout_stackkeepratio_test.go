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

// Unit tests for the stacked layouts. ratioFitSize's NaN guards and the
// normal ratio path are already pinned in p03_layout_test.go; these cover the
// MinSize visibility rules, the padded centering and StackPadded.

func TestP15StackFixedRatioMinSizeVisibility(t *testing.T) {
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(30, 10)}
	hidden := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 40)}
	c := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(20, 20)}
	hidden.Hide()

	unpadded := &StackFixedRatioUnpadded{}
	if got := unpadded.MinSize([]fyne.CanvasObject{a, hidden, c}); got != (fyne.NewSize(30, 20)) {
		t.Errorf("Unpadded MinSize = %v, want 30x20 (visible max per dimension)", got)
	}

	padded := &StackFixedRatioPadded{}
	if got := padded.MinSize([]fyne.CanvasObject{a, hidden, c}); got != (fyne.NewSize(30+2*theme.Padding(), 20+2*theme.Padding())) {
		t.Errorf("Padded MinSize = %v, want visible max + 2 paddings", got)
	}

	stackPadded := &StackPadded{}
	if got := stackPadded.MinSize([]fyne.CanvasObject{a, hidden, c}); got != (fyne.NewSize(30+2*theme.Padding(), 20+2*theme.Padding())) {
		t.Errorf("StackPadded MinSize = %v, want visible max + 2 paddings", got)
	}
}

func TestP15StackFixedRatioLayoutResizesHiddenToo(t *testing.T) {
	// Pins current behavior: Layout positions and resizes EVERY object; the
	// visibility filter only applies to MinSize.
	d := &StackFixedRatioUnpadded{}
	obj := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(10, 20)}
	obj.Hide()

	d.Layout([]fyne.CanvasObject{obj}, fyne.NewSize(100, 40))

	if obj.Size() != (fyne.NewSize(20, 40)) || obj.Position() != (fyne.NewPos(40, 0)) {
		t.Errorf("hidden object = %v@%v, want 20x40@(40,0) (current: hidden still laid out)", obj.Size(), obj.Position())
	}
}

func TestP15StackFixedRatioPaddedLayout(t *testing.T) {
	d := &StackFixedRatioPadded{}
	p := theme.Padding()
	obj := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(10, 20)}

	d.Layout([]fyne.CanvasObject{obj}, fyne.NewSize(100, 60))

	// avail = (100-2p, 60-2p); ratio min((60-2p)/20, (100-2p)/10) = (60-2p)/20.
	h := float32(60) - 2*p
	w := 10 * (h / 20)
	wantSize := fyne.NewSize(w, h)
	wantPos := fyne.NewPos(((float32(100)-2*p)-w)/2+p, p)
	if !almostEqualF32(obj.Size().Width, wantSize.Width) || !almostEqualF32(obj.Size().Height, wantSize.Height) {
		t.Errorf("size = %v, want %v", obj.Size(), wantSize)
	}
	if !almostEqualF32(obj.Position().X, wantPos.X) || !almostEqualF32(obj.Position().Y, wantPos.Y) {
		t.Errorf("pos = %v, want %v", obj.Position(), wantPos)
	}
}

func TestP15StackPaddedLayout(t *testing.T) {
	d := &StackPadded{}
	p := theme.Padding()
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	b := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 60))

	wantSize := fyne.NewSize(100-2*p, 60-2*p)
	for i, o := range []fyne.CanvasObject{a, b} {
		if o.Size() != wantSize || o.Position() != (fyne.NewPos(p, p)) {
			t.Errorf("object %d = %v@%v, want %v@(%v,%v)", i, o.Size(), o.Position(), wantSize, p, p)
		}
	}
}

func TestP15StackFixedRatioMixedZeroGuards(t *testing.T) {
	// ratioFitSize degenerate-input branches beyond the p03 cases: zero-height
	// MinSize and zero available height fill (clamped), no NaN.
	d := &StackFixedRatioUnpadded{}

	flat := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(10, 0)}
	d.Layout([]fyne.CanvasObject{flat}, fyne.NewSize(100, 50))
	assertFiniteSize(t, "zero-height MinSize", flat.Size())
	if flat.Size() != (fyne.NewSize(100, 50)) {
		t.Errorf("zero-height MinSize object = %v, want to fill (100,50)", flat.Size())
	}

	flatAvail := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 20)}
	d.Layout([]fyne.CanvasObject{flatAvail}, fyne.NewSize(100, 0))
	assertFiniteSize(t, "zero-height container", flatAvail.Size())
	if flatAvail.Size() != (fyne.NewSize(100, 0)) {
		t.Errorf("zero-height container = %v, want (100,0)", flatAvail.Size())
	}

	zeroWObj := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(0, 20)}
	d.Layout([]fyne.CanvasObject{zeroWObj}, fyne.NewSize(100, 50))
	if zeroWObj.Size() != (fyne.NewSize(100, 50)) {
		t.Errorf("zero-width MinSize = %v, want to fill (100,50)", zeroWObj.Size())
	}

	zeroWAvail := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(10, 20)}
	d.Layout([]fyne.CanvasObject{zeroWAvail}, fyne.NewSize(0, 50))
	if zeroWAvail.Size() != (fyne.NewSize(0, 50)) {
		t.Errorf("zero-width container = %v, want (0,50)", zeroWAvail.Size())
	}

	widthBound := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(20, 10)}
	d.Layout([]fyne.CanvasObject{widthBound}, fyne.NewSize(40, 100))
	// min(100/10, 40/20) = 2 → 40x20, centered in 40x100.
	if widthBound.Size() != (fyne.NewSize(40, 20)) || widthBound.Position() != (fyne.NewPos(0, 40)) {
		t.Errorf("width-bound object = %v@%v, want 40x20@(0,40)", widthBound.Size(), widthBound.Position())
	}

	negAvail := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{B: 1}), min: fyne.NewSize(10, 20)}
	d.Layout([]fyne.CanvasObject{negAvail}, fyne.NewSize(-30, -40))
	// The degenerate fill path clamps negative available space to zero.
	if negAvail.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("negative container = %v, want clamped 0x0", negAvail.Size())
	}
}

func TestP15StackLayoutsEmpty(t *testing.T) {
	if got := (&StackFixedRatioUnpadded{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("Unpadded MinSize(nil) = %v, want 0x0", got)
	}
	if got := (&StackPadded{}).MinSize(nil); got != (fyne.NewSize(2*theme.Padding(), 2*theme.Padding())) {
		t.Errorf("StackPadded MinSize(nil) = %v, want 2 paddings (current: border even when empty)", got)
	}
	(&StackPadded{}).Layout(nil, fyne.NewSize(10, 10)) // must not panic
}
