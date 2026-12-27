// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"image/color"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Unit tests for the shadowed layout and widget: pure layout math, pinning
// the code's actual convention (object 0 = shadow at the offset position,
// object 1 = content at the origin, rendered on top).

func TestP15ShadowedLayoutMinSize(t *testing.T) {
	d := &ShadowedLayout{}
	shadow := canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
	content := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(40, 20)}

	if got := d.MinSize([]fyne.CanvasObject{shadow, content}); got != (fyne.NewSize(40+theme.Padding(), 20+theme.Padding())) {
		t.Errorf("MinSize = %v, want content MinSize + one padding per dimension", got)
	}
	if got := d.MinSize([]fyne.CanvasObject{content}); got != (fyne.NewSize(0, 0)) {
		t.Errorf("MinSize(1 obj) = %v, want 0x0", got)
	}
}

func TestP15ShadowedLayoutGeometry(t *testing.T) {
	d := &ShadowedLayout{}
	p := theme.Padding()
	shadow := canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
	content := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{shadow, content}, fyne.NewSize(100, 60))

	wantSize := fyne.NewSize(100-p, 60-p)
	if content.Size() != wantSize || content.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("content (object 1) = %v@%v, want %v@(0,0)", content.Size(), content.Position(), wantSize)
	}
	if shadow.Size() != wantSize || shadow.Position() != (fyne.NewPos(p, p)) {
		t.Errorf("shadow (object 0) = %v@%v, want %v@(%v,%v)", shadow.Size(), shadow.Position(), wantSize, p, p)
	}
}

func TestP15ShadowedLayoutTinyContainerClampsZero(t *testing.T) {
	d := &ShadowedLayout{}
	shadow := canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
	content := canvas.NewRectangle(color.NRGBA{G: 1})

	d.Layout([]fyne.CanvasObject{shadow, content}, fyne.NewSize(1, 1))

	assertFiniteSize(t, "ShadowedLayout tiny", content.Size())
	if content.Size() != (fyne.NewSize(0, 0)) || shadow.Size() != (fyne.NewSize(0, 0)) {
		t.Errorf("1x1 container sizes = %v/%v, want both clamped 0x0", content.Size(), shadow.Size())
	}
}

func TestP15ShadowedLayoutWrongCountCollapses(t *testing.T) {
	d := &ShadowedLayout{}
	a := canvas.NewRectangle(color.NRGBA{R: 1})
	a.Resize(fyne.NewSize(10, 10))
	a.Move(fyne.NewPos(4, 4))

	d.Layout([]fyne.CanvasObject{a}, fyne.NewSize(50, 50))

	if a.Size() != (fyne.NewSize(0, 0)) || a.Position() != (fyne.NewPos(0, 0)) {
		t.Errorf("misconfigured child = %v@%v, want 0x0@(0,0)", a.Size(), a.Position())
	}
}

func TestP15ShadowedWidgetMinSize(t *testing.T) {
	content := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(40, 20)}
	w := NewShadowedWidget(content)

	if got := w.MinSize(); got != (fyne.NewSize(40+theme.Padding(), 20+theme.Padding())) {
		t.Errorf("ShadowedWidget.MinSize = %v, want content + one padding per dimension", got)
	}
	if len(w.mContainer.Objects) != 2 || w.mContainer.Objects[0] != fyne.CanvasObject(w.mBackground) || w.mContainer.Objects[1] != fyne.CanvasObject(content) {
		t.Errorf("container children = %v, want [shadowRect content] per the ShadowedLayout convention", w.mContainer.Objects)
	}
}

func TestP15ShadowedWidgetCreateRenderer(t *testing.T) {
	content := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 10)}
	w := NewShadowedWidget(content)

	r := w.CreateRenderer()
	if r == nil {
		t.Fatal("CreateRenderer returned nil")
	}
	if len(r.Objects()) != 1 || r.Objects()[0] != fyne.CanvasObject(w.mContainer) {
		t.Errorf("renderer objects = %v, want the single internal container", r.Objects())
	}
}

func TestP15ShadowedWidgetRefreshAppliesThemeColors(t *testing.T) {
	content := &fixedMinObject{Rectangle: canvas.NewRectangle(color.NRGBA{G: 1}), min: fyne.NewSize(10, 10)}
	w := NewShadowedWidget(content)

	w.Refresh()

	if !reflect.DeepEqual(w.mBackground.FillColor, theme.Color(theme.ColorNameShadow)) {
		t.Errorf("shadow FillColor = %v, want theme.Color(theme.ColorNameShadow)", w.mBackground.FillColor)
	}
	if !reflect.DeepEqual(w.mBackground.StrokeColor, theme.Color(theme.ColorNameForeground)) {
		t.Errorf("shadow StrokeColor = %v, want theme.Color(theme.ColorNameForeground)", w.mBackground.StrokeColor)
	}
}
