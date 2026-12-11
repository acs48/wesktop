// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package markdownrenderer

import (
	"testing"
)

func TestCalculateColumnWeights(t *testing.T) {
	tests := []struct {
		name    string
		table   *tableSection
		numCols int
		want    []float32
	}{
		{
			name: "basic proportional widths",
			table: &tableSection{
				headerCells: []string{"Name", "ID", "Status"},
				dataRows: [][]string{
					{"A very long name", "1", "Active"},
					{"Bob", "2", "OK"},
				},
				colCount: 3,
			},
			numCols: 3,
			want:    []float32{16, 8, 8}, // "A very long name"=16, "ID"=2→boosted to 8, "Active"=6→boosted to 8
		},
		{
			name: "empty column gets minimum weight",
			table: &tableSection{
				headerCells: []string{"A", ""},
				dataRows: [][]string{
					{"x", ""},
				},
				colCount: 2,
			},
			numCols: 2,
			want:    []float32{8, 8}, // both boosted to min 8
		},
		{
			name: "long text capped at 100",
			table: &tableSection{
				headerCells: []string{"H"},
				dataRows: [][]string{
					{string(make([]rune, 150))}, // 150 runes (zero-valued, but still counted)
				},
				colCount: 1,
			},
			numCols: 1,
			want:    []float32{100},
		},
		{
			name: "all empty cells get minimum",
			table: &tableSection{
				headerCells: []string{"", "", ""},
				dataRows:    [][]string{{"", "", ""}},
				colCount:    3,
			},
			numCols: 3,
			want:    []float32{8, 8, 8},
		},
		{
			name: "unicode rune counting",
			table: &tableSection{
				headerCells: []string{"名前", "Name"},
				dataRows: [][]string{
					{"テスト", "Testing..."},
				},
				colCount: 2,
			},
			numCols: 2,
			want:    []float32{8, 10}, // "名前"=2→8; "テスト"=3→8; "Name"=4→8; "Testing..."=10
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateColumnWeights(tt.table, tt.numCols)
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("col %d: got %f, want %f", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestParseTableText(t *testing.T) {
	tableText := "| Name | ID |\n|------|----|\n| Alice | 1 |\n| Bob | 2 |"
	ts := parseTableText(tableText)
	if ts == nil {
		t.Fatal("expected table, got nil")
	}
	if len(ts.headerCells) != 2 {
		t.Errorf("expected 2 header cells, got %d", len(ts.headerCells))
	}
	if len(ts.dataRows) != 2 {
		t.Errorf("expected 2 data rows, got %d", len(ts.dataRows))
	}

	weights := calculateColumnWeights(ts, ts.colCount)
	// "Name"=4, "Alice"=5, "Bob"=3 → max 5, boosted to 8
	// "ID"=2, "1"=1, "2"=1 → max 2, boosted to 8
	if weights[0] != 8 {
		t.Errorf("col 0 weight: got %f, want 8", weights[0])
	}
	if weights[1] != 8 {
		t.Errorf("col 1 weight: got %f, want 8", weights[1])
	}
}
