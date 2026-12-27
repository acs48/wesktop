// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package markdownrenderer renders Markdown (CommonMark plus GFM extensions,
// parsed with goldmark) into Fyne widget trees.
package markdownrenderer

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	goldmarkext "github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// NewMarkdownContainer parses markdown and returns a vertical container
// with properly rendered widgets: tables as widget.Table, other content
// as widget.RichText (using Fyne's built-in markdown support).
//
// Strategy: Use goldmark AST only to find table line ranges. Split the
// original markdown by lines, passing non-table sections directly to
// RichText (preserving all formatting: lists, headings, code blocks, etc.)
// and rendering tables with a custom widget.Table.
func NewMarkdownContainer(markdown string, w fyne.Window) *fyne.Container {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return container.NewVBox()
	}

	source := []byte(markdown)

	// Parse markdown into AST (with table extension enabled)
	md := goldmark.New(
		goldmark.WithExtensions(goldmarkext.Table),
	)
	reader := text.NewReader(source)
	doc := md.Parser().Parse(reader)

	// Find table and code block line ranges from AST
	tableRanges := findTableRanges(doc, source)
	codeBlockRanges := findCodeBlockRanges(doc, source)

	// Split original markdown into segments by line ranges
	segments := splitByRanges(markdown, tableRanges, codeBlockRanges)

	// Render each segment
	var widgets []fyne.CanvasObject
	for _, seg := range segments {
		switch seg.typ {
		case segTypeTable:
			tableData := parseTableText(seg.text)
			if tableData != nil {
				widgets = append(widgets, newTableWidget(tableData, w))
			}
		case segTypeCode:
			widgets = append(widgets, newCodeBlockWidget(seg.text, w))
		case segTypeText:
			rt := widget.NewRichTextFromMarkdown(seg.text)
			rt.Scroll = container.ScrollNone
			rt.Wrapping = fyne.TextWrapWord
			widgets = append(widgets, rt)
		}
	}

	if len(widgets) == 0 {
		return container.NewVBox()
	}

	return container.NewVBox(widgets...)
}

// ---- Segment types ----

const (
	segTypeText  = 0
	segTypeTable = 1
	segTypeCode  = 2
)

type segment struct {
	typ  int
	text string
}

// tableRange represents a contiguous range of lines (1-based, inclusive).
type tableRange struct {
	startLine int // 1-based
	endLine   int // 1-based inclusive
}

// codeBlockRange represents a contiguous range of lines for a code block (1-based, inclusive).
type codeBlockRange struct {
	startLine int // 1-based
	endLine   int // 1-based inclusive
	language  string
}

// byteOffsetToLine converts a byte offset to a 1-based line number.
func byteOffsetToLine(source []byte, offset int) int {
	line := 1
	for i := 0; i < offset && i < len(source); i++ {
		if source[i] == '\n' {
			line++
		}
	}
	return line
}

// ---- Find table line ranges from AST ----

func findTableRanges(doc gast.Node, source []byte) []tableRange {
	var ranges []tableRange
	var walk func(node gast.Node)
	walk = func(node gast.Node) {
		if tbl, ok := node.(*extast.Table); ok {
			// Table.Lines() is often empty in goldmark, so we use the
			// node's Pos() for start and find the end from the last child
			startLine := byteOffsetToLine(source, node.Pos())
			endLine := findLastLine(tbl, source)
			_ = tbl // suppress unused variable
			ranges = append(ranges, tableRange{
				startLine: startLine,
				endLine:   endLine,
			})
			return // Don't recurse into table children
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			walk(child)
		}
	}
	walk(doc)
	return ranges
}

// findLastLine finds the last line of a node by walking to the deepest last child
func findLastLine(node gast.Node, source []byte) int {
	lastChild := node.LastChild()
	if lastChild == nil {
		return byteOffsetToLine(source, node.Pos())
	}

	// Use the last child's position directly (Lines() is often empty)
	return byteOffsetToLine(source, lastChild.Pos())
}

// ---- Find code block line ranges from AST ----

func findCodeBlockRanges(doc gast.Node, source []byte) []codeBlockRange {
	var ranges []codeBlockRange
	var walk func(node gast.Node)
	walk = func(node gast.Node) {
		if codeBlock, ok := node.(*gast.FencedCodeBlock); ok {
			startLine := byteOffsetToLine(source, node.Pos())

			// For FencedCodeBlock, use Lines segments to find the end position
			var endLine int
			if codeBlock.Lines() != nil && codeBlock.Lines().Len() > 0 {
				// Get the last segment's end position
				lastSegment := codeBlock.Lines().At(codeBlock.Lines().Len() - 1)
				endLine = byteOffsetToLine(source, lastSegment.Stop)
			} else {
				// Fallback to generic method
				endLine = findLastLine(codeBlock, source)
			}

			var lang string
			if codeBlock.Info != nil {
				lang = string(codeBlock.Info.Value(source))
			}
			ranges = append(ranges, codeBlockRange{
				startLine: startLine,
				endLine:   endLine,
				language:  lang,
			})
			return // Don't recurse into code block children
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			walk(child)
		}
	}
	walk(doc)
	return ranges
}

// ---- Split markdown by table and code block ranges ----

func splitByRanges(markdown string, tableRanges []tableRange, codeBlockRanges []codeBlockRange) []segment {
	// Combine all ranges into a single sorted list
	type rangeInfo struct {
		startLine int
		endLine   int
		typ       int
		text      string
		language  string // only for code blocks
	}

	var allRanges []rangeInfo

	// Add table ranges
	for _, tr := range tableRanges {
		allRanges = append(allRanges, rangeInfo{
			startLine: tr.startLine,
			endLine:   tr.endLine,
			typ:       segTypeTable,
		})
	}

	// Add code block ranges
	for _, cr := range codeBlockRanges {
		allRanges = append(allRanges, rangeInfo{
			startLine: cr.startLine,
			endLine:   cr.endLine,
			typ:       segTypeCode,
			language:  cr.language,
		})
	}

	// If no special ranges, return entire markdown as text
	if len(allRanges) == 0 {
		return []segment{{typ: segTypeText, text: markdown}}
	}

	// Sort by start line
	for i := 1; i < len(allRanges); i++ {
		if allRanges[i].startLine < allRanges[i-1].startLine {
			allRanges[i-1], allRanges[i] = allRanges[i], allRanges[i-1]
		}
	}

	lines := strings.Split(markdown, "\n")
	var segments []segment

	prevEnd := 0 // 0-based line index

	for _, r := range allRanges {
		startIdx := r.startLine - 1 // convert to 0-based
		endIdx := r.endLine         // exclusive end for slicing

		// Text before this block
		if startIdx > prevEnd {
			textBlock := strings.Join(lines[prevEnd:startIdx], "\n")
			textBlock = strings.TrimSpace(textBlock)
			if textBlock != "" {
				segments = append(segments, segment{typ: segTypeText, text: textBlock})
			}
		} else if startIdx < prevEnd {
			// Overlapping ranges, skip
			continue
		}

		// Block (table or code)
		blockText := strings.Join(lines[startIdx:endIdx], "\n")
		if r.typ == segTypeCode {
			segments = append(segments, segment{typ: segTypeCode, text: blockText})
		} else {
			segments = append(segments, segment{typ: segTypeTable, text: blockText})
		}

		prevEnd = endIdx
	}

	// Text after last block
	if prevEnd < len(lines) {
		textBlock := strings.Join(lines[prevEnd:], "\n")
		textBlock = strings.TrimSpace(textBlock)
		if textBlock != "" {
			segments = append(segments, segment{typ: segTypeText, text: textBlock})
		}
	}

	return segments
}

// ---- Parse table text (simple text-based parser) ----

func parseTableText(tableText string) *tableSection {
	lines := strings.Split(strings.TrimSpace(tableText), "\n")
	if len(lines) < 2 {
		return nil
	}

	ts := &tableSection{}

	// Parse header from first line
	ts.headerCells = parseTableRow(lines[0])

	// Find separator line and parse alignment
	firstDataRow := 1
	for i := 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if isSeparatorLine(trimmed) {
			// Parse alignment from separator line
			ts.alignments = parseAlignment(trimmed)
			firstDataRow = i + 1
			break
		}
	}

	ts.colCount = len(ts.headerCells)

	// Ensure alignments slice matches column count
	if ts.alignments == nil {
		ts.alignments = make([]fyne.TextAlign, ts.colCount)
		for i := 0; i < ts.colCount; i++ {
			ts.alignments[i] = fyne.TextAlignLeading // default: left-aligned
		}
	}

	// Parse data rows
	for i := firstDataRow; i < len(lines); i++ {
		cells := parseTableRow(lines[i])
		if len(cells) > 0 {
			ts.dataRows = append(ts.dataRows, cells)
		}
	}

	return ts
}

// parseAlignment extracts column alignment from a separator line
// :--- → left, ---: → right, :---: → center, --- → left (default)
func parseAlignment(separatorLine string) []fyne.TextAlign {
	// Parse each cell in the separator line
	cells := parseTableRow(separatorLine)
	alignments := make([]fyne.TextAlign, len(cells))

	for i, cell := range cells {
		cleaned := strings.TrimSpace(cell)
		hasLeftColon := strings.HasPrefix(cleaned, ":")
		hasRightColon := strings.HasSuffix(cleaned, ":")

		if hasLeftColon && hasRightColon {
			alignments[i] = fyne.TextAlignCenter
		} else if hasRightColon {
			alignments[i] = fyne.TextAlignTrailing
		} else {
			// Default to left (including :--- which is left-aligned)
			alignments[i] = fyne.TextAlignLeading
		}
	}

	return alignments
}

func isSeparatorLine(line string) bool {
	// A separator line contains only -, | and whitespace (no colons)
	// Colons indicate alignment (:---, ---:, :---:) which goldmark handles internally
	cleaned := strings.TrimSpace(line)
	if cleaned == "" {
		return false
	}
	for _, r := range cleaned {
		if r != '-' && r != '|' && r != ' ' && r != ':' {
			return false
		}
	}
	return true
}

func parseTableRow(line string) []string {
	var cells []string
	// Split by | but handle leading/trailing |
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")

	for _, cell := range strings.Split(line, "|") {
		cells = append(cells, strings.TrimSpace(cell))
	}
	return cells
}

// ---- Table section type ----

type tableSection struct {
	headerCells []string
	dataRows    [][]string
	colCount    int
	alignments  []fyne.TextAlign // per-column alignment
}

// calculateColumnWeights returns per-column weights proportional to the max
// rune count found in each column (across header + data rows), capped at 100.
// A minimum weight of 1 ensures no column collapses to zero width.
func calculateColumnWeights(table *tableSection, numCols int) []float32 {
	maxLens := make([]int, numCols)

	// Scan header cells
	for i, cell := range table.headerCells {
		if i < numCols {
			l := len([]rune(cell))
			if l > maxLens[i] {
				maxLens[i] = l
			}
		}
	}

	// Scan data row cells
	for _, row := range table.dataRows {
		for i, cell := range row {
			if i < numCols {
				l := len([]rune(cell))
				if l > maxLens[i] {
					maxLens[i] = l
				}
			}
		}
	}

	// Cap at 100 and enforce a minimum effective weight of 8 for short columns
	// to prevent narrow columns from causing text overlap.
	weights := make([]float32, numCols)
	for i := 0; i < numCols; i++ {
		w := maxLens[i]
		if w > 100 {
			w = 100
		}
		if w < 8 {
			w = 8
		}
		weights[i] = float32(w)
	}

	return weights
}

// ---- Table widget creation ----

func tableToTabSeparated(table *tableSection) string {
	var lines []string

	// Add header row
	if len(table.headerCells) > 0 {
		lines = append(lines, strings.Join(table.headerCells, "\t"))
	}

	// Add data rows
	for _, row := range table.dataRows {
		lines = append(lines, strings.Join(row, "\t"))
	}

	return strings.Join(lines, "\n")
}

func newTableWidget(table *tableSection, parent fyne.Window) fyne.CanvasObject {
	if len(table.dataRows) == 0 && len(table.headerCells) == 0 {
		return widget.NewLabel("")
	}

	numCols := table.colCount
	if numCols == 0 {
		if len(table.headerCells) > 0 {
			numCols = len(table.headerCells)
		} else if len(table.dataRows) > 0 {
			numCols = len(table.dataRows[0])
		}
	}
	if numCols == 0 {
		return widget.NewLabel("")
	}

	// Calculate column weights proportional to max content length per column
	colWeights := calculateColumnWeights(table, numCols)

	// Build container: header bar + separator + header + data rows + separator
	var topWidgets []fyne.CanvasObject

	// Add header bar with copy button
	topWidgets = append(topWidgets, container.New(
		&wesktop.ExpandingLastUnpaddedHBox{},
		widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() {
			if wesktop.IsClipboardAvailable() {
				fyne.CurrentApp().Clipboard().SetContent(tableToTabSeparated(table))
			} else {
				dialog.NewInformation("Clipboard Unavailable", "Clipboard access is not available in this context. Please use HTTPS or localhost.", parent).Show()
			}
		}),
		widget.NewLabel("Table"),
	))

	topWidgets = append(topWidgets, widget.NewSeparator())

	// Add header row if present
	if len(table.headerCells) > 0 {
		headerGrid := container.New(&wesktop.GridWithSizedColumns{
			Cols:          numCols,
			RelativeSizes: colWeights,
		})

		for i := 0; i < numCols; i++ {
			cellText := ""
			if i < len(table.headerCells) {
				cellText = table.headerCells[i]
			}
			label := widget.NewRichTextFromMarkdown(cellText)
			widget.NewRichText()
			label.Wrapping = fyne.TextWrapWord
			// todo: richtext does not support alignment yet, to be revised in future
			//label.Alignment = table.alignments[i]
			headerGrid.Add(label)
		}
		topWidgets = append(topWidgets, headerGrid)
	}

	// Add data rows
	for _, row := range table.dataRows {
		rowGrid := container.New(&wesktop.GridWithSizedColumns{
			Cols:          numCols,
			RelativeSizes: colWeights,
		})

		for i := 0; i < numCols; i++ {
			cellText := ""
			if i < len(row) {
				cellText = row[i]
			}
			label := widget.NewRichTextFromMarkdown(cellText)
			label.Wrapping = fyne.TextWrapWord
			// todo: richtext does not support alignment yet, to be revised in future
			//label.Alignment = table.alignments[i]
			rowGrid.Add(label)
		}
		topWidgets = append(topWidgets, rowGrid)
	}

	topWidgets = append(topWidgets, widget.NewSeparator())

	return container.NewVBox(topWidgets...)
}

// ---- Code block widget creation ----

func newCodeBlockWidget(codeText string, w fyne.Window) fyne.CanvasObject {
	// Parse the code block text to extract language and code content
	lines := strings.Split(strings.TrimSpace(codeText), "\n")

	var language string
	var codeLines []string

	// First line should be the opening fence with optional language
	if len(lines) > 0 {
		firstLine := strings.TrimSpace(lines[0])
		if strings.HasPrefix(firstLine, "```") {
			language = strings.TrimPrefix(firstLine, "```")
			language = strings.TrimSpace(language)
			codeLines = lines[1:]
		}
	}

	// Last line should be the closing fence
	if len(codeLines) > 0 {
		lastLine := strings.TrimSpace(codeLines[len(codeLines)-1])
		if lastLine == "```" {
			codeLines = codeLines[:len(codeLines)-1]
		}
	}

	// Join code lines back together
	codeContent := strings.Join(codeLines, "\n")

	// Create RichText for code display with monospace styling
	// Wrap in code fences to preserve markdown formatting
	displayMarkdown := "```" + language + "\n" + codeContent + "\n```"
	rt := widget.NewRichTextFromMarkdown(displayMarkdown)
	rt.Wrapping = fyne.TextWrapOff // Don't wrap code lines

	// Create the code block container
	codeContainer := container.NewVBox(
		container.New(
			&wesktop.ExpandingLastUnpaddedHBox{},
			widget.NewButtonWithIcon("", theme.ContentCopyIcon(), func() {
				if wesktop.IsClipboardAvailable() {
					fyne.CurrentApp().Clipboard().SetContent(codeContent)
				} else {
					dialog.NewInformation("Clipboard Unavailable", "Clipboard access is not available in this context. Please use HTTPS or localhost.", w).Show()
				}
			}),
			widget.NewLabel(language),
		),
		rt,
	)

	return codeContainer
}
