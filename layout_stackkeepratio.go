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

/*
StackFixedRatioUnpadded is a Fyne compatible layout. It defines a stack-like layout
where elements are tiled one on top of the other filling the container size,
but with the difference that it keeps the ratio between width and height as from each object
MinSize() constant.
*/
type StackFixedRatioUnpadded struct{}

/*
StackFixedRatioPadded is a Fyne compatible layout. It defines a stack-like layout
where elements are tiled one on top of the other filling the container size,
but with the difference that it keeps the ratio between width and height as from each object
MinSize() constant. It also adds an empty border around each object of 1 theme.Padding() size
*/
type StackFixedRatioPadded struct{}

/*
StackPadded is a Fyne compatible layout. It behaves like container.NewStack()
but adds an empty border around each object of 1 theme.Padding() size
*/
type StackPadded struct{}

func (d *StackFixedRatioUnpadded) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		childSize := o.MinSize()
		if o.Visible() {
			if childSize.Width > w {
				w = childSize.Width
			}
			if childSize.Height > h {
				h = childSize.Height
			}
		}
	}
	return fyne.NewSize(w, h)
}

// ratioFitSize scales baseSize to fit avail at the base's aspect ratio.
// Objects without a positive MinSize (e.g. canvas primitives, whose MinSize
// is 0x0) or non-positive available space fill the available area clamped at
// zero: the ratio is undefined there and dividing by zero would yield a NaN
// layout.
func ratioFitSize(baseSize, avail fyne.Size) fyne.Size {
	if baseSize.Width <= 0 || baseSize.Height <= 0 || avail.Width <= 0 || avail.Height <= 0 {
		w, h := avail.Width, avail.Height
		if w < 0 {
			w = 0
		}
		if h < 0 {
			h = 0
		}
		return fyne.NewSize(w, h)
	}
	rath := avail.Height / baseSize.Height
	ratw := avail.Width / baseSize.Width
	minrat := rath
	if ratw < rath {
		minrat = ratw
	}
	return fyne.NewSize(baseSize.Width*minrat, baseSize.Height*minrat)
}

func (d *StackFixedRatioUnpadded) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	for _, o := range objects {
		fullSize := ratioFitSize(o.MinSize(), containerSize)
		o.Resize(fullSize)

		fullPos := fyne.NewPos(0., 0.)
		fullPos.Y = (containerSize.Height - fullSize.Height) / 2.
		fullPos.X = (containerSize.Width - fullSize.Width) / 2.
		o.Move(fullPos)
	}
}

func (d *StackFixedRatioPadded) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		childSize := o.MinSize()
		if o.Visible() {
			if childSize.Width > w {
				w = childSize.Width
			}
			if childSize.Height > h {
				h = childSize.Height
			}
		}
	}
	return fyne.NewSize(w+theme.Padding()*2., h+theme.Padding()*2.)
}
func (d *StackFixedRatioPadded) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	unpaddedSize := fyne.NewSize(containerSize.Width-theme.Padding()*2., containerSize.Height-theme.Padding()*2.)

	for _, o := range objects {
		fullSize := ratioFitSize(o.MinSize(), unpaddedSize)
		o.Resize(fullSize)

		fullPos := fyne.NewPos(0., 0.)
		fullPos.Y = (unpaddedSize.Height-fullSize.Height)/2. + theme.Padding()
		fullPos.X = (unpaddedSize.Width-fullSize.Width)/2. + theme.Padding()
		o.Move(fullPos)
	}
}

func (d *StackPadded) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objects {
		childSize := o.MinSize()
		if o.Visible() {
			if childSize.Width > w {
				w = childSize.Width
			}
			if childSize.Height > h {
				h = childSize.Height
			}
		}
	}
	return fyne.NewSize(w+theme.Padding()*2., h+theme.Padding()*2.)
}
func (d *StackPadded) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	for _, o := range objects {
		nSz := fyne.NewSize(containerSize.Width-theme.Padding()*2., containerSize.Height-theme.Padding()*2.)
		o.Resize(nSz)
		o.Move(fyne.NewPos(theme.Padding(), theme.Padding()))
	}
}
