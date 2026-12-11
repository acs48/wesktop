// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package markdownrenderer

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestCodeBlockDetection(t *testing.T) {
	markdown := `# Heading

Some text before code.

` + "```" + `go
func main() {
    fmt.Println("Hello")
}
` + "```" + `

Some text after code.

` + "```" + `python
def hello():
    print("Hello")
` + "```" + `

More text.`

	// This test just verifies the function doesn't panic
	// and returns a valid container
	container := NewMarkdownContainer(markdown, nil)
	if container == nil {
		t.Fatal("Expected non-nil container")
	}
}

func TestCodeBlockWithTable(t *testing.T) {
	markdown := `# Test

Here is some code:

` + "```" + `javascript
const x = 1;
console.log(x);
` + "```" + `

And a table:

| Col1 | Col2 |
|------|------|
| A    | B    |
| C    | D    |

End of document.`

	container := NewMarkdownContainer(markdown, nil)
	if container == nil {
		t.Fatal("Expected non-nil container")
	}
}

func TestCodeBlockWithoutLanguage(t *testing.T) {
	markdown := "```\ncode without language\n```"

	container := NewMarkdownContainer(markdown, nil)
	if container == nil {
		t.Fatal("Expected non-nil container")
	}
}

func TestCodeBlockEmpty(t *testing.T) {
	markdown := "```\n```"

	container := NewMarkdownContainer(markdown, nil)
	if container == nil {
		t.Fatal("Expected non-nil container")
	}
}

func TestCodeBlockWidgetStructure(t *testing.T) {
	markdown := "```go\npackage main\n```"

	container := NewMarkdownContainer(markdown, test.NewWindow(widget.NewLabel("")))
	if container == nil {
		t.Fatal("Expected non-nil container")
	}

	// Verify container has children
	objects := container.Objects
	if len(objects) == 0 {
		t.Fatal("Expected container to have children")
	}
}
