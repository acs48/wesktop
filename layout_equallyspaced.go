// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// EquallySpacedUnpaddedVBox is a Fyne-compatible layout: a vertical box
// without padding where every visible object gets the same height
// (container height / visible object count) and the container width.
// MinSize() is the widest visible child width and the sum of visible child
// heights. Invisible objects are excluded from MinSize() and collapsed to 0x0
// by Layout(). Computed sizes are clamped at zero.
type EquallySpacedUnpaddedVBox struct{}

// EquallySpacedUnpaddedHBox is a Fyne-compatible layout: a horizontal box
// without padding where every visible object gets the same width
// (container width / visible object count) and the container height.
// MinSize() is the sum of visible child widths and the tallest visible child
// height. Invisible objects are excluded from MinSize() and collapsed to 0x0
// by Layout(). Computed sizes are clamped at zero.
type EquallySpacedUnpaddedHBox struct{}

// EquallySpacedPaddedVBox is a Fyne-compatible layout: a vertical box where
// every visible object gets the same height — the container height minus one
// theme.Padding() between consecutive visible objects, divided by the visible
// object count — and the container width. MinSize() is the widest visible
// child width and the sum of visible child heights plus the gaps; it is 0
// height when there are no visible children. Invisible objects are excluded
// from MinSize() and collapsed to 0x0 by Layout(). Computed sizes are clamped
// at zero: a container smaller than the total gaps yields zero-sized children.
type EquallySpacedPaddedVBox struct{}

// EquallySpacedPaddedHBox is a Fyne-compatible layout: a horizontal box where
// every visible object gets the same width — the container width minus one
// theme.Padding() between consecutive visible objects, divided by the visible
// object count — and the container height. MinSize() is the sum of visible
// child widths plus the gaps and the tallest visible child height; it is 0
// width when there are no visible children. Invisible objects are excluded
// from MinSize() and collapsed to 0x0 by Layout(). Computed sizes are clamped
// at zero: a container smaller than the total gaps yields zero-sized children.
type EquallySpacedPaddedHBox struct{}

// MinSize returns the widest visible child width and the sum of visible child
// heights.
func (d *EquallySpacedUnpaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		if o.Visible() {
			childSize := o.MinSize()
			if childSize.Width > w {
				w = childSize.Width
			}
			h += childSize.Height
		}
	}
	return fyne.NewSize(w, h)
}

// Layout stacks the visible objects in order with equal heights filling the
// container width; invisible objects are collapsed to 0x0.
func (d *EquallySpacedUnpaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	numObj := 0
	for _, o := range objects {
		if o.Visible() {
			numObj++
		}
	}

	commonHeight := float32(0.)
	if numObj > 0 {
		commonHeight = nonNegativeF(containerSize.Height / float32(numObj))
	}

	for _, o := range objects {
		if o.Visible() {
			size := fyne.NewSize(containerSize.Width, commonHeight)
			o.Resize(size)
			o.Move(pos)

			pos.Y += commonHeight
		} else {
			o.Resize(fyne.NewSize(0, 0))
			o.Move(pos)
		}
	}
}

// MinSize returns the sum of visible child widths and the tallest visible
// child height.
func (d *EquallySpacedUnpaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		if o.Visible() {
			childSize := o.MinSize()
			if childSize.Height > h {
				h = childSize.Height
			}
			w += childSize.Width
		}
	}
	return fyne.NewSize(w, h)
}

// Layout places the visible objects in order with equal widths filling the
// container height; invisible objects are collapsed to 0x0.
func (d *EquallySpacedUnpaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	numObj := 0
	for _, o := range objects {
		if o.Visible() {
			numObj++
		}
	}

	commonWidth := float32(0.)
	if numObj > 0 {
		commonWidth = nonNegativeF(containerSize.Width / float32(numObj))
	}

	for _, o := range objects {
		if o.Visible() {
			size := fyne.NewSize(commonWidth, containerSize.Height)
			o.Resize(size)
			o.Move(pos)

			pos.X += commonWidth
		} else {
			o.Resize(fyne.NewSize(0, 0))
			o.Move(pos)
		}
	}
}

// MinSize returns the widest visible child width and the sum of visible child
// heights plus one theme.Padding() per gap (0 height with no visible children).
func (d *EquallySpacedPaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	numChild := 0
	for _, o := range objects {
		if o.Visible() {
			numChild++
			childSize := o.MinSize()
			if childSize.Width > w {
				w = childSize.Width
			}
			h += childSize.Height
		}
	}
	h += theme.Padding() * float32(numChild-1)
	if numChild == 0 {
		h = 0.
	}
	return fyne.NewSize(w, h)
}

// Layout stacks the visible objects in order with equal heights filling the
// container width, separated by one theme.Padding() gap; invisible objects
// are collapsed to 0x0.
func (d *EquallySpacedPaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	numObj := 0
	for _, o := range objects {
		if o.Visible() {
			numObj++
		}
	}

	commonHeight := float32(0.)
	if numObj > 0 {
		commonHeight = nonNegativeF((containerSize.Height - theme.Padding()*float32(numObj-1)) / float32(numObj))
	}

	for _, o := range objects {
		if o.Visible() {
			size := fyne.NewSize(containerSize.Width, commonHeight)
			o.Resize(size)
			o.Move(pos)

			pos.Y += commonHeight + theme.Padding()
		} else {
			o.Resize(fyne.NewSize(0, 0))
			o.Move(pos)
		}
	}
}

// MinSize returns the sum of visible child widths plus one theme.Padding()
// per gap (0 width with no visible children) and the tallest visible child
// height.
func (d *EquallySpacedPaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	numChild := 0
	for _, o := range objects {
		if o.Visible() {
			numChild++
			childSize := o.MinSize()
			if childSize.Height > h {
				h = childSize.Height
			}
			w += childSize.Width
		}
	}
	w += theme.Padding() * float32(numChild-1)
	if numChild == 0 {
		w = 0.
	}
	return fyne.NewSize(w, h)
}

// Layout places the visible objects in order with equal widths filling the
// container height, separated by one theme.Padding() gap; invisible objects
// are collapsed to 0x0.
func (d *EquallySpacedPaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	numObj := 0
	for _, o := range objects {
		if o.Visible() {
			numObj++
		}
	}

	commonWidth := float32(0.)
	if numObj > 0 {
		commonWidth = nonNegativeF((containerSize.Width - theme.Padding()*float32(numObj-1)) / float32(numObj))
	}

	for _, o := range objects {
		if o.Visible() {
			size := fyne.NewSize(commonWidth, containerSize.Height)
			o.Resize(size)
			o.Move(pos)

			pos.X += commonWidth + theme.Padding()
		} else {
			o.Resize(fyne.NewSize(0, 0))
			o.Move(pos)
		}
	}
}
