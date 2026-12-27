// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Unit + acceptance suite for SizableLabel: height-driven font fitting,
// rune-safe compression, setter consistency, and the migration of the
// truncated-text hover popup to the shared tooltipScheduler (dwell, lazy
// popup with current text/style, dispose hygiene).
//
// Popup-show assertions synchronize through the slProbe token (the test
// driver runs fyne.Do on the scheduler worker goroutine, so reading overlay
// state before the token races the show — see AGENTS.md testing seams);
// timing uses the tooltipDelay seam.

func slWindow(t *testing.T) (fyne.Window, fyne.Canvas) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := test.NewWindow(nil)
	return w, w.Canvas()
}

func slNew(c fyne.Canvas, text string, height float32, padded, center, compress bool, style fyne.TextStyle) *SizableLabel {
	return NewSizableLabel(text, height, padded, center,
		theme.Color(theme.ColorNameForeground), color.Transparent, compress, style, c)
}

// slPopupShown reports whether the label's popup is actually on the overlay
// stack — PopUp.Visible() alone is true from construction until the first
// Hide, which is not the same as "shown".
func slPopupShown(c fyne.Canvas, lbl *SizableLabel) bool {
	if lbl.mPopUp == nil {
		return false
	}
	for _, o := range c.Overlays().List() {
		if o == fyne.CanvasObject(lbl.mPopUp) {
			return true
		}
	}
	return false
}

// slProbe arms the label's test-only synchronization hook: the token is sent
// from inside showTooltip, giving the race detector the happens-before edge
// it needs (the test driver runs fyne.Do on the scheduler goroutine, so
// polling overlay state would otherwise race the show).
func slProbe(t *testing.T, lbl *SizableLabel) chan struct{} {
	t.Helper()
	probe := make(chan struct{}, 1)
	lbl.tooltipProbe.Store(&probe)
	return probe
}

func slWaitShown(t *testing.T, c fyne.Canvas, lbl *SizableLabel, probe chan struct{}, msg string) {
	t.Helper()
	select {
	case <-probe:
	case <-time.After(2 * time.Second):
		t.Fatal(msg)
	}
	if !slPopupShown(c, lbl) {
		t.Fatal(msg)
	}
}

// --- font fitting ---

func TestSizableLabelFontFitsHeight(t *testing.T) {
	_, c := slWindow(t)
	styles := []fyne.TextStyle{{}, {Bold: true}, {Italic: true}}
	for _, h := range []float32{14, 20, 36, 56} {
		for _, st := range styles {
			text := "fit check 0123"
			lbl := slNew(c, text, h, false, false, false, st)
			got := fyne.MeasureText(text, lbl.GetFontSize(), st).Height
			if got > h || got < h-2 {
				t.Errorf("h=%.0f style=%+v: measured text height %.2f not within [%.0f-2, %.0f] (font %.2f)",
					h, st, got, h, h, lbl.GetFontSize())
			}
		}
	}
}

func TestSizableLabelMultilineFitsTotalHeight(t *testing.T) {
	_, c := slWindow(t)
	text := "one\ntwo\nthree\nfour"
	lbl := slNew(c, text, 40, false, false, false, fyne.TextStyle{})
	// The four-line block must fit 40 px in total, so one line fits ~10 px.
	got := fyne.MeasureText("one", lbl.GetFontSize(), fyne.TextStyle{}).Height
	if got > 11 || got < 8 {
		t.Errorf("4-line label at height 40: line height %.2f, want ~10 (font %.2f)", got, lbl.GetFontSize())
	}
	if sz := lbl.MinSize(); sz.Height != 40 {
		t.Errorf("MinSize height = %v, want 40", sz.Height)
	}
}

func TestSizableLabelEmptyTextGuard(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "", 30, false, false, false, fyne.TextStyle{})
	f := lbl.GetFontSize()
	if f != f || f > 1e6 || f <= 0 {
		t.Errorf("empty text: font size must stay finite and positive, got %v", f)
	}
	if sz := lbl.MinSize(); sz.Height != 30 {
		t.Errorf("empty text: MinSize height = %v, want 30", sz.Height)
	}
}

func TestSizableLabelNonPositiveHeightGuard(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "x", 0, false, false, false, fyne.TextStyle{})
	lbl.SetTextSize(-5)
	lbl.SetText("more text")
	lbl.SetStyle(fyne.TextStyle{Bold: true})
	f := lbl.GetFontSize()
	if f != f || f > 1e6 {
		t.Errorf("non-positive height: font size must stay finite, got %v", f)
	}
}

// --- compression ---

func TestSizableLabelTruncateBasics(t *testing.T) {
	_, c := slWindow(t)
	text := "some representative label text"
	lbl := slNew(c, text, 20, false, false, true, fyne.TextStyle{})

	if got := lbl.truncateText(text, lbl.MinSize().Width+500); got != text {
		t.Errorf("wide budget: got %q, want full text", got)
	}
	if got := lbl.truncateText(text, 0); got != "" {
		t.Errorf("zero width: got %q, want empty", got)
	}
	if got := lbl.truncateText(text, -10); got != "" {
		t.Errorf("negative width: got %q, want empty", got)
	}
	ellW := fyne.MeasureText("...", lbl.GetFontSize(), fyne.TextStyle{}).Width
	if got := lbl.truncateText(text, ellW); got != "" {
		t.Errorf("width == ellipsis: got %q, want empty", got)
	}
}

func TestSizableLabelTruncateRuneSafe(t *testing.T) {
	_, c := slWindow(t)
	text := "日本語テキストの切り詰めテストとε accents é"
	lbl := slNew(c, text, 20, false, false, true, fyne.TextStyle{})

	for w := float32(5); w < 200; w += 7 {
		got := lbl.truncateText(text, w)
		if !utf8.ValidString(got) {
			t.Fatalf("width %.0f: truncated output is invalid UTF-8: %q", w, got)
		}
		if got != "" && got != text && !strings.HasSuffix(got, "...") {
			t.Errorf("width %.0f: partial result %q lacks ellipsis", w, got)
		}
		if got != "" && got != text {
			if fw := fyne.MeasureText(got, lbl.GetFontSize(), fyne.TextStyle{}).Width; fw > w+1 {
				t.Errorf("width %.0f: output %q measures %.2f, over budget", w, got, fw)
			}
		}
	}
}

func TestSizableLabelLayoutTruncates(t *testing.T) {
	w, c := slWindow(t)
	lbl := slNew(c, "a very long status bar label that cannot fit anywhere", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(60, 40))

	if !strings.HasSuffix(lbl.mText.Text, "...") {
		t.Errorf("narrow window: displayed text %q was not truncated", lbl.mText.Text)
	}
	if lbl.GetText() == lbl.mText.Text {
		t.Error("GetText must return the full text, not the truncated display text")
	}
}

// --- setters ---

func TestSizableLabelSetTextRefitsFont(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "hi", 40, false, false, false, fyne.TextStyle{})

	// Single-line fitting is content-insensitive, so the multi-line case is
	// where a font that was never refit breaks the height contract: after
	// switching to 4 lines, one line must come down to ~10 px.
	const fourLines = "line one\nline two\nline three\nline four"
	lbl.SetText(fourLines)
	if lbl.GetText() != fourLines {
		t.Fatalf("GetText = %q, want the replacement", lbl.GetText())
	}
	got := fyne.MeasureText("line one", lbl.GetFontSize(), fyne.TextStyle{}).Height
	if got > 11 || got < 8 {
		t.Errorf("after SetText to 4 lines at height 40: line height %.2f, want ~10 (font %.2f)", got, lbl.GetFontSize())
	}
}

func TestSizableLabelPaddedSetterKeepsConstructorFit(t *testing.T) {
	_, c := slWindow(t)
	text := "padded label text"
	lbl := slNew(c, text, 40, true, false, false, fyne.TextStyle{})
	constructorFont := lbl.GetFontSize()

	lbl.SetTextSize(40)
	if lbl.GetFontSize() != constructorFont {
		t.Errorf("SetTextSize(same height) drifted the font: %v -> %v", constructorFont, lbl.GetFontSize())
	}
	lbl.SetStyle(fyne.TextStyle{Bold: true})
	lbl.SetStyle(fyne.TextStyle{})
	if lbl.GetFontSize() != constructorFont {
		t.Errorf("SetStyle round-trip drifted the font: %v -> %v", constructorFont, lbl.GetFontSize())
	}
}

func TestSizableLabelStyleRoundTrip(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "style", 24, false, false, false, fyne.TextStyle{})
	// test-theme limitation: only exact style keys (plain/bold/italic/bold+italic)
	// resolve a face; underline/monospace combos panic in the test driver.
	style := fyne.TextStyle{Bold: true, Italic: true}
	lbl.SetStyle(style)
	if lbl.GetStyle() != style {
		t.Errorf("GetStyle = %+v, want %+v", lbl.GetStyle(), style)
	}
	if lbl.mText.TextStyle != style {
		t.Errorf("displayed text style %+v not synced after SetStyle", lbl.mText.TextStyle)
	}
}

// --- pinned sizing/background behavior ---

func TestSizableLabelMinSizeContract(t *testing.T) {
	_, c := slWindow(t)
	text := "sized"
	pad := theme.Padding()

	unpadded := slNew(c, text, 30, false, false, false, fyne.TextStyle{})
	sz := unpadded.MinSize()
	if sz.Height != 30 {
		t.Errorf("unpadded height = %v, want 30", sz.Height)
	}
	wantW := fyne.MeasureText(text, unpadded.GetFontSize(), fyne.TextStyle{}).Width + 2*pad
	if d := sz.Width - wantW; d > 0.01 || d < -0.01 {
		t.Errorf("unpadded width = %v, want measured + 2*padding (%v)", sz.Width, wantW)
	}

	padded := slNew(c, text, 30, true, false, false, fyne.TextStyle{})
	wantPW := fyne.MeasureText(text, padded.GetFontSize(), fyne.TextStyle{}).Width + 4*pad
	if sz := padded.MinSize(); sz.Width != wantPW {
		t.Errorf("padded width = %v, want measured + 4*padding (%v) — pins current behavior", sz.Width, wantPW)
	}

	compressible := slNew(c, text, 30, false, false, true, fyne.TextStyle{})
	if sz := compressible.MinSize(); sz.Width != minCompressedWidth || sz.Height != 30 {
		t.Errorf("compressed MinSize = %v, want (%v, 30)", sz, minCompressedWidth)
	}
}

func TestSizableLabelBackgroundVisibility(t *testing.T) {
	_, c := slWindow(t)
	clear := slNew(c, "bg", 20, false, false, false, fyne.TextStyle{})
	if clear.mBackground.Visible() {
		t.Error("color.Transparent background must be hidden")
	}

	solid := NewSizableLabel("bg", 20, false, false, theme.Color(theme.ColorNameForeground),
		color.NRGBA{R: 10, G: 20, B: 30, A: 255}, false, fyne.TextStyle{}, c)
	if !solid.mBackground.Visible() {
		t.Error("opaque background must be visible")
	}
	solid.mBackgroundColor = color.Transparent
	solid.Refresh()
	if solid.mBackground.Visible() {
		t.Error("background still visible after switching to transparent")
	}
}

func TestSizableLabelAlignment(t *testing.T) {
	_, c := slWindow(t)
	centered := slNew(c, "x", 20, false, true, false, fyne.TextStyle{})
	leading := slNew(c, "x", 20, false, false, false, fyne.TextStyle{})
	if centered.mText.Alignment != fyne.TextAlignCenter {
		t.Error("alignCenter=true must center the text")
	}
	if leading.mText.Alignment != fyne.TextAlignLeading {
		t.Error("alignCenter=false must left-align the text")
	}
}

// --- hover popup via the shared tooltipScheduler ---

func TestSizableLabelHoverShowsCurrentText(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "initial text that will never fit this tiny window", 20,
		false, false, true, fyne.TextStyle{Bold: true})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(60, 40))

	const replacement = "replacement text that also never fits"
	lbl.SetText(replacement)

	probe := slProbe(t, lbl)
	test.MoveMouse(c, fyne.NewPos(10, 10))
	slWaitShown(t, c, lbl, probe, "hovered truncated label but popup never showed")
	if lbl.mPupLbl.GetText() != replacement {
		t.Errorf("popup shows stale text %q, want %q", lbl.mPupLbl.GetText(), replacement)
	}
	if lbl.mPupLbl.GetStyle() != (fyne.TextStyle{Bold: true}) {
		t.Errorf("popup style %+v does not match label style bold", lbl.mPupLbl.GetStyle())
	}
}

func TestSizableLabelCollapsedTextStillTooltips(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "text collapsed to nothing at this width", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	// 16 px leaves the label an 8 px content area (test windows inset content
	// by theme padding): narrower than the ellipsis, so display collapses to
	// empty. A smaller window would give the label a negative size, outside
	// the hoverable area entirely.
	w.Resize(fyne.NewSize(16, 40))
	if lbl.mText.Text != "" {
		t.Fatalf("setup: expected full collapse, got %q", lbl.mText.Text)
	}

	probe := slProbe(t, lbl)
	test.MoveMouse(c, fyne.NewPos(6, 20))
	slWaitShown(t, c, lbl, probe, "fully collapsed label showed no popup (the case where nothing is readable)")
}

func TestSizableLabelNoPopupWhenFullTextVisible(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "short", 20, false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(400, 40))

	test.MoveMouse(c, fyne.NewPos(50, 20))
	time.Sleep(200 * time.Millisecond)
	if slPopupShown(c, lbl) {
		t.Error("uncompressed full text must not trigger the tooltip popup")
	}
}

func TestSizableLabelMouseOutHidesPopup(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "a truncated label long enough to need a popup", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(50, 40))

	probe := slProbe(t, lbl)
	test.MoveMouse(c, fyne.NewPos(10, 10))
	slWaitShown(t, c, lbl, probe, "popup never showed on hover")
	// A MouseMoved over the label while the popup is shown must not re-arm
	// (it would restart the dwell and re-show after MouseOut). Called
	// directly: with the popup taller than this tiny label, any pointer point
	// inside the label is underneath the popup overlay, where the driver
	// would legitimately report the label as no longer hovered.
	lbl.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(12, 12)}})
	if !slPopupShown(c, lbl) {
		t.Error("MouseMoved while shown dismissed the popup")
	}
	probe2 := make(chan struct{}, 1)
	lbl.tooltipProbe.Store(&probe2)
	test.MoveMouse(c, fyne.NewPos(300, 300))
	if slPopupShown(c, lbl) {
		t.Error("popup still on the overlay stack after the pointer left the label")
	}
	select {
	case <-probe2:
		t.Fatal("popup re-shown after mouse-out")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestSizableLabelDisposeCancelsArmedTooltip(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 200*time.Millisecond)

	lbl := slNew(c, "a truncated label whose armed countdown gets disposed", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(50, 40))

	test.MoveMouse(c, fyne.NewPos(10, 10)) // arms the countdown
	lbl.Dispose()
	p02WaitSchedulerIdle(t)

	if slPopupShown(c, lbl) {
		t.Error("popup shown after Dispose")
	}
	lbl.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5)}})
	time.Sleep(400 * time.Millisecond)
	if lbl.mPopUp != nil && slPopupShown(c, lbl) {
		t.Error("disposed label armed a new countdown/popup")
	}
}

func TestSizableLabelDisposeIsIdempotentConcurrent(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "dispose", 20, false, false, true, fyne.TextStyle{})

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lbl.Dispose()
		}()
	}
	wg.Wait()
	lbl.Dispose()
}

func TestSizableLabelDisposeReleasesOwnedPopupLabel(t *testing.T) {
	w, c := slWindow(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "a long label whose popup content label must be disposed too", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(50, 40))

	probe := slProbe(t, lbl)
	test.MoveMouse(c, fyne.NewPos(10, 10))
	slWaitShown(t, c, lbl, probe, "popup never showed")

	lbl.Dispose()
	if !lbl.mPupLbl.disposed.Load() {
		t.Error("Dispose did not release the owned popup content label")
	}
}

// --- owner conformance: bound widgets must keep the label's fullText
// (the renderer's source of truth) in sync; direct mText.Text writes are
// reverted by the next layout pass since the Refresh-chain restructure. ---

func TestFlexButtonRefresherUpdatesPopupText(t *testing.T) {
	_, c := slWindow(t)
	item := NewActionItem("Original", "first description", true, false, []fyne.Resource{},
		false, false, false, 0, func(int) {}, nil)
	btn := NewFlexButtonFromActionItem(item, false, false, false, false, 60, 20, c, nil)
	if btn.mPupLbl == nil {
		t.Fatal("setup: bound FlexButton has no popup label")
	}

	item.SetDescription("SECOND description")
	if got := btn.mPupLbl.GetText(); got != "SECOND description" {
		t.Fatalf("popup fullText after SetDescription = %q, want the new description", got)
	}

	item.SetDescription("")
	item.SetName("Renamed")
	if got := btn.mPupLbl.GetText(); got != "Renamed" {
		t.Fatalf("popup fullText after name-only rename = %q, want the name fallback", got)
	}
}

func TestMiniWidgetRefresherUpdatesHeader(t *testing.T) {
	_, c := slWindow(t)
	item := NewActionItem("Original", "d", false, false, []fyne.Resource{},
		false, false, false, 0, nil, nil)
	mw := NewMiniWidgetFromActionItem2("Original", false, 30, false,
		false, nil, false, nil, false, nil, nil, false, nil, item, c)

	item.SetName("Renamed Title")
	if got := mw.headerLabel.GetText(); got != "Renamed Title" {
		t.Fatalf("header fullText after SetName = %q, want the new name", got)
	}
}

func TestSizableLabelSetTooltipIsNoOp(t *testing.T) {
	_, _ = slWindow(t)
	lbl := NewSizableLabel("tooltip", 20, false, false,
		theme.Color(theme.ColorNameForeground), color.Transparent, false, fyne.TextStyle{}, nil)
	lbl.SetTooltip("ignored") //nolint:staticcheck // pinning the deprecated no-op
	if lbl.GetText() != "tooltip" || lbl.mPopUp != nil {
		t.Error("deprecated SetTooltip must stay a no-op")
	}
}

func TestSizableLabelCompressWithoutCanvasStillDisplays(t *testing.T) {
	_, _ = slWindow(t)
	lbl := NewSizableLabel("no canvas for the tooltip", 20, false, false,
		theme.Color(theme.ColorNameForeground), color.Transparent, true, fyne.TextStyle{}, nil)
	lbl.SetText("updated")
	if lbl.GetText() != "updated" || lbl.mPopUp != nil {
		t.Error("nil-canvas compressible label must work without tooltip infrastructure")
	}
}

// --- theme-oriented mode (SetThemeOriented) ---

// slThemeTest creates an app whose theme is restored after the test.
func slThemeTest(t *testing.T) (fyne.App, fyne.Window, fyne.Canvas) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := test.NewWindow(nil)
	origTheme := a.Settings().Theme()
	t.Cleanup(func() { a.Settings().SetTheme(origTheme) })
	return a, w, w.Canvas()
}

func slThemeColor(name fyne.ThemeColorName) color.Color {
	return theme.Current().Color(name, fyne.CurrentApp().Settings().ThemeVariant())
}

func TestSizableLabelDefaultStaysCapturedOnThemeChange(t *testing.T) {
	a, w, c := slThemeTest(t)
	fg := color.NRGBA{R: 200, G: 0, B: 0, A: 255}
	bg := color.NRGBA{R: 0, G: 0, B: 200, A: 255}
	lbl := NewSizableLabel("captured", 20, false, false, fg, bg, false, fyne.TextStyle{}, c)
	w.SetContent(lbl)

	a.Settings().SetTheme(theme.DarkTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	lbl.Refresh()

	if lbl.mTextColor != fg || lbl.mBackgroundColor != bg {
		t.Errorf("default mode recolored on theme change: %v / %v", lbl.mTextColor, lbl.mBackgroundColor)
	}
	if lbl.mText.Color != fg {
		t.Error("default mode must keep painting the captured color")
	}
}

func TestSizableLabelThemeOrientedFollowsAndRefits(t *testing.T) {
	a, w, c := slThemeTest(t)
	a.Settings().SetTheme(theme.LightTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	lbl := NewSizableLabel("oriented refit 0123", 30, false, false,
		color.NRGBA{R: 200, G: 0, B: 0, A: 255},
		color.NRGBA{R: 0, G: 0, B: 200, A: 255}, false, fyne.TextStyle{}, c)
	w.SetContent(lbl)
	lbl.SetThemeOriented(true)

	if !lbl.ThemeOriented() {
		t.Error("ThemeOriented getter must reflect the flag")
	}
	wantFG, wantBG := slThemeColor(theme.ColorNameForeground), slThemeColor(theme.ColorNameBackground)
	if lbl.mTextColor != wantFG || lbl.mBackgroundColor != wantBG {
		t.Errorf("enabling did not snap to the current theme: got %v/%v want %v/%v",
			lbl.mTextColor, lbl.mBackgroundColor, wantFG, wantBG)
	}
	if lbl.mText.Color != wantFG {
		t.Error("paint state not synced to the live foreground")
	}

	a.Settings().SetTheme(theme.DarkTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	lbl.Refresh()
	if lbl.mTextColor != slThemeColor(theme.ColorNameForeground) ||
		lbl.mBackgroundColor != slThemeColor(theme.ColorNameBackground) {
		t.Error("theme change did not recolor an oriented label")
	}

	// The font must still fit the configured height under the new theme.
	got := fyne.MeasureText("oriented refit 0123", lbl.GetFontSize(), fyne.TextStyle{}).Height
	if got > 30 || got < 28 {
		t.Errorf("after theme switch: line height %.2f not within [28, 30] (font %.2f)", got, lbl.GetFontSize())
	}

	lbl.SetThemeOriented(false)
	capturedFG := lbl.mTextColor
	a.Settings().SetTheme(theme.LightTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	lbl.Refresh()
	if lbl.mTextColor != capturedFG {
		t.Error("toggle-off must freeze the applied colors, not resume capture-or-re-read")
	}
}

func TestSizableLabelThemeOrientedKeepsTransparentBackground(t *testing.T) {
	a, w, c := slThemeTest(t)
	lbl := slNew(c, "no bg", 20, false, false, false, fyne.TextStyle{})
	w.SetContent(lbl)
	lbl.SetThemeOriented(true)

	a.Settings().SetTheme(theme.DarkTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	lbl.Refresh()

	if lbl.mBackgroundColor != color.Transparent || lbl.mBackground.Visible() {
		t.Error("the color.Transparent sentinel must survive oriented mode")
	}
	if lbl.mTextColor != slThemeColor(theme.ColorNameForeground) {
		t.Error("transparent-background label must still follow the theme foreground")
	}
}

func TestSizableLabelOrientedPopupInheritsColorModel(t *testing.T) {
	_, w, c := slThemeTest(t)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := slNew(c, "a truncated oriented label needing a full-text popup", 20,
		false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(50, 40))
	lbl.SetThemeOriented(true)

	probe := slProbe(t, lbl)
	test.MoveMouse(c, fyne.NewPos(10, 10))
	slWaitShown(t, c, lbl, probe, "popup never showed")
	if !lbl.mPupLbl.ThemeOriented() {
		t.Error("owned popup label did not inherit the owner's theme orientation")
	}
}

// --- performance guards: truncation memo must never go stale ---

func TestSizableLabelTruncationMemoConsistency(t *testing.T) {
	_, c := slWindow(t)
	lbl := slNew(c, "a first long label text that will not fit", 20, false, false, true, fyne.TextStyle{})

	const width = float32(120)
	first := lbl.displayText(width)
	if !strings.HasSuffix(first, "...") {
		t.Fatalf("setup: text at %.0f px should truncate, got %q", width, first)
	}
	if again := lbl.displayText(width); again != first {
		t.Fatal("memoized displayText returned different results for identical inputs")
	}
	if !lbl.truncCache.valid || lbl.truncCache.text != lbl.fullText || lbl.truncCache.width != width {
		t.Fatal("displayText did not populate the memo")
	}

	// Every input of the memo key must invalidate it: a stale hit would
	// show the previous truncation forever. truncateText ignores the memo,
	// so it is the fresh-computation oracle here.
	lbl.SetText("a SECOND long label text that will not fit here at all") // same line count: no refit
	if got := lbl.displayText(width); got != lbl.truncateText(lbl.fullText, width) {
		t.Errorf("stale memo after SetText: %q", got)
	}

	lbl.SetStyle(fyne.TextStyle{Bold: true})
	if got := lbl.displayText(width); got != lbl.truncateText(lbl.fullText, width) {
		t.Errorf("stale memo after SetStyle: %q", got)
	}

	lbl.SetTextSize(36)
	if got := lbl.displayText(width); got != lbl.truncateText(lbl.fullText, width) {
		t.Errorf("stale memo after SetTextSize: %q", got)
	}

	if got := lbl.displayText(width + 40); got != lbl.truncateText(lbl.fullText, width+40) {
		t.Errorf("stale memo after width change: %q", got)
	}

	lbl.SetText("")
	if lbl.truncCache.valid {
		t.Error("empty text must release the memo entry (superseded text stays pinned otherwise)")
	}
}

// A theme change re-runs Layout at the same size with new font metrics: the
// memo key must carry the theme identity so the truncation recomputes. The
// theme apply path may itself refresh the tree (re-keying the memo before
// this test looks at it); both the applied-refresh and a lazy recomputed hit
// must end with the CURRENT theme's truncation.
func TestSizableLabelTruncationMemoInvalidatedByTheme(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := test.NewWindow(nil)
	origTheme := a.Settings().Theme()
	lbl := slNew(w.Canvas(), "a first long label text that will not fit", 20, false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(120, 40))

	const width = float32(120)
	lbl.displayText(width)
	if !lbl.truncCache.valid || lbl.truncCache.theme != theme.Current() {
		t.Fatal("setup: layout must populate the memo with the current theme")
	}

	a.Settings().SetTheme(theme.LightTheme()) //nolint:staticcheck // test deliberately forces a comparable classic-variant theme
	t.Cleanup(func() { a.Settings().SetTheme(origTheme) })
	if theme.Current() == origTheme {
		t.Fatal("setup: SetTheme did not change theme.Current()")
	}

	if lbl.truncCache.theme != theme.Current() {
		t.Error("memo kept the pre-change theme identity — stale truncation")
	}
	if got := lbl.displayText(width); got != lbl.truncateText(lbl.fullText, width) {
		t.Errorf("stale memo across theme change: %q", got)
	}
	if again := lbl.displayText(width); again != lbl.truncCache.out {
		t.Error("memo must hit again after the theme recompute")
	}
}

func TestSizableLabelRefreshAndResizeKeepDisplayInSync(t *testing.T) {
	w, c := slWindow(t)
	lbl := slNew(c, "status text long enough to need truncation", 20, false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(60, 40))
	if !strings.HasSuffix(lbl.mText.Text, "...") {
		t.Fatalf("narrow resize: displayed text %q not truncated", lbl.mText.Text)
	}

	// Repetitive Refreshes (ribbon publish pattern) must neither corrupt
	// nor stale the gated repaint path.
	lbl.Refresh()
	lbl.Refresh()
	lbl.Refresh()
	if !strings.HasSuffix(lbl.mText.Text, "...") || lbl.mText.Text != lbl.displayText(lbl.Size().Width) {
		t.Errorf("repeated Refresh corrupted/truncated display: %q", lbl.mText.Text)
	}

	lbl.SetText("tiny")
	if lbl.mText.Text != "tiny" {
		t.Errorf("SetText through the gated path: displayed %q, want %q", lbl.mText.Text, "tiny")
	}

	lbl.SetTextSize(30)
	if lbl.mText.Text != "tiny" {
		t.Errorf("SetTextSize corrupted display: %q", lbl.mText.Text)
	}
}

func TestSizableLabelBackgroundStateAfterGatedRefresh(t *testing.T) {
	_, c := slWindow(t)
	lbl := NewSizableLabel("bg", 20, false, false, theme.Color(theme.ColorNameForeground),
		color.NRGBA{R: 1, G: 2, B: 3, A: 255}, false, fyne.TextStyle{}, c)
	if !lbl.mBackground.Visible() {
		t.Fatal("opaque background must start visible")
	}
	lbl.Refresh()
	if !lbl.mBackground.Visible() || lbl.mBackground.FillColor != lbl.mBackgroundColor {
		t.Error("inert Refresh changed background state")
	}
	lbl.mBackgroundColor = color.Transparent
	lbl.Refresh()
	if lbl.mBackground.Visible() {
		t.Error("background still visible after switch to transparent")
	}
	lbl.mBackgroundColor = color.NRGBA{R: 9, G: 9, B: 9, A: 255}
	lbl.Refresh()
	if !lbl.mBackground.Visible() || lbl.mBackground.FillColor != lbl.mBackgroundColor {
		t.Error("background did not return with the new color")
	}
}

// A show in flight while Dispose runs must not leave an un-hidden popup:
// the build path re-checks disposal under the popup lock, so after Dispose
// no show can (re)create the popup at all.
func TestSizableLabelShowAfterDisposeCannotRebuildPopup(t *testing.T) {
	w, c := slWindow(t)
	lbl := slNew(c, "text truncated here for the dispose race test", 20, false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(50, 40))

	lbl.Dispose()
	lbl.showTooltip(fyne.NewPos(5, 5))

	if lbl.mPopUp != nil {
		t.Error("showTooltip after Dispose built the popup the owner already released")
	}
	if slPopupShown(c, lbl) {
		t.Error("showTooltip after Dispose left a popup on the overlay stack")
	}
}

// --- performance benchmarks (truncation path) ---

func slBenchLabel(b *testing.B) (fyne.Window, *SizableLabel) {
	a := test.NewApp()
	b.Cleanup(a.Quit)
	w := test.NewWindow(nil)
	lbl := slNew(w.Canvas(),
		"a label long enough that most realistic widths truncate this text",
		20, false, false, true, fyne.TextStyle{})
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(120, 40))
	return w, lbl
}

// memo-hit micro path: repeated displayText at an unchanged width — the cost
// of one steady layout pass's truncation step, not the whole pass (see the
// Refresh benchmark for the end-to-end steady cost).
func BenchmarkSizableLabelDisplayTextSteady(b *testing.B) {
	_, lbl := slBenchLabel(b)
	lbl.displayText(120) // fill memo + warm the driver's text cache
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if lbl.displayText(120) == "" {
			b.Fatal("unexpected empty display")
		}
	}
}

// churn: every call gets a fresh width, defeating any memo — the raw
// truncation cost.
func BenchmarkSizableLabelDisplayTextChurn(b *testing.B) {
	_, lbl := slBenchLabel(b)
	lbl.displayText(120) // warm the driver's text cache
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if lbl.displayText(float32(119+(i%13))) == "" {
			b.Fatal("unexpected empty display")
		}
	}
}

// end-to-end steady Refresh (the ribbon-publish pattern): must stay inert —
// memo hit plus gated repaints.
func BenchmarkSizableLabelRefreshSteady(b *testing.B) {
	_, lbl := slBenchLabel(b)
	lbl.Refresh() // warm memo + first-sync repaint state
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lbl.Refresh()
	}
}

// refit path: the iterative font fit run by SetTextSize/SetStyle.
func BenchmarkSizableLabelRefit(b *testing.B) {
	_, lbl := slBenchLabel(b)
	lbl.refit() // warm the driver's text cache
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lbl.refit()
	}
}
