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
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// MiniWidget revision suite (2026-12-21 session, backlog IN PROGRESS F1-F7):
// red regression tests for SetContent repaint/minimize (F3), disabled-state
// propagation to the header buttons (F4), the inverted OnMinimize argument
// (F5), the nil-tail inert-contract parity (F7), plus behavior-equivalence
// pins the repaint gating (F1/F2) must not break. Repaint/canvas-dirty effects
// are NOT assertion-observable under the on-demand-paint test driver
// (AGENTS.md repaint discipline) — the gating is covered by state pins + the
// steady benchmarks here and by WASM verification.

func mwHarness(t *testing.T) (fyne.Canvas, *ActionItem) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	item := NewActionItem("Panel", "d", false, false, []fyne.Resource{theme.InfoIcon()},
		false, false, false, 0, nil, nil)
	return win.Canvas(), item
}

// mwFull builds a bound MiniWidget with ALL header buttons shown.
func mwFull(t *testing.T, item *ActionItem, c fyne.Canvas, content fyne.CanvasObject) *MiniWidget {
	t.Helper()
	mw := NewMiniWidget("Panel", true, 24, content, false,
		true, nil, true, nil, true, nil, nil, true, nil, item, c)
	t.Cleanup(mw.Dispose)
	return mw
}

// --- behavior-equivalence pins (green before AND after the F1/F2 gating) ---

func TestMiniWidgetPublishAppliesAllStates(t *testing.T) {
	c, item := mwHarness(t)
	content := canvas.NewRectangle(color.Transparent)
	mw := mwFull(t, item, c, content)

	item.SetName("Renamed panel")
	if got := mw.headerLabel.GetText(); got != "Renamed panel" {
		t.Errorf("header = %q, want %q", got, "Renamed panel")
	}

	item.Minimize(true)
	if !mw.IsMinimized() {
		t.Error("refresher Minimize(true) did not minimize")
	}
	if content.Visible() {
		t.Error("content must be hidden while minimized")
	}
	if mw.separator.Visible() {
		t.Error("separator must be hidden while minimized")
	}
	if mw.minimizeBtn.mState != 1 {
		t.Errorf("minimize button state = %d, want 1 (restore icon)", mw.minimizeBtn.mState)
	}

	item.Minimize(false)
	if mw.IsMinimized() {
		t.Error("refresher Minimize(false) did not restore")
	}
	if !content.Visible() {
		t.Error("content must be visible after restore")
	}
	if !mw.separator.Visible() {
		t.Error("separator must be visible after restore")
	}
	if mw.minimizeBtn.mState != 0 {
		t.Errorf("minimize button state = %d, want 0 (minimize icon)", mw.minimizeBtn.mState)
	}

	item.Disable(true)
	if !mw.Disabled() {
		t.Error("refresher Disable(true) did not disable")
	}
	item.Disable(false)
	if mw.Disabled() {
		t.Error("refresher Disable(false) did not enable")
	}

	item.Hide(true)
	if mw.Visible() {
		t.Error("refresher Hide(true) did not hide")
	}
	item.Hide(false)
	if !mw.Visible() {
		t.Error("refresher Hide(false) did not show")
	}
}

func TestMiniWidgetNoOpPublishKeepsVisualState(t *testing.T) {
	c, item := mwHarness(t)
	content := canvas.NewRectangle(color.Transparent)
	mw := mwFull(t, item, c, content)

	for i := 0; i < 5; i++ {
		item.SetName("Panel")
	}

	if got := mw.headerLabel.GetText(); got != "Panel" {
		t.Errorf("header = %q, want unchanged", got)
	}
	if !content.Visible() || !mw.separator.Visible() {
		t.Error("no-op publish changed content/separator visibility")
	}
	if mw.minimizeBtn.mState != 0 {
		t.Errorf("no-op publish changed minimize state: %d", mw.minimizeBtn.mState)
	}
	if !colorsEqual(mw.mBackground.FillColor, theme.Color(theme.ColorNameBackground)) {
		t.Error("background fill drifted on no-op publish")
	}
	if !colorsEqual(mw.headerLabel.mTextColor, theme.Color(theme.ColorNameForeground)) {
		t.Error("header foreground drifted on no-op publish")
	}
}

func TestMiniWidgetDisposedPublishInert(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	mw.Dispose()
	item.SetName("after dispose")
	if got := mw.headerLabel.GetText(); got != "Panel" {
		t.Errorf("disposed MiniWidget applied a publish: header = %q", got)
	}
	if mw.IsListening() {
		t.Error("Dispose must stop listening")
	}
	mw.Dispose() // idempotent
}

// mwTestTheme overrides a subset of theme colors over the test theme. It
// must stay COMPARABLE (interface fields only): SizableLabel's displayText
// memo compares theme.Current() with ==.
type mwTestTheme struct {
	fyne.Theme
	fg, bg, border, shadow color.Color
}

func (t mwTestTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameForeground:
		if t.fg != nil {
			return t.fg
		}
	case theme.ColorNameBackground:
		if t.bg != nil {
			return t.bg
		}
	case theme.ColorNameInputBorder:
		if t.border != nil {
			return t.border
		}
	case theme.ColorNameShadow:
		if t.shadow != nil {
			return t.shadow
		}
	}
	return t.Theme.Color(n, v)
}

func TestMiniWidgetThemeSwitchRecolors(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := test.NewWindow(nil)
	origTheme := a.Settings().Theme()
	t.Cleanup(func() { a.Settings().SetTheme(origTheme) })

	mw := NewMiniWidget("Panel", true, 24, canvas.NewRectangle(color.Transparent), true,
		true, nil, true, nil, false, nil, nil, false, nil, nil, win.Canvas())
	t.Cleanup(mw.Dispose)

	fg := &color.NRGBA{R: 10, G: 200, B: 30, A: 255}
	bg := &color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	border := &color.NRGBA{R: 40, G: 50, B: 60, A: 255}
	shadow := &color.NRGBA{R: 70, G: 80, B: 90, A: 255}
	a.Settings().SetTheme(mwTestTheme{Theme: test.NewTheme(), fg: fg, bg: bg, border: border, shadow: shadow})
	mw.Refresh() // the documented live-follow path (Fyne's theme apply walks widgets the same way)

	if !colorsEqual(mw.mBackground.FillColor, bg) {
		t.Errorf("background fill = %v, want the new theme background %v", mw.mBackground.FillColor, bg)
	}
	if !colorsEqual(mw.mBackground.StrokeColor, border) {
		t.Errorf("background stroke = %v, want the new theme border %v", mw.mBackground.StrokeColor, border)
	}
	if mw.mShadow == nil || !colorsEqual(mw.mShadow.FillColor, shadow) {
		t.Error("shadow rectangle did not follow the theme switch")
	}
	if !colorsEqual(mw.headerLabel.mTextColor, fg) {
		t.Errorf("header foreground = %v, want the new theme fg %v", mw.headerLabel.mTextColor, fg)
	}
}

// --- red regression tests ---

// F5: OnMinimize must receive the NEW minimized state, not the clicked
// button state (state==1 means "was minimized", so `OnMinimize(state == 1)`
// delivered true on restore and false on minimize).
func TestMiniWidgetOnMinimizeCallbackGetsNewState(t *testing.T) {
	c, _ := mwHarness(t)
	var cbArg []bool
	item := NewActionItem("Panel", "d", false, false, []fyne.Resource{theme.InfoIcon()},
		false, false, false, 0, nil, nil)
	mw := NewMiniWidget("Panel", true, 24, canvas.NewRectangle(color.Transparent), false,
		true, func(minimized bool) { cbArg = append(cbArg, minimized) },
		false, nil, false, nil, nil, false, nil, item, c)
	t.Cleanup(mw.Dispose)

	mw.minimizeBtn.OnTapped(0) // minimize
	mw.minimizeBtn.OnTapped(1) // restore

	if len(cbArg) != 2 {
		t.Fatalf("OnMinimize fired %d times, want 2", len(cbArg))
	}
	if !cbArg[0] {
		t.Errorf("OnMinimize after minimize = %v, want true (new minimized state)", cbArg[0])
	}
	if cbArg[1] {
		t.Errorf("OnMinimize after restore = %v, want false (new minimized state)", cbArg[1])
	}
	if item.IsMinimized() {
		t.Error("item must end un-minimized")
	}
}

// F4: a disabled MiniWidget had no disabled visuals and its header buttons
// stayed fully interactive (Fyne does not block child hit-testing), so e.g.
// the close button still hid the bound item.
func TestMiniWidgetDisabledPropagatesToHeaderButtons(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	buttons := []*FlexButton{mw.minimizeBtn, mw.closeBtn, mw.moveUpBtn, mw.moveDownBtn, mw.mMoreButton}

	item.Disable(true)
	for i, b := range buttons {
		if !b.Disabled() {
			t.Errorf("header button %d still enabled while the MiniWidget is disabled", i)
		}
	}

	// The disabled close button must not fire through to the refresher.
	mw.closeBtn.Tapped(&fyne.PointEvent{})
	if item.IsHidden() {
		t.Error("close button fired on a disabled MiniWidget")
	}

	item.Disable(false)
	for i, b := range buttons {
		if b.Disabled() {
			t.Errorf("header button %d still disabled after re-enable", i)
		}
	}
	mw.closeBtn.Tapped(&fyne.PointEvent{})
	if !item.IsHidden() {
		t.Error("close button must fire again after re-enable")
	}
}

func TestMiniWidgetInitialDisabledPropagatesAtConstruction(t *testing.T) {
	c, _ := mwHarness(t)
	item := NewActionItem("Panel", "d", false, false, []fyne.Resource{theme.InfoIcon()},
		true, false, false, 0, nil, nil) // disabled from birth
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	if !mw.Disabled() {
		t.Fatal("constructor sync must apply the initial disabled state")
	}
	if !mw.closeBtn.Disabled() || !mw.minimizeBtn.Disabled() {
		t.Error("header buttons must start disabled with the bound item")
	}
}

// F3: SetContent only re-lays-out the stack container in place (fyne
// container.go: Add/RemoveAll call c.layout(), nothing repaints or reflows),
// so replaced content could stay unpainted and a SetContent while minimized
// left the NEW content visible.
func TestMiniWidgetSetContentRespectsMinimizedState(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	item.Minimize(true)
	if !mw.IsMinimized() {
		t.Fatal("test setup: widget must be minimized")
	}

	replacement := canvas.NewRectangle(color.Transparent)
	mw.SetContent(replacement)

	if replacement.Visible() {
		t.Error("content installed while a MiniWidget is minimized must not be visible")
	}
	if len(mw.extContentContainer.Objects) != 1 || mw.extContentContainer.Objects[0] != fyne.CanvasObject(replacement) {
		t.Fatalf("extContentContainer must hold exactly the new content, got %v", mw.extContentContainer.Objects)
	}

	item.Minimize(false)
	if !replacement.Visible() {
		t.Error("restore must show the newly installed content")
	}
}

// F4-dim follow-up (desktop-report): while the veil is shown it must be the
// topmost object AND swallow pointer input itself — a disabled MiniWidget is
// inert to clicks/hovers/drags across the whole block. Position-based
// hit-testing is driver-internal (test driver can't dispatch by coordinates),
// so the contract is pinned structurally: interfaces + topmost slot + inert
// handlers. Real dispatch is desktop/WASM-verified (AGENTS interaction
// discipline: compile-time assertions are the convention).
func TestMiniWidgetDisabledVeilSwallowsInput(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	if _, ok := interface{}(mw.mDisabledVeil).(fyne.Tappable); !ok {
		t.Error("veil must implement fyne.Tappable to intercept taps")
	}
	if _, ok := interface{}(mw.mDisabledVeil).(fyne.SecondaryTappable); !ok {
		t.Error("veil must implement fyne.SecondaryTappable")
	}
	if _, ok := interface{}(mw.mDisabledVeil).(desktop.Mouseable); !ok {
		t.Error("veil must implement desktop.Mouseable (press/release interception)")
	}
	if _, ok := interface{}(mw.mDisabledVeil).(desktop.Hoverable); !ok {
		t.Error("veil must implement the FULL desktop.Hoverable (else never dispatched)")
	}
	if _, ok := interface{}(mw.mDisabledVeil).(fyne.Draggable); !ok {
		t.Error("veil must implement fyne.Draggable")
	}

	objs := mw.overlayContainer.Objects
	if len(objs) == 0 || objs[len(objs)-1] != fyne.CanvasObject(mw.mDisabledVeil) {
		t.Error("veil must be the TOPMOST child of the overlay stack (hit-test order)")
	}

	// Handlers must be inert no-ops (they swallow, never act).
	item.Disable(true)
	v := interface{}(mw.mDisabledVeil)
	v.(fyne.Tappable).Tapped(&fyne.PointEvent{})
	v.(fyne.SecondaryTappable).TappedSecondary(&fyne.PointEvent{})
	v.(desktop.Mouseable).MouseDown(&desktop.MouseEvent{})
	v.(desktop.Mouseable).MouseUp(&desktop.MouseEvent{})
	v.(desktop.Hoverable).MouseIn(&desktop.MouseEvent{})
	v.(desktop.Hoverable).MouseMoved(&desktop.MouseEvent{})
	v.(desktop.Hoverable).MouseOut()
	v.(fyne.Draggable).Dragged(&fyne.DragEvent{})
	v.(fyne.Draggable).DragEnd()
}

// F7: both constructors must end with the SAME inert contract when the
// refresher is nil (StopListening marks the widget dead to the sweep).
func TestMiniWidgetNilRefresherParity(t *testing.T) {
	c, _ := mwHarness(t)

	bound := NewMiniWidget("H", false, 20, nil, false,
		true, nil, true, nil, true, nil, nil, true, nil, nil, c)
	t.Cleanup(bound.Dispose)
	if bound.IsListening() {
		t.Error("NewMiniWidget(nil refresher) must StopListening")
	}

	unbound := NewMiniWidgetFromActionItem2("H", false, 20, false,
		true, nil, true, nil, true, nil, nil, true, nil, nil, c)
	t.Cleanup(unbound.Dispose)
	if unbound.IsListening() {
		t.Error("NewMiniWidgetFromActionItem2(nil item) must StopListening — same inert contract")
	}
}

// F6 white-box pin: NewDataReader coalesces bursts via applyPending (Swap
// before Do, cleared at the TOP of the closure). Under the test driver
// fyne.Do inlines, so the queue-side collapse is not observable here
// (AGENTS.md marshalling rule — WASM-verified); the flag contract is:
// pending set → reader short-circuits, inline apply → flag ends clear.
func TestMiniWidgetApplyCoalescingFlag(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	if mw.applyPending.Load() {
		t.Fatal("applyPending must be idle after construction")
	}

	mw.applyPending.Store(true)
	item.SetName("while pending")
	if got := mw.headerLabel.GetText(); got != "Panel" {
		t.Errorf("publish applied despite applyPending set: header = %q", got)
	}

	mw.applyPending.Store(false)
	item.SetName("after clear")
	if got := mw.headerLabel.GetText(); got != "after clear" {
		t.Errorf("publish not applied after the flag cleared: header = %q", got)
	}
	if mw.applyPending.Load() {
		t.Error("inline apply must leave applyPending clear (no stuck pending)")
	}
}

// F4-dim (owner-approved design): disabled dims the WHOLE widget through a
// translucent input-blocking veil rect (header + caller content uniformly —
// while shown it swallows pointer events, pinned by
// TestMiniWidgetDisabledVeilSwallowsInput) and swaps the header label to the
// theme
// disabled foreground. Restores fully on enable.
func TestMiniWidgetDisabledDimsWidget(t *testing.T) {
	c, item := mwHarness(t)
	mw := mwFull(t, item, c, canvas.NewRectangle(color.Transparent))

	if mw.mDisabledVeil.Visible() {
		t.Error("veil must be hidden while enabled")
	}
	fgEnabled := theme.Color(theme.ColorNameForeground)

	item.Disable(true)
	if !mw.mDisabledVeil.Visible() {
		t.Error("veil must be visible while disabled")
	}
	if !colorsEqual(mw.headerLabel.mTextColor, theme.Color(theme.ColorNameDisabled)) {
		t.Errorf("header fg = %v, want the disabled color", mw.headerLabel.mTextColor)
	}

	item.Disable(false)
	if mw.mDisabledVeil.Visible() {
		t.Error("veil must be hidden after re-enable")
	}
	if !colorsEqual(mw.headerLabel.mTextColor, fgEnabled) {
		t.Errorf("header fg = %v, want the restored foreground", mw.headerLabel.mTextColor)
	}
}

// Owner-side mw.Disable() (no refresher involved) must dim too — the veil +
// header + button sync runs through the gated Refresh that Disable() itself
// triggers.
func TestMiniWidgetDirectDisableDims(t *testing.T) {
	c, _ := mwHarness(t)
	mw := NewMiniWidget("Panel", true, 24, canvas.NewRectangle(color.Transparent), false,
		true, nil, true, nil, false, nil, nil, false, nil, nil, c)
	t.Cleanup(mw.Dispose)

	if mw.mDisabledVeil.Visible() {
		t.Fatal("veil must be hidden while enabled")
	}
	mw.Disable()
	if !mw.mDisabledVeil.Visible() {
		t.Error("direct Disable must show the veil")
	}
	if !mw.closeBtn.Disabled() {
		t.Error("direct Disable must propagate to the header buttons")
	}
	mw.Enable()
	if mw.mDisabledVeil.Visible() {
		t.Error("direct Enable must hide the veil")
	}
	if mw.closeBtn.Disabled() {
		t.Error("direct Enable must propagate to the header buttons")
	}
}

// --- benchmarks (backlog: BenchmarkPublishNoChange counterpart) ---

// BenchmarkMiniWidgetRefreshSteady measures the full-widget repaint path with
// no state change. The F1 gating must collapse this toward the FlexButton
// reference (149 ns/op, 0 allocs).
func BenchmarkMiniWidgetRefreshSteady(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	item := NewActionItem("Steady", "d", false, false, []fyne.Resource{theme.InfoIcon()},
		false, false, false, 0, nil, nil)
	mw := NewMiniWidget("Steady", true, 24, canvas.NewRectangle(color.Transparent), false,
		true, nil, true, nil, false, nil, nil, false, nil, item, win.Canvas())
	defer mw.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mw.Refresh()
	}
}

// BenchmarkMiniWidgetPublishNoChange measures a data publish that changes
// nothing (ActionItem setters always notify; the reader must be inert). The
// ~5 µs publisher-plumbing floor is shared with the FlexButton reference
// (5176 ns/op); the widget-side increment must vanish.
func BenchmarkMiniWidgetPublishNoChange(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()
	win := test.NewWindow(nil)
	win.Resize(fyne.NewSize(400, 400))
	item := NewActionItem("Steady", "d", false, false, []fyne.Resource{theme.InfoIcon()},
		false, false, false, 0, nil, nil)
	mw := NewMiniWidget("Steady", true, 24, canvas.NewRectangle(color.Transparent), false,
		true, nil, true, nil, false, nil, nil, false, nil, item, win.Canvas())
	defer mw.Dispose()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item.SetName("Steady")
	}
}
