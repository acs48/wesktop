// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Pin tests for backlog item P1-7: the behaviors the rewritten FlexButton
// documentation promises (interaction dispatch, hover/tap colors, tooltip
// paths, theme re-read contract, constructor panics, SetMinSize scope,
// disposed guards). These pin CURRENT behavior — the P1-7 doc rewrite must
// match them, not the other way around.

type p17Theme struct {
	fyne.Theme
	button color.Color
}

func (t p17Theme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if n == theme.ColorNameButton {
		return t.button
	}
	return t.Theme.Color(n, v)
}

func p17Plain(t *testing.T, text string, compress bool, item *ActionItem, tt binding.String) *FlexButton {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	var btn *FlexButton
	if item != nil {
		btn = NewFlexButtonFromActionItem(item, false, false, false, false, p05FullH, p05TextH, win.Canvas(), tt)
	} else {
		btn = NewFlexButton(text, []fyne.Resource{theme.InfoIcon()}, false, compress, false, false, false,
			p05FullH, p05TextH, win.Canvas(), nil, nil, tt)
	}
	t.Cleanup(btn.Dispose)
	return btn
}

// TestP17TapReportsState pins the callback contract: OnTapped fires with the
// CURRENT state value.
func TestP17TapReportsState(t *testing.T) {
	item := p05Item("Tap me", true)
	btn := p17Plain(t, "", false, item, nil)
	got := -1
	btn.OnTapped = func(state int) { got = state }

	item.SetState(1)
	btn.Tapped(&fyne.PointEvent{})
	if got != 1 {
		t.Errorf("OnTapped got state %d, want 1", got)
	}
}

// TestP17DisabledTapDoesNotFire pins that a disabled bound button swallows
// taps (the model disables it via the data path).
func TestP17DisabledTapDoesNotFire(t *testing.T) {
	item := p05Item("Off limits", true)
	btn := p17Plain(t, "", false, item, nil)
	fired := false
	btn.OnTapped = func(int) { fired = true }

	item.Disable(true)
	if !btn.Disabled() {
		t.Fatal("harness: refresher Disable(true) did not disable the button")
	}
	btn.Tapped(&fyne.PointEvent{})
	if fired {
		t.Error("a disabled button must not fire OnTapped")
	}
}

// TestP17HoverBackgroundColors pins the hover/disabled background contract:
// MouseIn blends hover over the base, MouseOut restores it, and a disabled
// button blends against the disabled color.
func TestP17HoverBackgroundColors(t *testing.T) {
	btn := p17Plain(t, "Hover", false, nil, nil)
	base := theme.Color(theme.ColorNameButton)
	hover := blendColor(base, theme.Color(theme.ColorNameHover))

	if !colorsEqual(btn.mBackground.FillColor, base) {
		t.Fatalf("initial bg = %v, want the button color %v", btn.mBackground.FillColor, base)
	}
	btn.MouseIn(&desktop.MouseEvent{})
	if !colorsEqual(btn.mBackground.FillColor, hover) {
		t.Errorf("bg after MouseIn = %v, want hover blend %v", btn.mBackground.FillColor, hover)
	}
	btn.MouseOut()
	if !colorsEqual(btn.mBackground.FillColor, base) {
		t.Errorf("bg after MouseOut = %v, want %v restored", btn.mBackground.FillColor, base)
	}

	btn.Disable()
	btn.MouseIn(&desktop.MouseEvent{})
	if disabled := theme.Color(theme.ColorNameDisabled); !colorsEqual(btn.mBackground.FillColor, disabled) {
		t.Errorf("bg on disabled MouseIn = %v, want the plain disabled color %v", btn.mBackground.FillColor, disabled)
	}
}

// TestP17ToolTipperPath pins the status-bar tooltip route: MouseIn writes the
// description (falling back to the name), MouseOut clears it, and NO hover
// popup is built at all while a ToolTipper is bound.
func TestP17ToolTipperPath(t *testing.T) {
	item := NewActionItem("Live", "Live description", true, false,
		[]fyne.Resource{theme.UploadIcon()}, false, false, false, 0, nil, nil)
	tt := binding.NewString()
	btn := p17Plain(t, "", false, item, tt)

	if btn.mPopUp != nil || btn.mPupLbl != nil {
		t.Error("a ToolTipper binding must suppress the popup entirely")
	}

	btn.MouseIn(&desktop.MouseEvent{})
	if got, _ := tt.Get(); got != "Live description" {
		t.Errorf("ToolTipper after MouseIn = %q, want the description", got)
	}
	btn.MouseOut()
	if got, _ := tt.Get(); got != "" {
		t.Errorf("ToolTipper after MouseOut = %q, want cleared", got)
	}

	item.SetDescription("") // empty description falls back to the name
	btn.MouseIn(&desktop.MouseEvent{})
	if got, _ := tt.Get(); got != "Live" {
		t.Errorf("ToolTipper fallback = %q, want the name %q", got, "Live")
	}
}

// TestP17VisibleLabelNeverArmsPopup pins the popup gate: with the label shown
// (no compression), moving the mouse never arms the tooltip countdown.
func TestP17VisibleLabelNeverArmsPopup(t *testing.T) {
	old := tooltipDelay
	tooltipDelay = 30 * time.Millisecond
	t.Cleanup(func() { tooltipDelay = old })

	item := p05Item("Wide enough", true) // showName=true -> label visible
	btn := p17Plain(t, "", false, item, nil)
	btn.Resize(fyne.NewSize(300, 80)) // generous room: the label cannot be omitted
	if btn.mTextLabel == nil || !btn.mTextLabel.Visible() {
		t.Fatal("harness: label should be visible at this size")
	}

	btn.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5)}})
	time.Sleep(10 * tooltipDelay)
	if btn.mPopUp.Visible() {
		t.Error("popup armed although the label is visible — tooltips belong to hidden-label buttons")
	}
}

// TestP17ThemeReReadOnRefresh pins the composite theme contract: FlexButton
// RE-READS the theme on Refresh (live repaint on theme switch — unlike the
// capture-default raw SizableLabel).
func TestP17ThemeReReadOnRefresh(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))

	newBlue := &color.NRGBA{R: 10, G: 20, B: 200, A: 255}
	app.Settings().SetTheme(p17Theme{Theme: test.NewTheme(), button: newBlue})

	btn := NewFlexButton("Theme", []fyne.Resource{theme.InfoIcon()}, false, false, false, false, false,
		p05FullH, p05TextH, win.Canvas(), nil, nil, nil)
	defer btn.Dispose()
	if !colorsEqual(btn.mBackground.FillColor, newBlue) {
		t.Fatalf("bg after themed build = %v, want %v", btn.mBackground.FillColor, newBlue)
	}

	toGreen := &color.NRGBA{R: 0, G: 180, B: 60, A: 255}
	app.Settings().SetTheme(p17Theme{Theme: test.NewTheme(), button: toGreen})
	btn.Refresh() // the documented live-follow path
	if !colorsEqual(btn.mBackground.FillColor, toGreen) {
		t.Errorf("bg after theme switch + Refresh = %v, want %v", btn.mBackground.FillColor, toGreen)
	}
	if !colorsEqual(btn.mTextLabel.mTextColor, theme.Color(theme.ColorNameForeground)) {
		t.Error("label foreground not pushed from the live theme on Refresh")
	}
}

// TestP17OutOfRangeStateShowsNoIcon pins the documented state overflow: a
// state beyond the icon count leaves every icon hidden.
func TestP17OutOfRangeStateShowsNoIcon(t *testing.T) {
	item := NewActionItem("Two icons", "d", true, false,
		[]fyne.Resource{theme.InfoIcon(), theme.CancelIcon()}, false, false, false, 0, nil, nil)
	btn := p17Plain(t, "", false, item, nil)

	item.SetState(7)
	for i, o := range btn.mPrimImage {
		if o.Visible() {
			t.Errorf("state 7 (out of range): image %d still visible, want all hidden", i)
		}
	}
	item.SetState(1)
	if !btn.mPrimImage[1].Visible() || btn.mPrimImage[0].Visible() {
		t.Error("returning to a valid state must show exactly that icon")
	}
}

// TestP17EmptyContentPanic pins NewFlexButton's panic on empty text AND
// empty images. NOTE the documented constructor asymmetry:
// NewFlexButtonFromActionItem builds a nameless/iconless item WITHOUT
// panicking (it always creates the label) — unification is a P2-1 decision.
func TestP17EmptyContentPanic(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	c := test.NewWindow(nil).Canvas()

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewFlexButton: expected a panic on empty text+images")
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, "both text and resource empty") {
			t.Errorf("panic %q lacks the documented message", msg)
		}
	}()
	NewFlexButton("", nil, false, false, false, false, false, p05FullH, p05TextH, c, nil, nil, nil)
}

func TestP17EmptyItemBuildsWithoutPanic(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	c := test.NewWindow(nil).Canvas()

	empty := NewActionItem("", "d", true, false, nil, false, false, false, 0, nil, nil)
	btn := NewFlexButtonFromActionItem(empty, false, false, false, false, p05FullH, p05TextH, c, nil)
	defer btn.Dispose()
	if btn.mTextLabel == nil {
		t.Error("FromActionItem always builds the label (documented asymmetry)")
	}
	if btn.MinSize().Height != p05FullH {
		t.Errorf("MinSize().Height = %v, want %v", btn.MinSize().Height, p05FullH)
	}

	empty.SetName("named later") // the data path fills the empty button in
	if btn.mTextLabel.GetText() != "named later" {
		t.Errorf("label = %q, want %q", btn.mTextLabel.GetText(), "named later")
	}
}

// TestP17NilCanvasNoPopup pins the mCanvas==nil contract: the button builds
// (image-only needs no canvas for its icons) but gets no tooltip popup.
func TestP17NilCanvasNoPopup(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	btn := NewFlexButton("", []fyne.Resource{theme.InfoIcon()}, false, true, false, false, false,
		p05FullH, p05TextH, nil, nil, nil, nil) // text "" + canvas nil: image-only
	defer btn.Dispose()
	if btn.mPopUp != nil {
		t.Error("no canvas means no popup, got one")
	}
	if btn.MinSize().Height != p05FullH {
		t.Errorf("MinSize().Height = %v, want fullHeight %v", btn.MinSize().Height, p05FullH)
	}
}

// TestP17SetMinSizeScope pins SetMinSize's documented (narrow) scope: it
// re-floors the IMAGE min sizes only; the widget's own MinSize() stays the
// layout-driven value (quirk documented in P1-7, owner decision pending in
// P2-7).
func TestP17SetMinSizeScope(t *testing.T) {
	btn := p17Plain(t, "Resize me", false, nil, nil)
	before := btn.MinSize()

	want := fyne.NewSize(123, 45)
	btn.SetMinSize(want)
	for i, o := range btn.mPrimImage {
		if o.MinSize() != want {
			t.Errorf("image %d MinSize = %v, want %v", i, o.MinSize(), want)
		}
	}
	if btn.MinSize() != before {
		t.Errorf("widget MinSize changed %v -> %v; SetMinSize must NOT alter the layout-driven value", before, btn.MinSize())
	}
}

// TestP17DisposedHandlersInert pins the disposed guards on every interaction
// handler: no callbacks, no color mutation, no arming.
func TestP17DisposedHandlersInert(t *testing.T) {
	old := tooltipDelay
	tooltipDelay = 20 * time.Millisecond
	t.Cleanup(func() { tooltipDelay = old })

	item := p05Item("Dead", false)
	btn := p17Plain(t, "", false, item, nil)
	btn.Resize(fyne.NewSize(btn.MinSize().Width, 50))
	fired := false
	btn.OnTapped = func(int) { fired = true }

	btn.Dispose()
	bg := btn.mBackground.FillColor

	btn.MouseIn(&desktop.MouseEvent{})
	btn.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(4, 4)}})
	btn.Tapped(&fyne.PointEvent{})
	btn.MouseOut()
	time.Sleep(40 * time.Millisecond)

	if fired {
		t.Error("Tapped fired OnTapped on a disposed button")
	}
	if !colorsEqual(btn.mBackground.FillColor, bg) {
		t.Errorf("hover mutated a disposed button's background: %v -> %v", bg, btn.mBackground.FillColor)
	}
	if btn.mPopUp.Visible() {
		t.Error("a disposed button armed/showed a tooltip")
	}
}
