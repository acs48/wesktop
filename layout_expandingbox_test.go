// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Unit tests for the expanding-box layouts: pure layout math, pinning the
// documented MinSize/Layout contracts. Cases marked "pins current behavior"
// lock geometry that is under review (padding gaps, expanding-slot handling of
// invisible objects) so any later fix is an explicit, visible change.

func almostEqualF32(got, want float32) bool {
	return math.Abs(float64(got-want)) < 1e-3
}

func TestP15ExpandingLastUnpaddedVBoxMinSize(t *testing.T) {
	d := &ExpandingLastUnpaddedVBox{}
	a, b, c := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(50, 60)) {
		t.Errorf("MinSize = %v, want 50x60", got)
	}
	b.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(50, 40)) {
		t.Errorf("MinSize with hidden middle = %v, want 50x40", got)
	}
}

func TestP15ExpandingLastUnpaddedVBoxLayout(t *testing.T) {
	d := &ExpandingLastUnpaddedVBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 10)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x10@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(100, 20)) || b.Position() != (fyne.NewPos(0, 10)) {
		t.Errorf("object 1 = %v@%v, want 100x20@(0,10)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(100, 70)) || c.Position() != (fyne.NewPos(0, 30)) {
		t.Errorf("expanded last = %v@%v, want 100x70@(0,30)", c.Size(), c.Position())
	}
}

func TestP15ExpandingLastVBoxHiddenLastKeepsExpandingSlot(t *testing.T) {
	// Pins current behavior: an invisible LAST object is still laid out and
	// consumes the expanding space.
	d := &ExpandingLastUnpaddedVBox{}
	a, b, _ := eqObjs()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 10)) {
		t.Errorf("object 0 = %v, want 100x10", a.Size())
	}
	if b.Size() != (fyne.NewSize(100, 90)) || b.Position() != (fyne.NewPos(0, 10)) {
		t.Errorf("hidden last = %v@%v, want 100x90@(0,10) (current slot-keeping)", b.Size(), b.Position())
	}
}

func TestP15ExpandingLastVBoxHiddenMiddleUntouched(t *testing.T) {
	d := &ExpandingLastUnpaddedVBox{}
	a, b, c := eqObjs()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 10)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x10@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(0, 0)) || b.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("hidden middle = %v@%v, want untouched 0x0@(0,0)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(100, 90)) || c.Position() != (fyne.NewPos(0, 10)) {
		t.Errorf("expanded last = %v@%v, want 100x90@(0,10)", c.Size(), c.Position())
	}
}

func TestP15ExpandingFirstUnpaddedVBoxLayout(t *testing.T) {
	d := &ExpandingFirstUnpaddedVBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("expanded first = %v@%v, want 100x50@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(100, 20)) || b.Position() != (fyne.NewPos(0, 50)) {
		t.Errorf("object 1 = %v@%v, want 100x20@(0,50)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(100, 30)) || c.Position() != (fyne.NewPos(0, 70)) {
		t.Errorf("object 2 = %v@%v, want 100x30@(0,70)", c.Size(), c.Position())
	}
}

func TestP15ExpandingFirstVBoxHiddenFirstKeepsExpandingSlot(t *testing.T) {
	// Pins current behavior: an invisible FIRST object still holds the
	// expanding slot.
	d := &ExpandingFirstUnpaddedVBox{}
	a, b, c := eqObjs()
	a.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 50)) {
		t.Errorf("hidden first = %v, want 100x50 (current slot-keeping)", a.Size())
	}
	if c.Position() != (fyne.NewPos(0, 70)) {
		t.Errorf("object 2 = @%v, want @(0,70)", c.Position())
	}
}

func TestP15ExpandingFirstVBoxHiddenMiddleSkipped(t *testing.T) {
	d := &ExpandingFirstUnpaddedVBox{}
	a, b, c := eqObjs()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 70)) {
		t.Errorf("expanded first = %v, want 100x70", a.Size())
	}
	if b.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("hidden middle = %v, want untouched 0x0", b.Size())
	}
	if c.Size() != (fyne.NewSize(100, 30)) || c.Position() != (fyne.NewPos(0, 70)) {
		t.Errorf("object 2 = %v@%v, want 100x30@(0,70)", c.Size(), c.Position())
	}
}

func TestP15ExpandingFirstUnpaddedVBoxEmpty(t *testing.T) {
	d := &ExpandingFirstUnpaddedVBox{}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(nil) = %v, want 0x0", got)
	}
	d.Layout(nil, fyne.NewSize(100, 100)) // must not panic
}

func TestP15ExpandingLastPaddedVBoxMinSize(t *testing.T) {
	d := &ExpandingLastPaddedVBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(40, 30+theme.Padding())) {
		t.Errorf("MinSize = %v, want 40x%v", got, 30+theme.Padding())
	}
	if got := d.MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(nil) = %v, want 0x0", got)
	}
}

func TestP15ExpandingLastPaddedVBoxLayout(t *testing.T) {
	d := &ExpandingLastPaddedVBox{}
	a, b, c := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 10)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x10@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(100, 20)) || b.Position() != (fyne.NewPos(0, 10+p)) {
		t.Errorf("object 1 = %v@%v, want 100x20@(0,%v)", b.Size(), b.Position(), 10+p)
	}
	wantH := float32(100) - 30 - 2*p
	if c.Size() != (fyne.NewSize(100, wantH)) || c.Position() != (fyne.NewPos(0, 30+2*p)) {
		t.Errorf("expanded last = %v@%v, want 100x%v@(0,%v)", c.Size(), c.Position(), wantH, 30+2*p)
	}
}

func TestP15ExpandingFirstPaddedVBoxMinSize(t *testing.T) {
	d := &ExpandingFirstPaddedVBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(40, 30+theme.Padding())) {
		t.Errorf("MinSize = %v, want 40x%v", got, 30+theme.Padding())
	}
}

func TestP15ExpandingFirstPaddedVBoxGaps(t *testing.T) {
	// Fixed children stack upward from the container bottom edge (last one
	// flush), separated by one theme.Padding(); the expanding object keeps a
	// padding gap to the first fixed object.
	d := &ExpandingFirstPaddedVBox{}
	a, b, c := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if c.Size() != (fyne.NewSize(100, 30)) || c.Position() != (fyne.NewPos(0, 70)) {
		t.Errorf("bottom object = %v@%v, want 100x30@(0,70) (flush at bottom)", c.Size(), c.Position())
	}
	if b.Size() != (fyne.NewSize(100, 20)) || b.Position() != (fyne.NewPos(0, 50-p)) {
		t.Errorf("middle object = %v@%v, want 100x20@(0,%v)", b.Size(), b.Position(), 50-p)
	}
	if a.Size() != (fyne.NewSize(100, 50-2*p)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("expanded first = %v@%v, want 100x%v@(0,0) (gap to middle)", a.Size(), a.Position(), 50-2*p)
	}
}

func TestP15ExpandingLastUnpaddedHBoxMinSize(t *testing.T) {
	d := &ExpandingLastUnpaddedHBox{}
	a, b, c := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(120, 30)) {
		t.Errorf("MinSize = %v, want 120x30", got)
	}
	a.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(90, 30)) {
		t.Errorf("MinSize with hidden first = %v, want 90x30", got)
	}
}

func TestP15ExpandingLastUnpaddedHBoxLayout(t *testing.T) {
	d := &ExpandingLastUnpaddedHBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 50))

	if a.Size() != (fyne.NewSize(30, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 30x50@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(40, 50)) || b.Position() != (fyne.NewPos(30, 0)) {
		t.Errorf("object 1 = %v@%v, want 40x50@(30,0)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(30, 50)) || c.Position() != (fyne.NewPos(70, 0)) {
		t.Errorf("expanded last = %v@%v, want 30x50@(70,0)", c.Size(), c.Position())
	}
}

func TestP15ExpandingLastHBoxHiddenLastKeepsExpandingSlot(t *testing.T) {
	// Pins current behavior (mirror of the VBox case).
	d := &ExpandingLastUnpaddedHBox{}
	a, b, _ := eqObjs()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 50))

	if b.Size() != (fyne.NewSize(70, 50)) || b.Position() != (fyne.NewPos(30, 0)) {
		t.Errorf("hidden last = %v@%v, want 70x50@(30,0) (current slot-keeping)", b.Size(), b.Position())
	}
}

func TestP15ExpandingFirstUnpaddedHBoxMinSize(t *testing.T) {
	d := &ExpandingFirstUnpaddedHBox{}
	a, b, c := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b, c}); got != (fyne.NewSize(120, 30)) {
		t.Errorf("MinSize = %v, want 120x30", got)
	}
}

func TestP15ExpandingFirstUnpaddedHBoxLayout(t *testing.T) {
	d := &ExpandingFirstUnpaddedHBox{}
	a, b, c := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 50))

	if a.Size() != (fyne.NewSize(10, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("expanded first = %v@%v, want 10x50@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(40, 50)) || b.Position() != (fyne.NewPos(10, 0)) {
		t.Errorf("object 1 = %v@%v, want 40x50@(10,0)", b.Size(), b.Position())
	}
	if c.Size() != (fyne.NewSize(50, 50)) || c.Position() != (fyne.NewPos(50, 0)) {
		t.Errorf("object 2 = %v@%v, want 50x50@(50,0)", c.Size(), c.Position())
	}
}

func TestP15ExpandingFirstHBoxHiddenFirstKeepsExpandingSlot(t *testing.T) {
	// Pins current behavior (mirror of the VBox case).
	d := &ExpandingFirstUnpaddedHBox{}
	a, b, c := eqObjs()
	a.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 50))

	if a.Size() != (fyne.NewSize(10, 50)) {
		t.Errorf("hidden first = %v, want 10x50 (current slot-keeping)", a.Size())
	}
}

func TestP15ExpandingFirstPaddedHBoxMinSize(t *testing.T) {
	d := &ExpandingFirstPaddedHBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(70+theme.Padding(), 20)) {
		t.Errorf("MinSize = %v, want %vx20", got, 70+theme.Padding())
	}
}

func TestP15ExpandingFirstPaddedHBoxGaps(t *testing.T) {
	// Fixed children stack leftward from the container right edge (last one
	// flush), separated by one theme.Padding(); the expanding object keeps a
	// padding gap to the first fixed object.
	d := &ExpandingFirstPaddedHBox{}
	a, b, c := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 50))

	if c.Size() != (fyne.NewSize(50, 50)) || c.Position() != (fyne.NewPos(50, 0)) {
		t.Errorf("right object = %v@%v, want 50x50@(50,0)", c.Size(), c.Position())
	}
	if b.Size() != (fyne.NewSize(40, 50)) || b.Position() != (fyne.NewPos(10-p, 0)) {
		t.Errorf("middle object = %v@%v, want 40x50@(%v,0)", b.Size(), b.Position(), 10-p)
	}
	if a.Size() != (fyne.NewSize(10-2*p, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("expanded first = %v@%v, want %vx50@(0,0) (gap to middle)", a.Size(), a.Position(), 10-2*p)
	}
}

func TestP15ExpandingAllProportionallyPaddedHBoxMinSize(t *testing.T) {
	d := &ExpandingAllProportionallyPaddedHBox{}
	a, b, _ := eqObjs()

	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(70+theme.Padding(), 20)) {
		t.Errorf("MinSize = %v, want %vx20", got, 70+theme.Padding())
	}
	a.Hide()
	if got := d.MinSize([]fyne.CanvasObject{a, b}); got != (fyne.NewSize(40, 20)) {
		t.Errorf("MinSize with hidden = %v, want 40x20", got)
	}
}

func TestP15ExpandingAllProportionallyHBoxExactFit(t *testing.T) {
	d := &ExpandingAllProportionallyPaddedHBox{}
	a, b, c := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(70+p, 50))

	if a.Size() != (fyne.NewSize(30, 50)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 30x50@(0,0) (no extra width)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(40, 50)) || b.Position() != (fyne.NewPos(30+p, 0)) {
		t.Errorf("object 1 = %v@%v, want 40x50@(%v,0)", b.Size(), b.Position(), 30+p)
	}
	if c.Size() != (fyne.NewSize(50, 50)) || c.Position() != (fyne.NewPos(70+2*p, 0)) {
		t.Errorf("object 2 = %v@%v, want 50x50@(%v,0) (overflows at min)", c.Size(), c.Position(), 70+2*p)
	}
	if !almostEqualF32(c.Position().X, 70+2*p) {
		t.Errorf("object 2 pos exact-check failed")
	}
}

func TestP15ExpandingAllProportionallyHBoxScalesExtraWidth(t *testing.T) {
	d := &ExpandingAllProportionallyPaddedHBox{}
	a, b, _ := eqObjs()
	p := theme.Padding()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(98+p, 50))

	// wMin = 70, extra = 28 → multiplier = 98/70.
	m := float32(98) / float32(70)
	if !almostEqualF32(a.Size().Width, 30*m) || !almostEqualF32(a.Size().Height, 50) {
		t.Errorf("object 0 = %v, want %vx50", a.Size(), 30*m)
	}
	if !almostEqualF32(b.Size().Width, 40*m) {
		t.Errorf("object 1 width = %v, want %v", b.Size().Width, 40*m)
	}
	if !almostEqualF32(b.Position().X, 30*m+p) {
		t.Errorf("object 1 x = %v, want %v", b.Position().X, 30*m+p)
	}
}

func TestP15ExpandingAllProportionallyHBoxHiddenSkipped(t *testing.T) {
	d := &ExpandingAllProportionallyPaddedHBox{}
	a, b, c := eqObjs()
	c.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(70+theme.Padding(), 50))

	if c.Size() != (fyne.NewSize(0, 0)) || c.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("hidden object = %v@%v, want untouched 0x0@(0,0)", c.Size(), c.Position())
	}
}

func TestP15ExpandingLastPaddedVBoxHiddenLastKeepsExpandingSlot(t *testing.T) {
	// Pins current behavior: invisible last is still appended and expands.
	d := &ExpandingLastPaddedVBox{}
	a, b, _ := eqObjs()
	p := theme.Padding()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 100))

	if a.Size() != (fyne.NewSize(100, 10)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("object 0 = %v@%v, want 100x10@(0,0)", a.Size(), a.Position())
	}
	if b.Size() != (fyne.NewSize(100, 90-p)) || b.Position() != (fyne.NewPos(0, 10+p)) {
		t.Errorf("hidden last = %v@%v, want 100x%v@(0,%v)", b.Size(), b.Position(), 90-p, 10+p)
	}
}

func TestP15ExpandingFirstPaddedVBoxHiddenMiddleSkipped(t *testing.T) {
	d := &ExpandingFirstPaddedVBox{}
	a, b, c := eqObjs()
	p := theme.Padding()
	b.Hide()

	d.Layout([]fyne.CanvasObject{a, b, c}, fyne.NewSize(100, 100))

	if b.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("hidden middle = %v, want untouched 0x0", b.Size())
	}
	if c.Size() != (fyne.NewSize(100, 30)) || c.Position() != (fyne.NewPos(0, 70)) {
		t.Errorf("bottom object = %v@%v, want 100x30@(0,70)", c.Size(), c.Position())
	}
	if a.Size() != (fyne.NewSize(100, 70-p)) {
		t.Errorf("expanded first = %v, want 100x%v", a.Size(), 70-p)
	}
}

func TestP15ExpandingLastVBoxOverflowClampsZero(t *testing.T) {
	// Oversized fixed children: the expansion slot clamps to zero height
	// instead of going negative.
	d := &ExpandingLastUnpaddedVBox{}
	a, b, _ := eqObjs()

	d.Layout([]fyne.CanvasObject{a, b}, fyne.NewSize(100, 5))

	assertFiniteSize(t, "overflowing expansion", b.Size())
	if b.Size() != (fyne.NewSize(100, 0)) || b.Position() != (fyne.NewPos(0, 10)) {
		t.Errorf("expanded last = %v@%v, want 100x0@(0,10) (clamped)", b.Size(), b.Position())
	}
}

func TestP15ExpandingFirstVariantsEmpty(t *testing.T) {
	// Empty-container guard paths for every First-variant layout.
	(&ExpandingFirstPaddedVBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingFirstUnpaddedHBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingFirstPaddedHBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingLastUnpaddedVBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingLastPaddedVBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingLastUnpaddedHBox{}).Layout(nil, fyne.NewSize(100, 100))
	(&ExpandingAllProportionallyPaddedHBox{}).Layout(nil, fyne.NewSize(100, 100))

	if got := (&ExpandingFirstPaddedHBox{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("FirstPaddedHBox.MinSize(nil) = %v, want 0x0", got)
	}
	if got := (&ExpandingFirstUnpaddedHBox{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("FirstUnpaddedHBox.MinSize(nil) = %v, want 0x0", got)
	}
	if got := (&ExpandingLastUnpaddedVBox{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("LastUnpaddedVBox.MinSize(nil) = %v, want 0x0", got)
	}
	if got := (&ExpandingLastUnpaddedHBox{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("LastUnpaddedHBox.MinSize(nil) = %v, want 0x0", got)
	}
	if got := (&ExpandingAllProportionallyPaddedHBox{}).MinSize(nil); got != (fyne.NewSize(0, 0)) {
		t.Errorf("AllProportionally.MinSize(nil) = %v, want 0x0", got)
	}
}

func TestP15NewExpandingVBoxHelpers(t *testing.T) {
	a, b, _ := eqObjs()

	cFirst := NewExpandingFirstVBox(a, b)
	if _, ok := cFirst.Layout.(*ExpandingFirstUnpaddedVBox); !ok {
		t.Errorf("NewExpandingFirstVBox layout = %T, want *ExpandingFirstUnpaddedVBox", cFirst.Layout)
	}
	if len(cFirst.Objects) != 2 || cFirst.Objects[0] != fyne.CanvasObject(a) || cFirst.Objects[1] != fyne.CanvasObject(b) {
		t.Errorf("NewExpandingFirstVBox objects = %v, want [a b]", cFirst.Objects)
	}

	cLast := NewExpandingLastVBox(a, b)
	if _, ok := cLast.Layout.(*ExpandingLastUnpaddedVBox); !ok {
		t.Errorf("NewExpandingLastVBox layout = %T, want *ExpandingLastUnpaddedVBox", cLast.Layout)
	}
}
