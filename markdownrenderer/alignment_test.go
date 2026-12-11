// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package markdownrenderer

import (
	"testing"

	"fyne.io/fyne/v2"
)

func TestParseAlignmentLeft(t *testing.T) {
	separator := ":--- | :--- | :---"
	alignments := parseAlignment(separator)

	if len(alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(alignments))
	}

	for i, align := range alignments {
		if align != fyne.TextAlignLeading {
			t.Errorf("Column %d: expected left alignment, got %v", i, align)
		}
	}
}

func TestParseAlignmentRight(t *testing.T) {
	separator := "---: | ---: | ---:"
	alignments := parseAlignment(separator)

	if len(alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(alignments))
	}

	for i, align := range alignments {
		if align != fyne.TextAlignTrailing {
			t.Errorf("Column %d: expected right alignment, got %v", i, align)
		}
	}
}

func TestParseAlignmentCenter(t *testing.T) {
	separator := ":---: | :---: | :---:"
	alignments := parseAlignment(separator)

	if len(alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(alignments))
	}

	for i, align := range alignments {
		if align != fyne.TextAlignCenter {
			t.Errorf("Column %d: expected center alignment, got %v", i, align)
		}
	}
}

func TestParseAlignmentMixed(t *testing.T) {
	separator := ":--- | ---: | :---:"
	alignments := parseAlignment(separator)

	if len(alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(alignments))
	}

	expected := []fyne.TextAlign{
		fyne.TextAlignLeading,  // left
		fyne.TextAlignTrailing, // right
		fyne.TextAlignCenter,   // center
	}

	for i, align := range alignments {
		if align != expected[i] {
			t.Errorf("Column %d: expected %v, got %v", i, expected[i], align)
		}
	}
}

func TestParseAlignmentDefault(t *testing.T) {
	separator := "--- | --- | ---"
	alignments := parseAlignment(separator)

	if len(alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(alignments))
	}

	for i, align := range alignments {
		if align != fyne.TextAlignLeading {
			t.Errorf("Column %d: expected left alignment (default), got %v", i, align)
		}
	}
}

func TestTableWithAlignment(t *testing.T) {
	markdown := `| Left | Center | Right |
| :--- | :---: | ---: |
| L1 | C1 | R1 |
| L2 | C2 | R2 |`

	tableData := parseTableText(markdown)
	if tableData == nil {
		t.Fatal("Expected non-nil table data")
	}

	if len(tableData.alignments) != 3 {
		t.Fatalf("Expected 3 alignments, got %d", len(tableData.alignments))
	}

	// Verify alignments
	if tableData.alignments[0] != fyne.TextAlignLeading {
		t.Errorf("Column 0: expected left, got %v", tableData.alignments[0])
	}
	if tableData.alignments[1] != fyne.TextAlignCenter {
		t.Errorf("Column 1: expected center, got %v", tableData.alignments[1])
	}
	if tableData.alignments[2] != fyne.TextAlignTrailing {
		t.Errorf("Column 2: expected right, got %v", tableData.alignments[2])
	}

	// Verify the function doesn't panic when creating widget
	widget := newTableWidget(tableData, nil)
	if widget == nil {
		t.Fatal("Expected non-nil widget")
	}
}

func TestTableWithoutAlignment(t *testing.T) {
	markdown := `| Header1 | Header2 |
| --- | --- |
| Data1 | Data2 |`

	tableData := parseTableText(markdown)
	if tableData == nil {
		t.Fatal("Expected non-nil table data")
	}

	// Should default to left alignment
	if len(tableData.alignments) != 2 {
		t.Fatalf("Expected 2 alignments, got %d", len(tableData.alignments))
	}

	for i, align := range tableData.alignments {
		if align != fyne.TextAlignLeading {
			t.Errorf("Column %d: expected left alignment (default), got %v", i, align)
		}
	}
}
