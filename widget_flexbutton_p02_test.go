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

// Acceptance tests for backlog item P0-2: the per-button tooltip goroutine
// leak, the off-thread mRelPos/PopUp data races, the non-idempotent/
// nil-crashing Dispose, and the goroutine+listener growth on every ribbon
// rebuild. All must pass under -race after the fix; on the pre-fix tree the
// leak/dispose/rebuild tests fail and NaturalHoverRacePath trips the race
// detector (tooltipLoop mutating popup state off the UI thread).
//
// Timing uses the tooltipDelay seam; popup-show assertions synchronize via
// the tooltipProbe channel closed from inside the show callback, which gives
// the race detector the happens-before edge it needs (the test driver runs
// fyne.Do callbacks synchronously on the caller goroutine).
//
// The manual counterpart is example_flexbutton (native and via "fyne serve"
// for WASM): publish buttons must keep the goroutine counter flat, hover
// still shows the description popup.

func p02Canvas(t *testing.T) fyne.Canvas {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return test.NewWindow(nil).Canvas()
}

func p02ShortDelay(t *testing.T, d time.Duration) {
	t.Helper()
	old := tooltipDelay
	tooltipDelay = d
	t.Cleanup(func() { tooltipDelay = old })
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

func p02Probe(t *testing.T, btn *FlexButton) chan struct{} {
	t.Helper()
	probe := make(chan struct{}, 1)
	btn.tooltipProbe.Store(&probe)
	return probe
}

func p02WaitProbe(t *testing.T, probe chan struct{}, msg string) {
	t.Helper()
	select {
	case <-probe:
	case <-time.After(2 * time.Second):
		t.Fatal(msg)
	}
}

func p02WaitSchedulerIdle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tooltipClock.mu.Lock()
		idle := !tooltipClock.running && len(tooltipClock.entries) == 0
		tooltipClock.mu.Unlock()
		if idle {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("tooltip scheduler did not quiesce within 2s")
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
	// Empty text → no popup is ever created; Dispose must still be safe.
	btn := p02Button(t, p02Canvas(t), "", false)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Dispose panicked on a button without tooltip infra: %v", r)
		}
	}()
	btn.Dispose()
}

func TestP02NaturalHoverRacePath(t *testing.T) {
	p02ShortDelay(t, 300*time.Millisecond)
	btn := p02Button(t, p02Canvas(t), "Natural hover", true)
	probe := p02Probe(t, btn)

	// Jitter via the real MouseMoved gate, then hold still so the armed
	// countdown can expire; run under -race to catch any off-thread state
	// access in the show path.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		btn.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(3, 7)}})
		time.Sleep(20 * time.Millisecond)
	}
	p02WaitProbe(t, probe, "tooltip did not appear via natural MouseMoved gating")
	if !btn.mPopUp.Visible() {
		t.Error("tooltip popup should be visible after the dwell time")
	}

	btn.MouseOut()
	if btn.mPopUp.Visible() {
		t.Error("tooltip popup should hide on MouseOut")
	}
	btn.Dispose()
	p02WaitSchedulerIdle(t)
}

func TestP02SchedulerReapsDisposedAndWorkerExits(t *testing.T) {
	p02ShortDelay(t, 15*time.Millisecond)
	btn := p02Button(t, p02Canvas(t), "Armed", true)
	probe := p02Probe(t, btn)

	tooltipClock.arm(btn, fyne.NewPos(5, 5))
	p02WaitProbe(t, probe, "scheduler did not fire armed tooltip")

	// Race many arms against a concurrent Dispose: must neither panic,
	// show after disposal, nor leave entries behind.
	go func() {
		time.Sleep(20 * time.Millisecond)
		btn.Dispose()
	}()
	for i := 0; i < 60; i++ {
		tooltipClock.arm(btn, fyne.NewPos(float32(i), 4))
		time.Sleep(time.Millisecond)
	}
	p02WaitSchedulerIdle(t)

	tooltipClock.mu.Lock()
	n := len(tooltipClock.entries)
	running := tooltipClock.running
	tooltipClock.mu.Unlock()
	if n != 0 || running {
		t.Errorf("scheduler did not quiesce: entries=%d running=%v", n, running)
	}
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
				[]*ActionItem{
					lf("Save"), lf("Print"), lf("Copy"),
					NewActionItem("Export", "Export group", false, true,
						[]fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, nil,
						[]*ActionItem{lf("PDF"), lf("XML")}),
				}),
		})

	rib := NewRibbonFromActionItem(root, 60., 20., 2, 2, nil, win)
	root.SetActions(root.subActions...) // warm up first full build (structural write)

	gen1mw, ok := rib.container.Objects[0].(*MiniWidget)
	if !ok {
		t.Fatalf("expected first ribbon object to be a *MiniWidget, got %T", rib.container.Objects[0])
	}
	gen1content, ok := gen1mw.externalContent.(*FlexButton)
	if !ok {
		t.Fatalf("expected first MiniWidget content to be a *FlexButton, got %T", gen1mw.externalContent)
	}
	gen1menus := rib.menus
	if len(gen1menus) == 0 {
		t.Fatal("harness error: test tree built no submenu menus; menu disposal is not covered")
	}

	runtime.GC()
	time.Sleep(100 * time.Millisecond)
	before := runtime.NumGoroutine()

	for i := 0; i < 5; i++ {
		root.SetActions(root.subActions...) // structural write: real rebuild each pass
	}
	time.Sleep(100 * time.Millisecond)
	delta := runtime.NumGoroutine() - before

	if delta > 3 {
		t.Errorf("5 ribbon rebuilds leaked %d goroutines (want <=3); FlexButton/MiniWidget subtrees are not disposed on rebuild", delta)
	}

	if !gen1mw.disposed.Load() {
		t.Error("first-generation MiniWidget is still alive after rebuilds; the outgoing subtree is not disposed")
	}
	if !gen1content.disposed.Load() {
		t.Error("first-generation content FlexButton is still registered as a listener after rebuilds; SetContent-installed trees are not disposed")
	}
	for i, m := range gen1menus {
		if m.IsListening() {
			t.Errorf("first-generation submenu menu %d is still registered after rebuilds; ActionableMenu trees are not disposed", i)
		}
	}
}
