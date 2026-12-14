// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"sync/atomic"

	"fyne.io/fyne/v2"

	"github.com/acs48/logutil"
)

// GiveUpLastExpandingUnpaddedVBox is a Fyne compatible layout. It defines a vertical layout
// of maximum 2 objects, without padding, that does not show the last element if container
// height is not sufficient. Its MinSize() is the MinSize() of the first element.
// The last element, if visible, is always kept at its MinSize() height. The first element
// is expanded to fill the container height. Height threshold: the sum of both objects'
// MinSize heights; width threshold: the larger of the two MinSize widths.
//
// Give-up side effects: the layout calls Hide() on the second object when space is
// insufficient and Show() again when it suffices — application code that hides that
// object itself may see it shown back. When an object count other than 2 is laid out,
// all children collapse to 0x0 at the origin (warned once through logutil, source
// "layout").
type GiveUpLastExpandingUnpaddedVBox struct {
	misconfigWarned atomic.Bool
}

// GiveUpLastExpandingUnpaddedHBox is a Fyne compatible layout. It defines a horizontal layout
// of maximum 2 objects, without padding, that does not show the last element if container
// width is not sufficient. Its MinSize() is the MinSize() of the first element.
// The last element, if visible, is always kept at its MinSize() width. The first element
// is expanded to fill the container width. Width threshold: the sum of both objects'
// MinSize widths; the height threshold additionally includes the first object's MinSize
// height.
//
// Give-up side effects: the layout calls Hide() on the second object when space is
// insufficient and Show() again when it suffices — application code that hides that
// object itself may see it shown back. When an object count other than 2 is laid out,
// all children collapse to 0x0 at the origin (warned once through logutil, source
// "layout").
type GiveUpLastExpandingUnpaddedHBox struct {
	misconfigWarned atomic.Bool
}

// MinSize returns the first object's MinSize (the compressed-mode footprint),
// or 0x0 when the layout does not hold exactly 2 objects.
func (d *GiveUpLastExpandingUnpaddedVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig("GiveUpLastExpandingUnpaddedVBox", len(objects))
		return fyne.NewSize(0., 0.)
	}
	return objects[0].MinSize()
}

// Layout shows both objects (second at its MinSize height, first expanding to
// the rest, both at container width) when the container is big enough for
// both, otherwise hides the second object and gives the first the whole
// container.
func (d *GiveUpLastExpandingUnpaddedVBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig("GiveUpLastExpandingUnpaddedVBox", len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}

	realMinSize := fyne.NewSize(0, 0)
	realMinSize.Height, realMinSize.Width = objects[0].MinSize().Height+objects[1].MinSize().Height, objects[0].MinSize().Width
	if objects[1].MinSize().Width > objects[0].MinSize().Width {
		realMinSize.Width = objects[1].MinSize().Width
	}

	pos := fyne.NewPos(0, containerSize.Height)
	if containerSize.Height < realMinSize.Height || containerSize.Width < realMinSize.Width {
		o := objects[1]
		o.Hide()

		o = objects[0]
		size := containerSize
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	} else {
		o := objects[1]
		size := o.MinSize()
		size.Width = containerSize.Width
		pos.Y -= size.Height

		o.Show()
		o.Resize(size)
		o.Move(pos)

		o = objects[0]

		size = fyne.NewSize(containerSize.Width, pos.Y)
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *GiveUpLastExpandingUnpaddedVBox) warnMisconfig(layout string, got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "%s expects exactly 2 objects, got %d: children collapsed to 0x0", layout, got)
	}
}

// MinSize returns the first object's MinSize (the compressed-mode footprint),
// or 0x0 when the layout does not hold exactly 2 objects.
func (d *GiveUpLastExpandingUnpaddedHBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		d.warnMisconfig("GiveUpLastExpandingUnpaddedHBox", len(objects))
		return fyne.NewSize(0., 0.)
	}
	return objects[0].MinSize()
}

// Layout shows both objects (second at its MinSize width, first expanding to
// the rest, both at container height) when the container is big enough for
// both, otherwise hides the second object and gives the first the whole
// container.
func (d *GiveUpLastExpandingUnpaddedHBox) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	if len(objects) != 2 {
		d.warnMisconfig("GiveUpLastExpandingUnpaddedHBox", len(objects))
		for _, o := range objects {
			o.Resize(fyne.NewSize(0., 0.))
			o.Move(fyne.NewPos(0., 0.))
		}
		return
	}

	realMinSize := fyne.NewSize(0, 0)
	realMinSize.Height, realMinSize.Width = objects[0].MinSize().Height, objects[0].MinSize().Width+objects[1].MinSize().Width
	if objects[0].MinSize().Height > realMinSize.Height {
		realMinSize.Height = objects[0].MinSize().Height
	}

	pos := fyne.NewPos(containerSize.Width, 0.)
	if containerSize.Width < realMinSize.Width || containerSize.Height < realMinSize.Height {
		o := objects[1]
		o.Hide()

		o = objects[0]
		size := containerSize
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	} else {
		o := objects[1]
		size := o.MinSize()
		size.Height = containerSize.Height
		pos.X -= size.Width

		o.Show()
		o.Resize(size)
		o.Move(pos)

		o = objects[0]
		size = fyne.NewSize(pos.X, containerSize.Height)
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}

// warnMisconfig logs the first wrong-object-count usage per layout instance
// through the global logutil logger (hot paths stay quiet afterwards).
func (d *GiveUpLastExpandingUnpaddedHBox) warnMisconfig(layout string, got int) {
	if d.misconfigWarned.CompareAndSwap(false, true) {
		logutil.Warn("layout", "%s expects exactly 2 objects, got %d: children collapsed to 0x0", layout, got)
	}
}
