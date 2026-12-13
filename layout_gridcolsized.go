// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"math"

	"fyne.io/fyne/v2"
)

// PaddedBox is a fyne compatible layout. It must have 2 fyne.CanvasObjects and will lay them out
// filling the container size for the first one, and centered with a theme.Padding() border the second one
type GridWithSizedColumns struct {
	Cols          int
	RelativeSizes []float32
}

func (d *GridWithSizedColumns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(100, 20)
	}
	minh := float32(math.Inf(-1))
	for _, o := range objects {
		if h := o.MinSize().Height; h > minh {
			minh = h
		}
	}
	return fyne.NewSize(100, minh)
}
func (d *GridWithSizedColumns) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	w, h := containerSize.Width, containerSize.Height
	if len(objects) != d.Cols || len(d.RelativeSizes) != d.Cols {
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}

	scaler := float32(0.)
	for _, s := range d.RelativeSizes {
		scaler += s
	}

	if scaler <= 0 {
		// All relative sizes zero (or negative): no ratio to keep — fall
		// back to an equal split instead of dividing by zero (NaN layout).
		if len(objects) == 0 {
			return
		}
		equal := w / float32(len(objects))
		for i, o := range objects {
			o.Move(fyne.NewPos(float32(i)*equal, 0.))
			o.Resize(fyne.NewSize(equal, h))
		}
		return
	}

	comScaled := float32(0.)
	for i, o := range objects {
		o.Move(fyne.NewPos(comScaled, 0.))
		o.Resize(fyne.NewSize(d.RelativeSizes[i]/scaler*w, h))
		comScaled += d.RelativeSizes[i] / scaler * w
	}

}
