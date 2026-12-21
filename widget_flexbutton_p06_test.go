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
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// Tests for backlog item P0-6: the data-path threading rework (state
// application marshalled through fyne.Do at the listener boundary, direct and
// synchronous at construction), the disposed-publish guard, unconditional
// tap-disarm and the nil-item constructor guard.
//
// NOTE (AGENTS threading contract): the test driver runs fyne.Do INLINE on the
// calling goroutine (it never registers a main-goroutine ID), so these tests
// pin the SEMANTICS (what gets applied, when and by whom) — the marshalling
// itself is verified manually in example_flexbutton (background-goroutine
// publish, silent console, icons flip) and cannot be unit-pinned.

// TestP06TapDisarmsTooltip: a tap must cancel an armed tooltip countdown even
// when no OnTapped callback is wired (old code only disarmed inside the
// callback branch).
func TestP06TapDisarmsTooltip(t *testing.T) {
	p02ShortDelay(t, 100*time.Millisecond)
	btn := p02Button(t, p02Canvas(t), "No callback", true) // onTapped == nil, label hidden
	t.Cleanup(btn.Dispose)

	btn.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(3, 7)}})
	btn.Tapped(&fyne.PointEvent{})

	time.Sleep(400 * time.Millisecond) // >> dwell: an armed countdown would have fired
	if btn.mPopUp.Visible() {
		t.Error("tap without OnTapped left the tooltip armed — popup fired after the dwell")
	}
	btn.MouseOut()
}

// TestP06DisposedReaderInert: a NewDataReader call on a disposed button (a
// publish already in flight when Dispose ran) must not touch the tree and
// must report false so the publisher sweeps it.
func TestP06DisposedReaderInert(t *testing.T) {
	item := p05Item("Original", true)
	btn := p05Button(t, item, false, false, false)

	btn.Dispose()
	before := btn.mTextLabel.GetText()

	if btn.NewDataReader() {
		t.Error("NewDataReader on a disposed button must report false")
	}
	if got := btn.mTextLabel.GetText(); got != before {
		t.Errorf("manual reader pass on disposed button renamed the label %q -> %q", before, got)
	}

	// And a publish after disposal must not resurrect any mutation.
	item.SetName("Changed after dispose")
	if got := btn.mTextLabel.GetText(); got != before {
		t.Errorf("post-dispose publish mutated the disposed button: %q -> %q", before, got)
	}
}

// TestP06NilItemCleanPanic: NewFlexButtonFromActionItem(nil, …) must fail with
// the documented guard panic, not an opaque nil-pointer dereference inside
// the struct literal (P0-3 latent-panic precedent).
func TestP06NilItemCleanPanic(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewFlexButtonFromActionItem(nil) must panic")
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, "nil item") {
			t.Errorf("panic was %q, want the documented nil-item guard message", msg)
		}
	}()
	NewFlexButtonFromActionItem(nil, false, false, false, false, p05FullH, p05TextH, test.NewWindow(nil).Canvas(), nil)
}

// TestP06PublishAppliesBindings pins the full data-path semantics the
// threading rework must preserve (under the test driver every fyne.Do runs
// inline, so these still apply synchronously).
func TestP06PublishAppliesBindings(t *testing.T) {
	item := p05Item("Pin", true)
	btn := p05Button(t, item, false, false, false)

	item.Disable(true)
	if !btn.Disabled() {
		t.Error("refresher Disable(true) did not disable the button")
	}
	item.Disable(false)
	if btn.Disabled() {
		t.Error("refresher Disable(false) did not enable the button")
	}

	item.Hide(true)
	if btn.Visible() {
		t.Error("refresher Hide(true) did not hide the button")
	}
	item.Hide(false)
	if !btn.Visible() {
		t.Error("refresher Hide(false) did not show the button")
	}

	item.SetDescription("Fresh description")
	if got := btn.mPupLbl.GetText(); got != "Fresh description" {
		t.Errorf("popup label = %q, want the new description", got)
	}

	// Empty description falls back to the name (documented tooltip content).
	item.SetDescription("")
	if got := btn.mPupLbl.GetText(); got != item.GetName() {
		t.Errorf("popup label = %q, want fallback to name %q", got, item.GetName())
	}
}

// TestP06MiniWidgetPublishApplies pins the MiniWidget data path preserved by
// its fyne.Do wrap (inline under the test driver → synchronous).
func TestP06MiniWidgetPublishApplies(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	c := test.NewWindow(nil).Canvas()

	item := p05Item("Panel", true)
	content := canvas.NewRectangle(color.Transparent)
	mw := NewMiniWidget("Panel", true, 30, content, false,
		false, nil, false, nil, false, nil, nil, false, nil, item, c)
	t.Cleanup(mw.Dispose)

	item.SetName("Renamed panel")
	if got := mw.headerLabel.GetText(); got != "Renamed panel" {
		t.Errorf("header = %q, want %q", got, "Renamed panel")
	}

	item.Disable(true)
	if !mw.Disabled() {
		t.Error("refresher Disable(true) did not disable the mini widget")
	}

	item.Hide(true)
	if mw.Visible() {
		t.Error("refresher Hide(true) did not hide the mini widget")
	}
}
