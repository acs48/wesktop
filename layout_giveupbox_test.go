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

// Unit tests for the give-up-last layouts: pure layout math plus the Hide()/
// Show() side effect that the layouts perform on the second object.

func giveUpObjs() (*fixedMinObject, *fixedMinObject) {
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(60, 20)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(30, 10)}
	return a, b
}

func TestP15GiveUpVBoxMinSize(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a, b := giveUpObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(60, 20)) {
		t.Errorf("MinSize = %v, want 60x20 (first object only)", got)
	}
	if got := d.MinSize([]fyne.CanvasObject{a}); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(1 obj) = %v, want 0x0", got)
	}
}

func TestP15GiveUpVBoxBothFit(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a, b := giveUpObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(70, 40))

	if !b.Visible() {
		t.Fatal("sufficient space must keep the second object visible")
	}
	if b.Size() != (fyne.NewSize(70, 10)) || b.Position() != (fyne.NewPos(0, 30)) {
		t.Errorf("second object = %v@%v, want 70x10@(0,30)", b.Size(), b.Position())
	}
	if a.Size() != (fyne.NewSize(70, 30)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("first object = %v@%v, want 70x30@(0,0)", a.Size(), a.Position())
	}
}

func TestP15GiveUpVBoxSacrificesOnHeight(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a, b := giveUpObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(70, 25))

	if b.Visible() {
		t.Fatal("height below the combined minimum must hide the second object")
	}
	if a.Size() != (fyne.NewSize(70, 25)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("first object = %v@%v, want 70x25@(0,0) filling the container", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("hidden second object = %v, want untouched 0x0 (give-up only hides, does not resize)", b.Size())
	}
}

func TestP15GiveUpVBoxSacrificesOnWidth(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a, b := giveUpObjs()

	// Height suffices (40 >= 30) but width is below the larger MinSize width (60).
	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(50, 40))

	if b.Visible() {
		t.Fatal("width below the larger MinSize width must hide the second object")
	}
	if a.Size() != (fyne.NewSize(50, 40)) {
		t.Errorf("first object = %v, want 50x40", a.Size())
	}
}

func TestP15GiveUpVBoxShowsObjectBackOnRegrownSpace(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a, b := giveUpObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(70, 10)) // sacrifice
	if b.Visible() {
		t.Fatal("expected sacrifice")
	}

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(70, 40)) // space returns
	if !b.Visible() {
		t.Fatal("regrown space must show the second object back")
	}
	if b.Position() != (fyne.NewPos(0, 30)) {
		t.Errorf("second object = @%v, want @(0,30)", b.Position())
	}
}

func TestP15GiveUpVBoxWrongCountCollapses(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedVBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	a.Resize(fyne.NewSize(10, 10))

	d.Layout([]fyne.CanvasObject{a}, fyne.NewSize(50, 50))

	if a.Size() != (fyne.NewSize(0, 0)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("misconfigured child = %v@%v, want 0x0@(0,0)", a.Size(), a.Position())
	}
}

func TestP15GiveUpHBoxBothFit(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a, b := giveUpObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 50))

	if !b.Visible() {
		t.Fatal("sufficient space must keep the second object visible")
	}
	if b.Size() != (fyne.NewSize(30, 50)) || b.Position() != (fyne.NewPos(70, 0)) {
		t.Errorf("second object = %v@%v, want 30x50@(70,0)", b.Size(), b.Position())
	}
	if a.Size() != (fyne.NewSize(70, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("first object = %v@%v, want 70x50@(0,0)", a.Size(), a.Position())
	}
}

func TestP15GiveUpHBoxSacrificesOnWidth(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a, b := giveUpObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(80, 50))

	if b.Visible() {
		t.Fatal("width below the combined minimum must hide the second object")
	}
	if a.Size() != (fyne.NewSize(80, 50)) {
		t.Errorf("first object = %v@%v, want 80x50@(0,0)", a.Size(), a.Position())
	}
}

func TestP15GiveUpHBoxPinsCurrentHeightThreshold(t *testing.T) {
	// Pins CURRENT behavior pending the reviewed defect fix: the cross-axis
	// (height) threshold only considers the FIRST object's MinSize height — a
	// taller second object is squashed to the container height instead of
	// triggering a give-up.
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{R: 1}), min: fyne.NewSize(60, 20)}
	b := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(30, 40)}

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 30))

	if !b.Visible() {
		t.Fatal("current threshold ignores the second object's height: expected no sacrifice")
	}
	if b.Size() != (fyne.NewSize(30, 30)) {
		t.Errorf("second object = %v, want squashed 30x30 (below its 40 MinSize)", b.Size())
	}
}

func TestP15GiveUpHBoxMinSize(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a, b := giveUpObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(60, 20)) {
		t.Errorf("MinSize = %v, want 60x20 (first object only)", got)
	}
	if got := d.MinSize([]fyne.CanvasObject{a}); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(1 obj) = %v, want 0x0", got)
	}
}

func TestP15GiveUpHBoxSacrificesOnHeight(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a, b := giveUpObjs()

	// Width suffices (100 >= 90) but height is below the first MinSize height.
	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 15))

	if b.Visible() {
		t.Fatal("height below the threshold must hide the second object")
	}
	if a.Size() != (fyne.NewSize(100, 15)) {
		t.Errorf("first object = %v, want 100x15", a.Size())
	}
}

func TestP15GiveUpHBoxWrongCountCollapses(t *testing.T) {
	d := &GiveUpLastExpandingUnpaddedHBox{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	a.Resize(fyne.NewSize(10, 10))

	d.Layout([]fyne.CanvasObject{a}, fyne.NewSize(50, 50))

	if a.Size() != (fyne.NewSize(0, 0)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("misconfigured child = %v@%v, want 0x0@(0,0)", a.Size(), a.Position())
	}
}
