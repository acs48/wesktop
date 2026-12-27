// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"
)

// ShadowedLayout is a Fyne-compatible layout for exactly 2 fyne.CanvasObjects,
// intended for shadowed content: add the shadow rectangle as object 0 and the
// content as object 1. Object 1 (content) is placed at the container origin
// sized to the container minus one theme.Padding() per dimension; object 0
// (shadow) gets the same size offset by one theme.Padding() to the bottom-right,
// where it peeks out from behind the content (object 1 is rendered on top).
// MinSize() is object 1's MinSize plus one theme.Padding() per dimension.
// With any other object count, MinSize() is 0x0 and Layout collapses all
// children to 0x0 at the origin (warned once through logutil, source "layout").
type ShadowedLayout struct {
	misconfigWarned atomic.Bool
}

// MinSize returns object 1's (content's) MinSize plus one theme.Padding() per
// dimension, or 0x0 when the layout does not hold exactly 2 objects.
func (d *ShadowedLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig(len(objects))
		return fyne.NewSize(0., 0.)
	}
	return fyne.NewSize(objects[1].MinSize().Width+theme.Padding(), objects[1].MinSize().Height+theme.Padding())
}

// Layout places the content (object 1) at the origin and the shadow (object 0)
// one theme.Padding() to the bottom-right, both sized to the container minus
// one theme.Padding() per dimension (clamped at zero).
func (d *ShadowedLayout) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig(len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}
	w, h := containerSize.Width-theme.Padding(), containerSize.Height-theme.Padding()
	objects[1].Resize(nonNegativeSize(w, h))
	objects[1].Move(fyne.NewPos(0., 0.))
	objects[0].Resize(nonNegativeSize(w, h))
	objects[0].Move(fyne.NewPos(theme.Padding(), theme.Padding()))
}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *ShadowedLayout) warnMisconfig(got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "ShadowedLayout expects exactly 2 objects, got %d: children collapsed to 0x0", got)
	}
}

// ShadowedWidget is a Fyne compatible fyne.Widget. It shows a user-defined
// content object with a background rectangle rendered as a shadow, using the
// ShadowedLayout layout.
type ShadowedWidget struct {
	widget.BaseWidget
	mCanvasObj  fyne.CanvasObject
	mBackground *canvas.Rectangle
	mContainer  *fyne.Container
}

// NewShadowedWidget is a factory function for a ShadowedWidget. It takes the
// fyne.CanvasObject to show and wraps it with a shadow rectangle laid out by
// ShadowedLayout (shadow rectangle added as object 0, content as object 1 —
// the layout renders the content on top at the origin with the shadow peeking
// out to the bottom-right).
func NewShadowedWidget(obj fyne.CanvasObject) *ShadowedWidget {
	background := canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
	rv := &ShadowedWidget{
		mCanvasObj:  obj,
		mBackground: background,
		// Both children must be installed in one container.New call: the
		// per-Add layout passes of two separate Add calls would run
		// ShadowedLayout with a single object and trip its misuse guard.
		mContainer: container.New(&ShadowedLayout{}, background, obj),
	}
	return rv
}

// CreateRenderer builds the widget renderer around the internal container.
func (t *ShadowedWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.mContainer)
}

// MinSize returns the content's MinSize plus one theme.Padding() per dimension.
func (t *ShadowedWidget) MinSize() fyne.Size {
	w, h := t.mCanvasObj.MinSize().Width, t.mCanvasObj.MinSize().Height
	return fyne.NewSize(w+theme.Padding(), h+theme.Padding())
}

// Refresh repaints the shadow rectangle (theme shadow fill, foreground stroke)
// and the content object.
func (t *ShadowedWidget) Refresh() {
	t.mBackground.FillColor = theme.Color(theme.ColorNameShadow)
	t.mBackground.StrokeColor = theme.Color(theme.ColorNameForeground)

	t.mBackground.Refresh()
	t.mCanvasObj.Refresh()
}
