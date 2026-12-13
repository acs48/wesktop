// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Regression harness for backlog item P0-3 (root package widget sites):
// nil-ActionItem paths in the Ribbon and MiniWidget constructors and the
// unguarded refresher use in the MiniWidget minimize handler.

func p03Window(t *testing.T) fyne.Window {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return test.NewWindow(nil)
}

func TestP03RibbonNilItem(t *testing.T) {
	w := p03Window(t)

	rib := NewRibbonFromActionItem(nil, 60, 20, 3, 5, nil, w)
	if rib == nil {
		t.Fatal("NewRibbonFromActionItem(nil) returned nil")
	}
	if tab := rib.GetTabItem(); tab == nil || tab.Text != "" {
		t.Errorf("nil-item ribbon tab = %+v, want empty title", tab)
	}
	if len(rib.container.Objects) != 0 {
		t.Errorf("nil-item ribbon built %d objects, want 0", len(rib.container.Objects))
	}

	rib.Dispose()
}

func TestP03MiniWidgetNilActionItem(t *testing.T) {
	w := p03Window(t)

	mw := NewMiniWidgetFromActionItem2("H", false, 20, false,
		true, nil, true, nil, true, nil, nil, true, nil, nil, w.Canvas())
	if mw == nil {
		t.Fatal("NewMiniWidgetFromActionItem2(nil) returned nil")
	}

	mw.minimizeBtn.OnTapped(1)
	mw.minimizeBtn.OnTapped(0)
	mw.closeBtn.OnTapped(0)
}
