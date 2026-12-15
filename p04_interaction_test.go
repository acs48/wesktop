// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Regression harness for backlog item P0-4 (dead interaction callbacks),
// root-package site: SizableLabel advertises hover tooltips for truncated
// text via MouseIn/MouseOut, but without MouseMoved it does NOT satisfy
// desktop.Hoverable (MouseIn+MouseOut+MouseMoved), so Fyne v2.7 never
// dispatches the hover either — the truncated-text popup can never appear.

func TestP04SizableLabelHoverDispatchesWhenTruncated(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := test.NewWindow(nil)
	p02ShortDelay(t, 50*time.Millisecond)

	lbl := NewSizableLabel("a very long status bar label that cannot fit", 20,
		false, false, theme.Color(theme.ColorNameForeground), color.Transparent,
		true, fyne.TextStyle{}, w.Canvas())
	w.SetContent(lbl)
	w.Resize(fyne.NewSize(60, 40))

	if !strings.HasSuffix(lbl.mText.Text, "...") {
		t.Fatal("setup: label text was not truncated")
	}

	if _, ok := any(lbl).(desktop.Hoverable); !ok {
		t.Fatal("SizableLabel must implement desktop.Hoverable: without MouseMoved " +
			"Fyne never dispatches MouseIn/MouseOut")
	}

	hover := fyne.NewPos(10, 10)
	probe := slProbe(t, lbl)
	test.MoveMouse(w.Canvas(), hover)
	slWaitShown(t, w.Canvas(), lbl, probe, "truncated label hovered but full-text popup did not show")

	test.MoveMouse(w.Canvas(), fyne.NewPos(200, 200))
	if slPopupShown(w.Canvas(), lbl) {
		t.Error("popup still on the overlay stack after the pointer left the label")
	}
}
