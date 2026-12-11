# Markdown Renderer with Table Support

## Overview

This package renders Markdown — including **tables** — into Fyne canvas
objects. Tables are drawn with Fyne's `widget.Table` for a proper grid
layout, while everything else is rendered through Fyne's built-in
rich-text Markdown support.

## Architecture

The renderer uses a **hybrid approach** that combines goldmark's AST
parsing with Fyne's native widgets:

1. **Parse with goldmark**: use goldmark with the table extension to parse
   Markdown into an AST
2. **Detect tables**: walk the AST to find table nodes and extract their
   line ranges
3. **Split Markdown**: divide the original Markdown into segments (tables
   vs. regular text)
4. **Render appropriately**:
   - **Tables** → a `widget.Table` with a proper grid layout
   - **Everything else** → Fyne's `widget.NewRichTextFromMarkdown()`
     (preserves all formatting)

## Key Components

### `NewMarkdownContainer(markdown string, w fyne.Window) *fyne.Container`

The main entry point. It:
- parses Markdown to detect tables
- splits content into segments
- returns a vertical container with mixed widgets (tables + rich text)

### Table Detection

- Uses goldmark's AST to accurately identify table boundaries
- Converts byte offsets to line numbers
- Handles multiple tables in a single Markdown document

### Table Rendering

- Parses Markdown table syntax (headers, separators, data rows)
- Creates a `widget.Table` with:
  - Column widths based on content
  - Proper header styling (bold, background color)
  - Alternating row colors for readability
  - Cell padding and alignment

## Usage

```go
view := markdownrenderer.NewMarkdownContainer(source, myWindow)
```

## Example

Input Markdown:

```markdown
# Report

Here are the results:

| Name  | Age | City |
|-------|-----|------|
| Alice | 30  | NYC  |
| Bob   | 25  | LA   |

## Summary

The data shows...
```

Renders as:
- Heading: "Report"
- Paragraph: "Here are the results:"
- **Table widget** with 3 columns and 2 data rows
- Heading: "Summary"
- Paragraph: "The data shows..."

## Todo

- Dynamic column width calculation in tables
- Text alignment as specified in the Markdown

## Files

- `markdownrenderer.go` - core implementation
- `*_test.go` - unit tests for tables, code blocks, and alignment
