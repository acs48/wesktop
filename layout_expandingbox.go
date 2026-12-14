// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// ExpandingLastUnpaddedVBox is a Fyne compatible layout. It defines a vertical box
// without any padding, which keeps the height of all objects except the last at
// their MinSize(), and expands the last element height to fill the container height.
// Width of all objects is the container width.
//
// Visibility: invisible objects are skipped in layout and excluded from
// MinSize(); the last object is always laid out even when invisible, so it
// keeps (and can consume) the expanding slot. When fixed objects overflow the
// container, the expanded size clamps at zero.
type ExpandingLastUnpaddedVBox struct {
}

// ExpandingFirstUnpaddedVBox is a Fyne compatible layout. It defines a vertical box
// without any padding, which keeps the height of all objects except the first at
// their MinSize(), and expands the first element height to fill the container height.
// Width of all objects is the container width.
//
// Visibility: the first object is always laid out even when invisible (it
// keeps the expanding slot); other invisible objects are skipped and excluded
// from MinSize(). Fixed objects are stacked upward from the container bottom;
// when they overflow, the expanded size clamps at zero.
type ExpandingFirstUnpaddedVBox struct {
}

// ExpandingLastPaddedVBox is a Fyne compatible layout. It defines a vertical box
// with padding, which keeps the height of all objects except the last at
// their MinSize(), and expands the last element height to fill the container height.
// Width of all objects is the container width. Consecutive laid-out objects are
// separated by one theme.Padding() gap.
//
// Visibility: invisible objects are skipped in layout and excluded from
// MinSize(); the last object is always laid out even when invisible, so it
// keeps (and can consume) the expanding slot. When fixed objects plus gaps
// overflow the container, the expanded size clamps at zero.
type ExpandingLastPaddedVBox struct {
}

// ExpandingFirstPaddedVBox is a Fyne compatible layout. It defines a vertical box
// with padding, which keeps the height of all objects except the first at
// their MinSize(), and expands the first element height to fill the container height.
// Width of all objects is the container width.
//
// Visibility: the first object is always laid out even when invisible (it
// keeps the expanding slot); other invisible objects are skipped and excluded
// from MinSize(). Fixed objects are stacked upward from the container bottom
// (the last one flush with the edge) separated by one theme.Padding() gap;
// the expanding object keeps a one-padding gap before the first fixed object,
// and its size clamps at zero on overflow.
type ExpandingFirstPaddedVBox struct {
}

// ExpandingFirstUnpaddedHBox is a Fyne compatible layout. It defines a horizontal box
// without padding, which keeps the width of all objects except the first at
// their MinSize(), and expands the first element width to fill the container width.
// Height of all objects is the container height.
//
// Visibility: the first object is always laid out even when invisible (it
// keeps the expanding slot); other invisible objects are skipped and excluded
// from MinSize(). Fixed objects are stacked leftward from the container right
// edge; when they overflow, the expanded size clamps at zero.
type ExpandingFirstUnpaddedHBox struct {
}

// ExpandingLastUnpaddedHBox is a Fyne compatible layout. It defines a horizontal box
// without padding, which keeps the width of all objects except the last at
// their MinSize(), and expands the last element width to fill the container width.
// Height of all objects is the container height.
//
// Visibility: invisible objects are skipped in layout and excluded from
// MinSize(); the last object is always laid out even when invisible, so it
// keeps (and can consume) the expanding slot. When fixed objects overflow the
// container, the expanded size clamps at zero.
type ExpandingLastUnpaddedHBox struct {
}

// ExpandingFirstPaddedHBox is a Fyne compatible layout. It defines a horizontal box
// with padding, which keeps the width of all objects except the first at
// their MinSize(), and expands the first element width to fill the container width.
// Height of all objects is the container height.
//
// Visibility: the first object is always laid out even when invisible (it
// keeps the expanding slot); other invisible objects are skipped and excluded
// from MinSize(). Fixed objects are stacked leftward from the container right
// edge (the last one flush with the edge) separated by one theme.Padding()
// gap; the expanding object keeps a one-padding gap before the first fixed
// object, and its size clamps at zero on overflow.
type ExpandingFirstPaddedHBox struct {
}

// ExpandingAllProportionallyPaddedHBox is a Fyne compatible layout. It defines a horizontal box
// with padding, height of all elements is the container height, width of each element is calculated
// to keep the same ratio between width and height as from their MinSize()
//
// Visibility: invisible objects are skipped in layout and excluded from
// MinSize(). When the container is wider than the children need, the extra
// width is distributed proportionally to every object's MinSize width;
// otherwise every object keeps its MinSize width (overflowing the container
// if the objects do not fit).
type ExpandingAllProportionallyPaddedHBox struct{}

// MinSize returns the widest visible child width and the sum of visible child
// heights.
func (d *ExpandingLastUnpaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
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

// Layout stacks visible objects from the top at their MinSize height and gives
// the last laid-out object the remaining height.
func (d *ExpandingLastUnpaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	visibleObjects := make([]fyne.CanvasObject, 0)
	for _, o := range objects {
		if o.Visible() {
			visibleObjects = append(visibleObjects, o)
		}
	}
	if len(objects) > 0 {
		if !objects[len(objects)-1].Visible() {
			visibleObjects = append(visibleObjects, objects[len(objects)-1])
		}
	}

	for i, o := range visibleObjects {
		if i != len(visibleObjects)-1 {
			size := o.MinSize()
			size.Width = containerSize.Width
			o.Resize(size)
			o.Move(pos)
			pos.Y += size.Height
		} else {
			size := containerSize.Subtract(pos)
			o.Resize(nonNegativeSize(size.Width, size.Height))
			o.Move(pos)
		}
	}
}

// MinSize returns the widest visible child width and the sum of visible child
// heights.
func (d *ExpandingFirstUnpaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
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

// Layout stacks fixed objects upward from the container bottom at their
// MinSize height and gives the first object the remaining height from the top.
func (d *ExpandingFirstUnpaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, containerSize.Height)

	visibleObjects := make([]fyne.CanvasObject, 0)
	if len(objects) > 0 {
		visibleObjects = append(visibleObjects, objects[0])
	}
	for i, o := range objects {
		if i > 0 {
			if o.Visible() {
				visibleObjects = append(visibleObjects, o)
			}
		}
	}

	for i := len(visibleObjects) - 1; i > 0; i-- {
		o := visibleObjects[i]
		size := o.MinSize()
		size.Width = containerSize.Width
		pos = pos.Subtract(fyne.NewPos(0, size.Height))

		o.Resize(size)
		o.Move(pos)
	}
	if len(visibleObjects) > 0 {
		o := visibleObjects[0]
		size := fyne.NewSize(containerSize.Width, pos.Y)
		o.Resize(nonNegativeSize(size.Width, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

// MinSize returns the widest visible child width and the sum of visible child
// heights plus one theme.Padding() per gap.
func (d *ExpandingLastPaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	visibleObj := 0
	for _, o := range objects {
		if o.Visible() {
			visibleObj++
			childSize := o.MinSize()
			if childSize.Width > w {
				w = childSize.Width
			}
			h += childSize.Height
		}
	}
	if visibleObj > 0 {
		h += float32(visibleObj-1) * theme.Padding()
	}
	return fyne.NewSize(w, h)
}

// Layout stacks visible objects from the top at their MinSize height, one
// theme.Padding() apart, and gives the last laid-out object the remaining height.
func (d *ExpandingLastPaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	visibleObjects := make([]fyne.CanvasObject, 0)
	for _, o := range objects {
		if o.Visible() {
			visibleObjects = append(visibleObjects, o)
		}
	}
	if len(objects) > 0 {
		if !objects[len(objects)-1].Visible() {
			visibleObjects = append(visibleObjects, objects[len(objects)-1])
		}
	}

	for i, o := range visibleObjects {
		if i != len(visibleObjects)-1 {
			size := o.MinSize()
			size.Width = containerSize.Width
			o.Resize(size)
			o.Move(pos)
			pos.Y += size.Height + theme.Padding()
		} else {
			size := containerSize.Subtract(pos)
			o.Resize(nonNegativeSize(size.Width, size.Height))
			o.Move(pos)
		}
	}
}

// MinSize returns the widest visible child width and the sum of visible child
// heights plus one theme.Padding() per gap.
func (d *ExpandingFirstPaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	visibleObj := 0
	for _, o := range objects {
		if o.Visible() {
			visibleObj++
			childSize := o.MinSize()
			if childSize.Width > w {
				w = childSize.Width
			}
			h += childSize.Height
		}
	}
	if visibleObj > 0 {
		h += float32(visibleObj-1) * theme.Padding()
	}
	return fyne.NewSize(w, h)
}

// Layout stacks fixed objects upward from one theme.Padding() below the
// container bottom (one theme.Padding() apart from each other) at their
// MinSize height and gives the first object the remaining height from the top.
func (d *ExpandingFirstPaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	visibleObjects := make([]fyne.CanvasObject, 0)
	if len(objects) > 0 {
		visibleObjects = append(visibleObjects, objects[0])
	}
	for i, o := range objects {
		if i > 0 {
			if o.Visible() {
				visibleObjects = append(visibleObjects, o)
			}
		}
	}

	pos := fyne.NewPos(0, containerSize.Height)
	for i := len(visibleObjects) - 1; i > 0; i-- {
		o := visibleObjects[i]
		size := o.MinSize()
		size.Width = containerSize.Width
		if i == len(visibleObjects)-1 {
			pos.Y -= size.Height
		} else {
			pos.Y -= size.Height + theme.Padding()
		}

		o.Resize(size)
		o.Move(pos)
	}
	if len(visibleObjects) > 0 {
		o := visibleObjects[0]
		h := pos.Y
		if len(visibleObjects) > 1 {
			h -= theme.Padding()
		}
		o.Resize(nonNegativeSize(containerSize.Width, h))
		o.Move(fyne.NewPos(0, 0))
	}
}

// MinSize returns the sum of visible child widths and the tallest visible
// child height.
func (d *ExpandingLastUnpaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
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

// Layout places visible objects from the left at their MinSize width and gives
// the last laid-out object the remaining width.
func (d *ExpandingLastUnpaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(0, 0)

	visibleObjects := make([]fyne.CanvasObject, 0)
	for _, o := range objects {
		if o.Visible() {
			visibleObjects = append(visibleObjects, o)
		}
	}
	if len(objects) > 0 {
		if !objects[len(objects)-1].Visible() {
			visibleObjects = append(visibleObjects, objects[len(objects)-1])
		}
	}

	for i, o := range visibleObjects {
		if i != len(visibleObjects)-1 {
			size := o.MinSize()
			size.Height = containerSize.Height
			o.Resize(size)
			o.Move(pos)

			pos.X += size.Width
		} else {
			size := containerSize.Subtract(pos)

			o.Resize(nonNegativeSize(size.Width, size.Height))
			o.Move(pos)
		}
	}
}

// MinSize returns the sum of visible child widths and the tallest visible
// child height.
func (d *ExpandingFirstUnpaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	visibleObj := make([]fyne.CanvasObject, 0)

	for _, o := range objects {
		if o.Visible() {
			visibleObj = append(visibleObj, o)
		}
	}

	w, h := float32(0), float32(0)
	for _, o := range visibleObj {
		childSize := o.MinSize()
		if childSize.Height > h {
			h = childSize.Height
		}
		w += childSize.Width
	}
	return fyne.NewSize(w, h)
}

// Layout stacks fixed objects leftward from the container right edge at their
// MinSize width and gives the first object the remaining width from the left.
func (d *ExpandingFirstUnpaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	pos := fyne.NewPos(containerSize.Width, 0)

	visibleObj := make([]fyne.CanvasObject, 0)
	if len(objects) > 0 {
		visibleObj = append(visibleObj, objects[0])
	}
	for i, o := range objects {
		if i > 0 {
			if o.Visible() {
				visibleObj = append(visibleObj, o)
			}
		}
	}

	for i := len(visibleObj) - 1; i > 0; i-- {
		o := visibleObj[i]
		size := o.MinSize()
		size.Height = containerSize.Height
		pos = pos.Subtract(fyne.NewPos(size.Width, 0))

		o.Resize(size)
		o.Move(pos)
	}
	if len(visibleObj) > 0 {
		o := visibleObj[0]

		size := fyne.NewSize(pos.X, containerSize.Height)
		o.Resize(nonNegativeSize(size.Width, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

// MinSize returns the sum of visible child widths plus one theme.Padding()
// per gap and the tallest visible child height.
func (d *ExpandingFirstPaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)

	visibleObj := 0
	for _, o := range objects {
		if o.Visible() {
			visibleObj++
			childSize := o.MinSize()
			if childSize.Height > h {
				h = childSize.Height
			}
			w += childSize.Width
		}
	}
	if visibleObj > 0 {
		w += float32(visibleObj-1) * theme.Padding()
	}
	return fyne.NewSize(w, h)
}

// Layout stacks fixed objects leftward from the container right edge, one
// theme.Padding() apart, at their MinSize width and gives the first object the
// remaining width from the left.
func (d *ExpandingFirstPaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	visibleObj := make([]fyne.CanvasObject, 0)
	if len(objects) > 0 {
		visibleObj = append(visibleObj, objects[0])
	}
	for i, o := range objects {
		if i > 0 {
			if o.Visible() {
				visibleObj = append(visibleObj, o)
			}
		}
	}

	pos := fyne.NewPos(containerSize.Width, 0)
	for i := len(visibleObj) - 1; i > 0; i-- {
		o := visibleObj[i]
		size := o.MinSize()
		size.Height = containerSize.Height
		if i == len(visibleObj)-1 {
			pos.X -= size.Width
		} else {
			pos.X -= size.Width + theme.Padding()
		}

		o.Resize(size)
		o.Move(pos)
	}
	if len(visibleObj) > 0 {
		o := visibleObj[0]

		w := pos.X
		if len(visibleObj) > 1 {
			w -= theme.Padding()
		}
		o.Resize(nonNegativeSize(w, containerSize.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

// MinSize returns the sum of visible child widths plus one theme.Padding()
// per gap and the tallest visible child height.
func (d *ExpandingAllProportionallyPaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	visibleObj := make([]fyne.CanvasObject, 0)

	for _, o := range objects {
		if o.Visible() {
			visibleObj = append(visibleObj, o)
		}
	}

	w, h := float32(0), float32(0)
	for _, o := range visibleObj {
		childSize := o.MinSize()
		if childSize.Height > h {
			h = childSize.Height
		}
		w += childSize.Width
	}
	if len(visibleObj) > 0 {
		w += float32(len(visibleObj)-1) * theme.Padding()
	}
	return fyne.NewSize(w, h)
}

// Layout distributes extra container width proportionally to each visible
// object's MinSize width, one theme.Padding() apart, at container height.
func (d *ExpandingAllProportionallyPaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	visibleObj := make([]fyne.CanvasObject, 0)

	for _, o := range objects {
		if o.Visible() {
			visibleObj = append(visibleObj, o)
		}
	}

	wMin := float32(0)
	for _, o := range visibleObj {
		childSize := o.MinSize()
		wMin += childSize.Width
	}
	wMinPad := wMin
	if len(visibleObj) > 0 {
		wMinPad += float32(len(visibleObj)-1) * theme.Padding()
	}

	multiplier := float32(1.)
	if containerSize.Width > wMinPad {
		diff := containerSize.Width - wMinPad
		multiplier = (wMin + diff) / wMin
	}

	pos := fyne.NewPos(0, 0)
	for _, o := range visibleObj {
		o.Move(pos)
		oMs := o.MinSize()
		o.Resize(fyne.NewSize(oMs.Width*multiplier, containerSize.Height))
		pos.X += oMs.Width*multiplier + theme.Padding()
	}
}

// NewExpandingFirstVBox creates a fyne.Container with the given objects laid
// out by ExpandingFirstUnpaddedVBox.
func NewExpandingFirstVBox(objects ...fyne.CanvasObject) *fyne.Container {
	a := container.New(&ExpandingFirstUnpaddedVBox{})
	for i := range objects {
		a.Add(objects[i])
	}
	return a
}

// NewExpandingLastVBox creates a fyne.Container with the given objects laid
// out by ExpandingLastUnpaddedVBox.
func NewExpandingLastVBox(objects ...fyne.CanvasObject) *fyne.Container {
	a := container.New(&ExpandingLastUnpaddedVBox{})
	for i := range objects {
		a.Add(objects[i])
	}
	return a
}
