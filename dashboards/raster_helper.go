// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package dashboards provides dashboard-specific widgets for the wesktop package.
// This file contains internal helper utilities shared across all dashboard widgets.
package dashboards

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// nearestNeighborResize scales src to (w, h) using nearest-neighbor sampling.
// Returns a new *image.NRGBA of the requested dimensions.
func nearestNeighborResize(src *image.NRGBA, w, h int) *image.NRGBA {
	newImg := image.NewNRGBA(image.Rect(0, 0, w, h))
	oldW := src.Bounds().Dx()
	oldH := src.Bounds().Dy()
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			sx := 0
			sy := 0
			if oldW > 1 {
				sx = x * oldW / w
			}
			if oldH > 1 {
				sy = y * oldH / h
			}
			newImg.Set(x, y, src.At(sx, sy))
		}
	}
	return newImg
}

// ensureNRGBABounds returns an *image.NRGBA of exactly the requested dimensions.
// If buf is nil or has different dimensions, a new buffer is allocated; otherwise
// the existing buffer is reused (and cleared) to avoid per-frame allocations.
func ensureNRGBABounds(buf *image.NRGBA, w, h int) *image.NRGBA {
	if buf != nil && buf.Bounds().Dx() == w && buf.Bounds().Dy() == h {
		draw.Draw(buf, buf.Bounds(), image.NewUniform(color.Transparent), image.Point{}, draw.Src)
		return buf
	}
	return image.NewNRGBA(image.Rect(0, 0, w, h))
}

// NewScalingRasterSource returns a callback suitable for canvas.NewRaster that
// automatically scales the provided *image.NRGBA buffer using nearest-neighbor
// sampling whenever the raster's requested size changes.
//
// The supplied imgPtr must point to a widget field (e.g. &w.mImg) that remains
// valid for the lifetime of the raster. The callback will replace the pointed-to
// value with a newly-allocated image when resizing occurs.
//
// Typical usage inside a widget constructor:
//
//	w.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
//	w.mCanvas = canvas.NewRaster(dashboards.NewScalingRasterSource(&w.mImg))
func NewScalingRasterSource(imgPtr **image.NRGBA) func(w, h int) image.Image {
	return func(w, h int) image.Image {
		if w <= 0 || h <= 0 {
			return *imgPtr
		}
		cur := *imgPtr
		if cur.Bounds().Dx() != w || cur.Bounds().Dy() != h {
			*imgPtr = nearestNeighborResize(cur, w, h)
		}
		return *imgPtr
	}
}

// SafeDivide performs division with zero-check.
// Returns 0 if divisor is zero to prevent division by zero panic.
func SafeDivide(numerator, denominator float32) float32 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

// setPixelPx sets a single pixel with bounds checking.
func setPixelPx(img *image.NRGBA, x, y float64, c color.Color) {
	ix := int(x)
	iy := int(y)
	bounds := img.Bounds()
	if ix >= bounds.Min.X && ix < bounds.Max.X && iy >= bounds.Min.Y && iy < bounds.Max.Y {
		img.Set(ix, iy, c)
	}
}

// blendPixelPx blends a color onto an existing pixel using alpha compositing.
// Used so translucent fills composite correctly over the background instead of
// overwriting it. This is the canonical implementation shared by widgets.
func blendPixelPx(img *image.NRGBA, x, y int, c color.Color) {
	bounds := img.Bounds()
	if x < bounds.Min.X || x >= bounds.Max.X || y < bounds.Min.Y || y >= bounds.Max.Y {
		return
	}
	src, ok := c.(color.NRGBA)
	if !ok {
		rr, gg, bb, aa := c.RGBA()
		src = color.NRGBA{
			R: uint8(rr >> 8), G: uint8(gg >> 8),
			B: uint8(bb >> 8), A: uint8(aa >> 8),
		}
	}
	dst := img.NRGBAAt(x, y)
	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outAlpha := sa + da*(1-sa)

	if outAlpha < 0.001 {
		return
	}
	if outAlpha > 0.999 {
		img.Set(x, y, src)
		return
	}
	outR := uint8((float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outAlpha)
	outG := uint8((float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outAlpha)
	outB := uint8((float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outAlpha)
	outA := uint8(outAlpha * 255)
	img.Set(x, y, color.NRGBA{R: outR, G: outG, B: outB, A: outA})
}

// drawLinePx draws a line between two points with the given width (in pixels).
func drawLinePx(img *image.NRGBA, x1, y1, x2, y2, width float64, c color.Color) {
	dx := math.Abs(x2 - x1)
	dy := math.Abs(y2 - y1)
	steps := int(math.Max(dx, dy))
	if steps == 0 {
		setPixelPx(img, x1, y1, c)
		return
	}
	half := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x1 + (x2-x1)*t
		y := y1 + (y2-y1)*t
		for wx := -half; wx <= half; wx++ {
			for wy := -half; wy <= half; wy++ {
				setPixelPx(img, x+wx, y+wy, c)
			}
		}
	}
}

// drawHLinePx draws a horizontal line from x1 to x2 at the given y (opaque).
func drawHLinePx(img *image.NRGBA, x1, x2, y float64, c color.Color) {
	bounds := img.Bounds()
	yy := int(y)
	if yy < bounds.Min.Y || yy >= bounds.Max.Y {
		return
	}
	xx0 := int(x1)
	xx1 := int(x2)
	if xx0 < bounds.Min.X {
		xx0 = bounds.Min.X
	}
	if xx1 >= bounds.Max.X {
		xx1 = bounds.Max.X - 1
	}
	for xx := xx0; xx <= xx1; xx++ {
		img.Set(xx, yy, c)
	}
}

// drawVLinePx draws a vertical line from y1 to y2 at the given x (opaque).
func drawVLinePx(img *image.NRGBA, x, y1, y2 float64, c color.Color) {
	bounds := img.Bounds()
	xx := int(x)
	if xx < bounds.Min.X || xx >= bounds.Max.X {
		return
	}
	yy0 := int(y1)
	yy1 := int(y2)
	if yy0 < bounds.Min.Y {
		yy0 = bounds.Min.Y
	}
	if yy1 >= bounds.Max.Y {
		yy1 = bounds.Max.Y - 1
	}
	for yy := yy0; yy <= yy1; yy++ {
		img.Set(xx, yy, c)
	}
}

// fillRectPx draws a filled rectangle with opaque overwrite semantics.
func fillRectPx(img *image.NRGBA, x, y, w, h float64, c color.Color) {
	bounds := img.Bounds()
	x0 := int(x)
	y0 := int(y)
	x1 := int(x + w)
	y1 := int(y + h)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			img.Set(xx, yy, c)
		}
	}
}

// fillCirclePx draws a filled circle with opaque overwrite semantics.
func fillCirclePx(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	radSq := radius * radius
	bounds := img.Bounds()
	x0 := int(cx - radius)
	y0 := int(cy - radius)
	x1 := int(cx + radius)
	y1 := int(cy + radius)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			ddx := float64(xx) - cx
			ddy := float64(yy) - cy
			if ddx*ddx+ddy*ddy <= radSq {
				img.Set(xx, yy, c)
			}
		}
	}
}

// drawCircleOutlinePx draws a circle outline with the given stroke width (opaque).
func drawCircleOutlinePx(img *image.NRGBA, cx, cy, radius, width float64, c color.Color) {
	bounds := img.Bounds()
	rOuter := radius + width/2
	rInner := radius - width/2
	rOuterSq := rOuter * rOuter
	rInnerSq := rInner * rInner
	x0 := int(cx - rOuter)
	y0 := int(cy - rOuter)
	x1 := int(cx + rOuter)
	y1 := int(cy + rOuter)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			ddx := float64(xx) - cx
			ddy := float64(yy) - cy
			distSq := ddx*ddx + ddy*ddy
			if distSq <= rOuterSq && distSq >= rInnerSq {
				img.Set(xx, yy, c)
			}
		}
	}
}

// fillRectBlendPx draws a filled rectangle with alpha compositing.
func fillRectBlendPx(img *image.NRGBA, x, y, w, h float64, c color.Color) {
	bounds := img.Bounds()
	x0 := int(x)
	y0 := int(y)
	x1 := int(x + w)
	y1 := int(y + h)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			blendPixelPx(img, xx, yy, c)
		}
	}
}

// fillCircleBlendPx draws a filled circle with alpha compositing.
func fillCircleBlendPx(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	radSq := radius * radius
	bounds := img.Bounds()
	x0 := int(cx - radius)
	y0 := int(cy - radius)
	x1 := int(cx + radius)
	y1 := int(cy + radius)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			ddx := float64(xx) - cx
			ddy := float64(yy) - cy
			if ddx*ddx+ddy*ddy <= radSq {
				blendPixelPx(img, xx, yy, c)
			}
		}
	}
}

// drawCircleOutlineBlendPx draws a circle outline with the given stroke width
// using alpha compositing.
func drawCircleOutlineBlendPx(img *image.NRGBA, cx, cy, radius, width float64, c color.Color) {
	bounds := img.Bounds()
	rOuter := radius + width/2
	rInner := radius - width/2
	rOuterSq := rOuter * rOuter
	rInnerSq := rInner * rInner
	x0 := int(cx - rOuter)
	y0 := int(cy - rOuter)
	x1 := int(cx + rOuter)
	y1 := int(cy + rOuter)
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			ddx := float64(xx) - cx
			ddy := float64(yy) - cy
			distSq := ddx*ddx + ddy*ddy
			if distSq <= rOuterSq && distSq >= rInnerSq {
				blendPixelPx(img, xx, yy, c)
			}
		}
	}
}
