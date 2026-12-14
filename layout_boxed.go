// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/acs48/logutil"
)

// PaddedBox is a Fyne-compatible layout for exactly 2 fyne.CanvasObjects:
// object 0 fills the entire container (background role), object 1 is centered
// with a border of one theme.Padding() around it. MinSize() is object 1's
// MinSize plus one theme.Padding() per dimension; object 0's MinSize is
// ignored. With any other object count, MinSize() is 0x0 and Layout collapses
// every child to 0x0 at the origin (warned once through logutil, source
// "layout").
type PaddedBox struct {
	misconfigWarned atomic.Bool
}

// MaxMinBox is a Fyne-compatible layout for exactly 2 fyne.CanvasObjects:
// object 0 fills the entire container, object 1 is resized to its own
// MinSize() and centered in the container. MinSize() is object 1's MinSize;
// object 0's MinSize is ignored. Any other object count collapses all
// children to 0x0 at the origin (warned once through logutil, source
// "layout").
type MaxMinBox struct {
	misconfigWarned atomic.Bool
}

// MaxMaxBox is a Fyne-compatible layout for exactly 2 fyne.CanvasObjects:
// both objects fill the entire container (stacked, object 1 rendered on top).
// MinSize() is object 1's MinSize; object 0's MinSize is ignored. Any other
// object count collapses all children to 0x0 at the origin (warned once
// through logutil, source "layout").
type MaxMaxBox struct {
	misconfigWarned atomic.Bool
}

// nonNegativeF clamps a computed dimension at zero.
func nonNegativeF(v float32) float32 {
	if v < 0 {
		return 0
	}
	return v
}

// nonNegativeSize clamps a computed resize target at zero: Fyne renderers
// have no defined behavior for negative sizes, and undersized containers
// would otherwise propagate them (positions are deliberately not clamped).
func nonNegativeSize(w, h float32) fyne.Size {
	return fyne.NewSize(nonNegativeF(w), nonNegativeF(h))
}

// MinSize returns object 1's MinSize plus one theme.Padding() per dimension,
// or 0x0 when the layout does not hold exactly 2 objects.
func (d *PaddedBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig("PaddedBox", len(objects))
		return fyne.NewSize(0., 0.)
	}
	return fyne.NewSize(objects[1].MinSize().Width+theme.Padding(), objects[1].MinSize().Height+theme.Padding())
}

// Layout resizes object 0 to the full container size at the origin and centers
// object 1 with a one-theme.Padding() border; the computed border size clamps
// at zero.
func (d *PaddedBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig("PaddedBox", len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}
	w, h := containerSize.Width-theme.Padding(), containerSize.Height-theme.Padding()
	objects[1].Resize(nonNegativeSize(w, h))
	objects[1].Move(fyne.NewPos(theme.Padding()/2., theme.Padding()/2.))
	objects[0].Resize(containerSize)
	objects[0].Move(fyne.NewPos(0., 0.))
}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *PaddedBox) warnMisconfig(layout string, got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "%s expects exactly 2 objects, got %d: children collapsed to 0x0", layout, got)
	}
}

// MinSize returns object 1's MinSize, or 0x0 when the layout does not hold
// exactly 2 objects.
func (d *MaxMinBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig("MaxMinBox", len(objects))
		return fyne.NewSize(0., 0.)
	}
	return fyne.NewSize(objects[1].MinSize().Width, objects[1].MinSize().Height)
}

// Layout fills the container with object 0 and centers object 1 at its own
// MinSize; an undersized container yields a negative centering position
// (sizes and positions are not clamped).
func (d *MaxMinBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig("MaxMinBox", len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}
	o1Sz := objects[1].MinSize()
	objects[1].Resize(o1Sz)
	objects[1].Move(fyne.NewPos((containerSize.Width-o1Sz.Width)/2., (containerSize.Height-o1Sz.Height)/2.))
	objects[0].Resize(containerSize)
	objects[0].Move(fyne.NewPos(0., 0.))
}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *MaxMinBox) warnMisconfig(layout string, got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "%s expects exactly 2 objects, got %d: children collapsed to 0x0", layout, got)
	}
}

// MinSize returns object 1's MinSize, or 0x0 when the layout does not hold
// exactly 2 objects.
func (d *MaxMaxBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig("MaxMaxBox", len(objects))
		return fyne.NewSize(0., 0.)
	}
	return fyne.NewSize(objects[1].MinSize().Width, objects[1].MinSize().Height)
}

// Layout resizes both objects to the full container size at the origin.
func (d *MaxMaxBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig("MaxMaxBox", len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}

	objects[1].Resize(containerSize)
	objects[1].Move(fyne.NewPos(0., 0.))
	objects[0].Resize(containerSize)
	objects[0].Move(fyne.NewPos(0., 0.))

}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *MaxMaxBox) warnMisconfig(layout string, got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "%s expects exactly 2 objects, got %d: children collapsed to 0x0", layout, got)
	}
}
