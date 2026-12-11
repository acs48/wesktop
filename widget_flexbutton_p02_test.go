// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"runtime"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Acceptance tests for backlog item P0-2 (FlexButton tooltip goroutine leak,
// mRelPos data race, non-idempotent Dispose, ribbon rebuild leaks).
//
// Expected status on the UNFIXED tree (red = proves the test can see the bug):
//   - TestP02TooltipNoGoroutineLeak      FAIL (5 leaked goroutines)
//   - TestP02DisposeTwiceNoPanic         FAIL (close of closed channel)
//   - TestP02DisposeWithoutTooltip       FAIL (nil ticker deref)
//   - TestP02RibbonRebuildNoGrowth       FAIL (~5 goroutines per rebuild)
//   - TestP02TooltipShowsOnCompressed    shows the popup today (feature works
//     once a layout pass hides the label) but FAILS under -race: the tooltip
//     goroutine mutates PopUp/Visible state off the UI thread.
//   - TestP02MouseMovedRaceDuringTick    passes today; run under -race after
//     the fix. Note: because MouseMoved re-arms the timer, a tick only fires
//     after a pointer pause, and the runtime timer edges order pre-pause
//     writes before the tick read; the deterministic -race repro of the
//     :275/:545 pair needs a directly armed ticker (shown in the fix session)
//     and the fix must keep ALL tooltip state on the UI goroutine.
//
// The manual counterpart is example_flexbutton (served via "fyne serve" for
// WASM too): publish buttons visibly grow the goroutine counter, hover works
// but is powered by the racing per-button goroutine.

func p02Canvas(t *testing.T) fyne.Canvas {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return test.NewWindow(nil).Canvas()
}

func p02Button(t *testing.T, canvas fyne.Canvas, text string, compress bool) *FlexButton {
	t.Helper()
	btn := NewFlexButton(text, []fyne.Resource{theme.InfoIcon()}, false, compress,
		false, false, false, 60, 20, canvas, nil, nil, nil)
	if compress && text != "" {
		// Trigger a real layout pass so the GiveUpLast* layout hides the
		// text label — the production mechanism that arms the tooltip timer.
		btn.Resize(fyne.NewSize(btn.MinSize().Width, 50))
		if btn.mTextLabel.Visible() {
			t.Fatalf("harness error: label not hidden after compressing resize")
		}
	}
	return btn
}

func TestP02TooltipNoGoroutineLeak(t *testing.T) {
	canvas := p02Canvas(t)

	// Warm up lazily-started runtime goroutines and release the warm-up widget.
	warm := p02Button(t, canvas, "warm", false)
	warm.Dispose()
	runtime.GC()
	time.Sleep(50 * time.Millisecond)
	before := runtime.NumGoroutine()

	btns := make([]*FlexButton, 5)
	for i := range btns {
		btns[i] = p02Button(t, canvas, "Hover me", false)
	}
	time.Sleep(50 * time.Millisecond)
	delta := runtime.NumGoroutine() - before
	_ = btns

	if delta > 1 {
		t.Errorf("tooltip infrastructure leaked %d goroutines across 5 live buttons; want 0", delta)
	}
}

func TestP02DisposeTwiceNoPanic(t *testing.T) {
	btn := p02Button(t, p02Canvas(t), "Bye", false)
	btn.Dispose()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("second Dispose panicked: %v", r)
		}
	}()
	btn.Dispose()
}

func TestP02DisposeWithoutTooltip(t *testing.T) {
	// Empty text → no popup/ticker is ever created; Dispose must still be safe.
	btn := p02Button(t, p02Canvas(t), "", false)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Dispose panicked on a button without tooltip infra: %v", r)
		}
	}()
	btn.Dispose()
}

func TestP02TooltipShowsOnCompressed(t *testing.T) {
	btn := p02Button(t, p02Canvas(t), "Compressed label", true)

	btn.MouseMoved(&desktop.MouseEvent{})
	time.Sleep(2300 * time.Millisecond)

	if !btn.mPopUp.Visible() {
		t.Error("tooltip popup did not appear after a 2 s hover of a text-compressed button")
	}
}

func TestP02MouseMovedRaceDuringTick(t *testing.T) {
	btn := p02Button(t, p02Canvas(t), "Race guard", true)

	btn.MouseMoved(&desktop.MouseEvent{})
	deadline := time.Now().Add(2300 * time.Millisecond)
	for time.Now().Before(deadline) {
		btn.MouseMoved(&desktop.MouseEvent{})
		time.Sleep(200 * time.Microsecond)
	}
	btn.Dispose()
}

func TestP02RibbonRebuildNoGrowth(t *testing.T) {
	p02Canvas(t)
	win := test.NewWindow(nil)

	noop := func(int) {}
	lf := func(name string) *ActionItem {
		return NewActionItem(name, name+" description", false, false,
			[]fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, noop, nil)
	}
	root := NewActionItem("Home", "Home tab", false, true,
		[]fyne.Resource{theme.HomeIcon()}, false, false, false, 0, nil,
		[]*ActionItem{
			lf("New"),
			lf("Open"),
			NewActionItem("Tools", "Tools group", false, true,
				[]fyne.Resource{theme.SettingsIcon()}, false, false, false, 0, nil,
				[]*ActionItem{lf("Save"), lf("Print"), lf("Copy")}),
		})

	_ = NewRibbonFromActionItem(root, 60., 20., 2, 2, nil, win)
	root.SetState(1) // warm up first full build
	runtime.GC()
	time.Sleep(100 * time.Millisecond)
	before := runtime.NumGoroutine()

	for i := 0; i < 5; i++ {
		root.SetState(i % 2)
	}
	time.Sleep(100 * time.Millisecond)
	delta := runtime.NumGoroutine() - before

	if delta > 3 {
		t.Errorf("5 ribbon rebuilds leaked %d goroutines (want <=3); FlexButton/MiniWidget subtrees are not disposed on rebuild", delta)
	}
}
