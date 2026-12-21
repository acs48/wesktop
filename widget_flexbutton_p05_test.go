// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Tests for backlog item P0-5: FlexButton MinSize math must come from ONE
// formula (settled image-stack width + text width + "more" icon), used by
// both constructors and NewDataReader — the old reader re-added
// sideIcon+2*Padding with += and never re-derived from the image floor, so
// renames permanently widened (compressed/side-icon) or drifted buttons.
// Also: the tooltip popup must not park above the window top edge (Fyne
// popUpRenderer only clamps bottom/right). The repaint-gating half of P0-5
// is not assertion-observable under the on-demand-paint test driver
// (AGENTS.md repaint discipline), so steady-state benchmarks cover it instead.

const p05FullH = float32(60)
const p05TextH = float32(20)

func p05Item(name string, showName bool) *ActionItem {
	return NewActionItem(name, name+" description", showName, false,
		[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0, nil, nil)
}

// p05Button builds a data-driven button in a realistically sized window
// (popup-position tests need a canvas with actual size, not 0x0).
func p05Button(t *testing.T, item *ActionItem, horiz, moreIcon, below bool) *FlexButton {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	btn := NewFlexButtonFromActionItem(item, horiz, false, moreIcon, below, p05FullH, p05TextH, win.Canvas(), nil)
	t.Cleanup(btn.Dispose)
	return btn
}

// p05WantWidth is the independent statement of the ONE formula the widget
// must implement: image floor, plus text width when shown, plus the settled
// "more" icon (sum beside, max below). Callers pass the CURRENT label width.
func p05WantWidth(btn *FlexButton, txtWidth float32) float32 {
	w := btn.imageMaxMinSize.Width
	if !btn.compressText {
		if btn.textIconHorizontal {
			w += txtWidth
		} else if txtWidth > w {
			w = txtWidth
		}
	}
	if btn.hasMoreIcon && btn.mSideImage != nil {
		side := btn.mSideImage.MinSize().Width
		if btn.isMoreIconBelow {
			if side > w {
				w = side
			}
		} else {
			w += side
		}
	}
	return w
}

func p05LabelWidth(btn *FlexButton) float32 {
	if btn.mTextLabel == nil {
		return 0
	}
	return btn.mTextLabel.MinSize().Width
}

func p05CheckFormula(t *testing.T, btn *FlexButton, ctx string) {
	t.Helper()
	want := p05WantWidth(btn, p05LabelWidth(btn))
	if got := btn.MinSize().Width; math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("%s: MinSize().Width = %v, want %v (image %v, text %v, side %v)",
			ctx, got, want, btn.imageMaxMinSize.Width, p05LabelWidth(btn), sideW(btn))
	}
}

func sideW(btn *FlexButton) float32 {
	if btn.mSideImage == nil {
		return 0
	}
	return btn.mSideImage.MinSize().Width
}

// TestP05RenameKeepsFormula is the growth regression: every rename must land
// exactly on the formula value — the old reader's "+= sideIcon + 2*Padding"
// without a reset grew compressed side-icon buttons on each rename and
// drifted all side-icon buttons by 2*Padding.
func TestP05RenameKeepsFormula(t *testing.T) {
	cases := []struct {
		name     string
		horiz    bool
		showName bool
	}{
		{"horizontal-compressed", true, false}, // ribbon submenu shape
		{"horizontal-shown", true, true},
		{"vertical-compressed", false, false},
		{"vertical-shown", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := p05Item("AAAA", tc.showName)
			btn := p05Button(t, item, tc.horiz, true, false)
			p05CheckFormula(t, btn, "construction")
			for _, n := range []string{"BBBB", "CCCC", "DDDD", "A much longer label", "x"} {
				item.SetName(n)
				p05CheckFormula(t, btn, "after rename to "+n)
			}
		})
	}
}

// TestP05BelowRenameKeepsFormula guards the isMoreIconBelow path (max, never
// sum) with the same exact-formula check.
func TestP05BelowRenameKeepsFormula(t *testing.T) {
	for _, horiz := range []bool{false, true} {
		item := p05Item("AAAA", true)
		btn := p05Button(t, item, horiz, true, true)
		p05CheckFormula(t, btn, "construction below")
		for _, n := range []string{"BBBB", "A much longer label", "x"} {
			item.SetName(n)
			p05CheckFormula(t, btn, "after rename to "+n)
		}
	}
}

// TestP05VerticalShrinksOnShorterName pins that a vertical button re-derives
// its width from the image floor when the text shrinks (old code only ever
// raised the width above the floor, never back down).
func TestP05VerticalShrinksOnShorterName(t *testing.T) {
	item := p05Item("A very long command name", true)
	btn := p05Button(t, item, false, false, false)
	long := btn.MinSize().Width
	if long <= btn.imageMaxMinSize.Width {
		t.Fatalf("harness: long name did not exceed the image floor (%v vs %v)", long, btn.imageMaxMinSize.Width)
	}

	item.SetName("x")
	if got, want := btn.MinSize().Width, btn.imageMaxMinSize.Width; math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("after shortening, MinSize().Width = %v, want back at the image floor %v (was %v)", got, want, long)
	}
}

// TestP05ConstructorGeometryPins locks the construction widths to the same
// formula, so constructors and the reader cannot drift apart again.
func TestP05ConstructorGeometryPins(t *testing.T) {
	cases := []struct {
		name  string
		horiz bool
		hide  bool
		more  bool
		below bool
	}{
		{"vertical-shown", false, false, false, false},
		{"horizontal-shown", true, false, false, false},
		{"vertical-hidden", false, true, false, false},
		{"vertical-shown-below-icon", false, false, true, true},
		{"vertical-hidden-below-icon", false, true, true, true},
		{"horizontal-shown-side-icon", true, false, true, false},
		{"horizontal-hidden-side-icon", true, true, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := test.NewApp()
			t.Cleanup(a.Quit)
			win := test.NewWindow(nil)
			win.Resize(fyne.NewSize(400, 400))
			btn := NewFlexButton("Build me", []fyne.Resource{theme.InfoIcon()}, tc.horiz, tc.hide,
				false, tc.more, tc.below, p05FullH, p05TextH, win.Canvas(), nil, nil, nil)
			t.Cleanup(btn.Dispose)
			p05CheckFormula(t, btn, "construction")
		})
	}
}

// TestP05StateSwitchVisibility pins one-icon-per-state: only the image whose
// index matches the refresher state is visible, including the state the item
// was built with.
func TestP05StateSwitchVisibility(t *testing.T) {
	item := NewActionItem("Toggle", "d", true, false,
		[]fyne.Resource{theme.InfoIcon(), theme.CancelIcon(), theme.ConfirmIcon()},
		false, false, false, 2, nil, nil)
	btn := p05Button(t, item, false, false, false)

	check := func(want int) {
		t.Helper()
		for i, o := range btn.mPrimImage {
			if o.Visible() != (i == want) {
				t.Errorf("state %d: image %d visible=%v, want %v", want, i, o.Visible(), i == want)
			}
		}
	}
	check(2)
	item.SetState(0)
	check(0)
	item.SetState(1)
	check(1)
}

// p05PopupContentPos returns the popup content's absolute position — the
// observable the Fyne popUp renderer actually moves (PopUp itself is always
// canvas-sized at 0,0; see fyne widget/popup.go Move doc).
func p05PopupContentPos(btn *FlexButton) fyne.Position {
	return btn.mPopUp.Content.Position()
}

func p05InnerOffset() float32 {
	return theme.Size(theme.SizeNameInnerPadding) / 2
}

// TestP05TooltipPopupClampedAtTop: arming a popup 3 px below the window top
// must not park it at a negative Y (Fyne clamps only bottom/right;
// SizableLabel clamps top — FlexButton must match).
func TestP05TooltipPopupClampedAtTop(t *testing.T) {
	old := tooltipDelay
	tooltipDelay = 20 * time.Millisecond
	t.Cleanup(func() { tooltipDelay = old })

	item := p05Item("Top edge", false)
	btn := p05Button(t, item, false, false, false)
	btn.Resize(fyne.NewSize(btn.MinSize().Width, 50)) // hides the compressed label — arms the popup
	probe := p02Probe(t, btn)

	btn.Move(fyne.NewPos(0, 0))
	tooltipClock.arm(btn, fyne.NewPos(5, 3)) // popup is ~36 px tall: unclamped Y would be negative
	p02WaitProbe(t, probe, "popup did not show")

	if !btn.mPopUp.Visible() {
		t.Fatal("popup should be visible")
	}
	if y := p05PopupContentPos(btn).Y; y < 0 {
		t.Errorf("popup content at Y=%v (clips above the window); want >= 0", y)
	}
}

// TestP05TooltipPopupAnchoredAbove pins the unclamped case: with room, the
// popup content sits directly above the armed point (widget-absolute Y
// minus popup height), X at the point, plus the renderer's inner offset.
func TestP05TooltipPopupAnchoredAbove(t *testing.T) {
	old := tooltipDelay
	tooltipDelay = 20 * time.Millisecond
	t.Cleanup(func() { tooltipDelay = old })

	item := p05Item("Room above", false)
	btn := p05Button(t, item, false, false, false)
	btn.Resize(fyne.NewSize(btn.MinSize().Width, 50))
	probe := p02Probe(t, btn)

	btn.Move(fyne.NewPos(10, 200))
	pinPos := fyne.NewPos(5, 150)
	popH := btn.mPopUp.MinSize().Height
	off := p05InnerOffset()
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn)
	tooltipClock.arm(btn, pinPos)
	p02WaitProbe(t, probe, "popup did not show")

	wantY := abs.Y + pinPos.Y - popH + off
	if y := p05PopupContentPos(btn).Y; math.Abs(float64(y)-float64(wantY)) > 0.01 {
		t.Errorf("popup content Y = %v, want %v (mouse absolute %v minus popup height %v plus offset %v)",
			y, wantY, abs.Y+pinPos.Y, popH, off)
	}
}

// BenchmarkP05RefreshSteady measures the full-widget repaint path with no
// state change (what every bound ActionItem publish triggered on every
// button). The gating fix must collapse this to near-zero work.
func BenchmarkP05RefreshSteady(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	item := NewActionItem("Bench", "d", true, false,
		[]fyne.Resource{theme.InfoIcon(), theme.CancelIcon(), theme.ConfirmIcon()},
		false, false, false, 0, nil, nil)
	btn := NewFlexButtonFromActionItem(item, false, false, true, false, p05FullH, p05TextH, win.Canvas(), nil)
	defer btn.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		btn.Refresh()
	}
}

// BenchmarkP05PublishNoChange measures a data publish that changes nothing
// (ActionItem setters always notify; the reader must be inert).
func BenchmarkP05PublishNoChange(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	item := NewActionItem("Steady", "d", true, false,
		[]fyne.Resource{theme.InfoIcon(), theme.CancelIcon()},
		false, false, false, 0, nil, nil)
	btn := NewFlexButtonFromActionItem(item, false, false, true, false, p05FullH, p05TextH, win.Canvas(), nil)
	defer btn.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item.SetName("Steady")
	}
}
