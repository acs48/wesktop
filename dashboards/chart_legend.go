// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// defaultSeriesColor returns a default color for a series index. It cycles
// through a fixed palette so consecutive series are visually distinct.
func defaultSeriesColor(index int) color.Color {
	colors := []color.Color{
		color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		color.NRGBA{R: 100, G: 180, B: 100, A: 255},
		color.NRGBA{R: 255, G: 180, B: 50, A: 255},
		color.NRGBA{R: 255, G: 100, B: 100, A: 255},
		color.NRGBA{R: 180, G: 100, B: 255, A: 255},
		color.NRGBA{R: 50, G: 200, B: 200, A: 255},
	}
	return colors[index%len(colors)]
}

// legendEntry describes a single row in a legend: a colored swatch plus a label.
type legendEntry struct {
	Name  string
	Color color.Color
}

// legendLayout manages a horizontal legend made of colored boxes plus text
// labels. The backing *canvas.Text / *canvas.Rectangle pools grow lazily so a
// legend with many entries does not allocate per frame.
type legendLayout struct {
	Boxes []*canvas.Rectangle
	Items []*canvas.Text
	Color color.Color
}

// newLegendLayout creates a legend with the given label color.
func newLegendLayout(labelColor color.Color) *legendLayout {
	return &legendLayout{Color: labelColor}
}

// layout positions the legend entries in a horizontal row. The row is centered
// horizontally around cx, with the first entry starting at x offset startX.
// Each entry occupies entryWidth pixels and shows a boxSize colored square
// followed by its label. Returns the number of entries laid out.
func (l *legendLayout) layout(entries []legendEntry, startX, y float32, entryWidth, boxSize float32) int {
	for len(l.Boxes) < len(entries) {
		l.Boxes = append(l.Boxes, canvas.NewRectangle(color.Transparent))
	}
	for len(l.Items) < len(entries) {
		txt := canvas.NewText("", l.Color)
		txt.Alignment = fyne.TextAlignLeading
		txt.TextSize = 12
		l.Items = append(l.Items, txt)
	}

	count := 0
	for i := 0; i < len(entries); i++ {
		box := l.Boxes[i]
		box.FillColor = entries[i].Color
		box.Resize(fyne.NewSize(boxSize, boxSize))
		box.Move(fyne.NewPos(startX, y+3))
		box.Show()

		txt := l.Items[i]
		txt.Text = entries[i].Name
		txt.Color = l.Color
		txt.Move(fyne.NewPos(startX+boxSize+4, y))
		txt.Resize(fyne.NewSize(entryWidth, 14))
		txt.Show()
		count++
	}
	for i := count; i < len(l.Boxes); i++ {
		l.Boxes[i].Hide()
	}
	for i := count; i < len(l.Items); i++ {
		l.Items[i].Text = ""
	}
	return count
}

// layoutCentered lays out entries centered horizontally around the given center x.
func (l *legendLayout) layoutCentered(entries []legendEntry, cx, y float32, entryWidth, gap, boxSize float32) {
	if len(entries) == 0 {
		l.reset()
		return
	}
	totalWidth := float32(len(entries))*entryWidth + float32(len(entries)-1)*gap
	startX := cx - totalWidth/2
	l.layout(entries, startX, y, entryWidth, boxSize)
}

// reset hides all legend items.
func (l *legendLayout) reset() {
	for _, box := range l.Boxes {
		box.Hide()
	}
	for _, txt := range l.Items {
		txt.Text = ""
	}
}

// objects returns all canvas objects (boxes first, then text labels).
func (l *legendLayout) objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(l.Boxes)+len(l.Items))
	for _, box := range l.Boxes {
		objs = append(objs, box)
	}
	for _, txt := range l.Items {
		objs = append(objs, txt)
	}
	return objs
}
