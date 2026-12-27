// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"bytes"
	"image"
	"image/png"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// CaptureToImageWithTheme renders any Fyne canvas object (widgets, containers,
// canvases) off-screen to an image.Image using the provided theme. The object
// is laid out at the given size, so raster shapes and native canvas.Text labels
// are all included in the resulting image.
func CaptureToImageWithTheme(obj fyne.CanvasObject, size fyne.Size, t fyne.Theme) image.Image {
	if size.Width <= 0 || size.Height <= 0 {
		size = obj.MinSize()
	}
	c := test.NewCanvas()
	c.SetScale(1.0)
	c.SetPadded(false)
	c.SetContent(obj)
	c.Resize(size)
	return software.RenderCanvas(c, t)
}

// CaptureToImage renders any Fyne canvas object off-screen to an image.Image
// using the dark theme. It is a convenience wrapper around
// CaptureToImageWithTheme. Use the WithTheme variant to choose the theme.
func CaptureToImage(obj fyne.CanvasObject, size fyne.Size) image.Image {
	return CaptureToImageWithTheme(obj, size, theme.DarkTheme()) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}

// CaptureToPNGWithTheme renders the object off-screen with the given theme and
// returns the PNG-encoded bytes.
func CaptureToPNGWithTheme(obj fyne.CanvasObject, size fyne.Size, t fyne.Theme) ([]byte, error) {
	img := CaptureToImageWithTheme(obj, size, t)
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CaptureToPNG renders the object off-screen using the dark theme and returns
// the PNG-encoded bytes. It is a convenience wrapper around
// CaptureToPNGWithTheme.
func CaptureToPNG(obj fyne.CanvasObject, size fyne.Size) ([]byte, error) {
	return CaptureToPNGWithTheme(obj, size, theme.DarkTheme()) //nolint:staticcheck // API contract pins classic-dark rendering; fyne's replacement is a caller-supplied theme
}
