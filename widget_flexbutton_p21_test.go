// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Guard tests for the P2-1 constructor dedup: NewFlexButton and
// NewFlexButtonFromActionItem delegate to ONE internal builder. These pins
// lock the INTENTIONALLY PRESERVED per-path differences, so unifying them
// later (still an open owner decision) must be a conscious, test-red act —
// never an accidental side effect of refactoring.

// TestP21PaddedLabelPerPath pins the label-padding asymmetry: the plain
// constructor builds its label padded, the ActionItem path unpadded — the
// same text/textHeight therefore measures wider on the plain path.
func TestP21PaddedLabelPerPath(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	c := test.NewWindow(nil).Canvas()

	plain := NewFlexButton("Same text", []fyne.Resource{theme.InfoIcon()},
		false, false, false, false, false, p05FullH, p05TextH, c, nil, nil, nil)
	defer plain.Dispose()

	item := NewActionItem("Same text", "d", true, false,
		[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0, nil, nil)
	bound := NewFlexButtonFromActionItem(item, false, false, false, false, p05FullH, p05TextH, c, nil)
	defer bound.Dispose()

	pw, bw := plain.mTextLabel.MinSize().Width, bound.mTextLabel.MinSize().Width
	// padded=true fits the font into (textHeight - padding): the plain path
	// renders a SMALLER font, hence a narrower label, for identical inputs.
	if !(pw < bw) {
		t.Errorf("label padding per path changed: plain(padded)=%v bound(unpadded)=%v — unifying 'padded' is an owner decision (P2-1), not a silent refactor", pw, bw)
	}
}

// TestP21EmptyTextPerPath pins the empty-label/empty-popup asymmetry: the
// plain constructor creates NO label/popup for empty text (and panics when
// there are no images either), while the ActionItem path always has a label
// and a popup that the data path fills later.
func TestP21EmptyTextPerPath(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	c := test.NewWindow(nil).Canvas()

	plain := NewFlexButton("", []fyne.Resource{theme.InfoIcon()},
		false, true, false, false, false, p05FullH, p05TextH, c, nil, nil, nil)
	defer plain.Dispose()
	if plain.mTextLabel != nil || plain.mPopUp != nil {
		t.Error("plain path: empty text must build NO label and NO popup")
	}

	item := NewActionItem("", "later description", true, false,
		[]fyne.Resource{theme.InfoIcon()}, false, false, false, 0, nil, nil)
	bound := NewFlexButtonFromActionItem(item, false, false, false, false, p05FullH, p05TextH, c, nil)
	defer bound.Dispose()
	if bound.mTextLabel == nil || bound.mPopUp == nil {
		t.Error("ActionItem path: label and popup must exist even for a nameless item")
	}
	if bound.mPupLbl.GetText() != "later description" {
		t.Errorf("popup label = %q, want the item description", bound.mPupLbl.GetText())
	}

	// Both paths share the popup gate "a label exists": with a ToolTipper,
	// neither builds a popup even on the ActionItem path.
	item2 := NewActionItem("x", "d", true, false, []fyne.Resource{theme.InfoIcon()}, false, false, false, 0, nil, nil)
	tt := binding.NewString()
	b2 := NewFlexButtonFromActionItem(item2, false, false, false, false, p05FullH, p05TextH, c, tt)
	defer b2.Dispose()
	if b2.mPopUp != nil {
		t.Error("ToolTipper must suppress the popup on both paths")
	}
}
