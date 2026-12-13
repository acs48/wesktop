// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// Tachometer constant dimensions
const (
	tachoMinWidth  = 200 // hardcoding this min sizes to be compatible with other wesktop hardcoded sizes
	tachoMinHeight = 200
)

// TachometerZone defines a colored zone on the gauge arc.
type TachometerZone struct {
	Start float64     // Start value of the zone
	End   float64     // End value of the zone
	Color color.Color // Fill color for this zone
}

// Tachometer is a semi-circular gauge widget with smooth needle animation,
// colored zones, and live data update support via the DataListener interface.
type Tachometer struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	// Data
	mValue     float64
	mPublisher dataconnector.DataPublisher

	// Range
	mMin float64
	mMax float64

	// Configuration
	mTitle        string
	mUnit         string
	mNeedleColor  color.Color
	mArcColor     color.Color
	mZones        []TachometerZone
	mArcThickness float32
	mShowTicks    bool
	mShowValue    bool
	mValueDigits  int

	// Animation
	mAnimValue float64
	mAnimation *fyne.Animation

	// State protection for value, range, config and scale
	mMutex sync.RWMutex

	// Rendering
	mBackground  *canvas.Rectangle
	mGaugeCanvas *canvas.Raster
	mTitleLabel  *canvas.Text
	mValueLabel  *canvas.Text
	mImg         *image.NRGBA

	// Computed scale factor (set by Layout, used by raster callback)
	mScale float64
}

// NewTachometer creates a new Tachometer gauge widget.
func NewTachometer(title string, minVal, maxVal, initialValue float64) *Tachometer {
	t := &Tachometer{
		mValue:        initialValue,
		mAnimValue:    initialValue,
		mMin:          minVal,
		mMax:          maxVal,
		mTitle:        title,
		mNeedleColor:  theme.Color(theme.ColorNameForeground),
		mArcColor:     theme.Color(theme.ColorNameInputBorder),
		mArcThickness: 20,
		mShowTicks:    true,
		mShowValue:    true,
		mValueDigits:  1,
	}

	t.mBackground = canvas.NewRectangle(color.Transparent)

	// Create raster with a native draw callback that redraws at the requested
	// resolution, reusing a backing buffer between frames.
	t.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	t.mGaugeCanvas = canvas.NewRaster(t.rasterDrawCallback)

	t.mTitleLabel = canvas.NewText(title, theme.Color(theme.ColorNameForeground))
	t.mTitleLabel.TextSize = 14
	t.mTitleLabel.Alignment = fyne.TextAlignCenter
	t.mTitleLabel.TextStyle = fyne.TextStyle{Bold: true}

	t.mValueLabel = canvas.NewText("", theme.Color(theme.ColorNameForeground))
	t.mValueLabel.TextSize = 20
	t.mValueLabel.Alignment = fyne.TextAlignCenter
	t.mValueLabel.TextStyle = fyne.TextStyle{Bold: true}

	t.ExtendBaseWidget(t)
	return t
}

// rasterDrawCallback is the canvas.Raster callback that draws the gauge at native resolution.
func (t *Tachometer) rasterDrawCallback(w, h int) image.Image {
	if w <= 0 || h <= 0 {
		return t.mImg
	}

	// Snapshot config and animated value under a single lock so the gauge is
	// drawn from a consistent state even when setters run concurrently.
	t.mMutex.RLock()
	thicknessF := float64(t.mArcThickness)
	arcColor := t.mArcColor
	needleColor := t.mNeedleColor
	zones := t.mZones
	minVal := t.mMin
	maxVal := t.mMax
	animValue := t.mAnimValue
	showTicks := t.mShowTicks
	scale := t.mScale
	t.mMutex.RUnlock()

	if scale <= 0 {
		scale = float64(w)
	}
	thickness := thicknessF
	centerX := float64(w) / 2.0
	radius := scale * 0.35

	// Arc geometry: semi-circle from 180° to 360°
	arcCenterY := scale * 0.55
	arcTopRel := arcCenterY - radius - thickness/2 - 10
	arcBottomRel := arcCenterY + thickness/2 + 2
	canvasH := int(arcBottomRel - arcTopRel)

	// If requested height differs from natural arc height, use requested height
	imgH := h
	if canvasH > imgH {
		imgH = canvasH
	}

	yOffset := int(-arcTopRel)

	img := ensureNRGBABounds(t.mImg, w, imgH)
	cy := float64(yOffset + int(arcCenterY))

	// Draw background arc
	t.drawArc(img, centerX, cy, radius, thickness+4, 180, 360, arcColor)

	// Draw zones (skipped when range is degenerate to avoid division by zero)
	if minVal != maxVal {
		for _, zone := range zones {
			zStart := 180 + (zone.Start-minVal)/(maxVal-minVal)*180
			zEnd := 180 + (zone.End-minVal)/(maxVal-minVal)*180
			if zStart < 180 {
				zStart = 180
			}
			if zEnd > 360 {
				zEnd = 360
			}
			t.drawArc(img, centerX, cy, radius, thickness, zStart, zEnd, zone.Color)
		}
	}

	// Draw needle
	if minVal != maxVal {
		needleAngle := 180 + (animValue-minVal)/(maxVal-minVal)*180
		needleLen := radius - thickness
		endX := centerX + math.Cos(math.Pi*needleAngle/180)*needleLen
		endY := cy + math.Sin(math.Pi*needleAngle/180)*needleLen
		t.drawLine(img, centerX, cy, endX, endY, 3, needleColor)
		t.drawCircle(img, endX, endY, 5, needleColor)
	}

	// Draw center circle
	t.drawCircle(img, centerX, cy, 8, needleColor)

	// Draw ticks
	if showTicks {
		for i := 0; i <= 10; i++ {
			angle := 180 + float64(i)*18.0
			isMajor := i%5 == 0
			tickLen := float64(5)
			if isMajor {
				tickLen = 10
			}
			innerR := radius + thickness/2 + 2
			outerR := innerR + tickLen
			x1 := centerX + math.Cos(math.Pi*angle/180)*innerR
			y1 := cy + math.Sin(math.Pi*angle/180)*innerR
			x2 := centerX + math.Cos(math.Pi*angle/180)*outerR
			y2 := cy + math.Sin(math.Pi*angle/180)*outerR
			t.drawLine(img, x1, y1, x2, y2, 1, needleColor)
		}
	}

	return img
}

// SetValue sets the current gauge value with smooth animation.
func (t *Tachometer) SetValue(value float64) {
	t.mMutex.RLock()
	minVal, maxVal := t.mMin, t.mMax
	t.mMutex.RUnlock()
	if value < minVal {
		value = minVal
	}
	if value > maxVal {
		value = maxVal
	}
	t.mMutex.Lock()
	t.mValue = value
	t.mMutex.Unlock()
	t.animateToValue()
}

// SetValueNoAnim sets the current gauge value without animation.
func (t *Tachometer) SetValueNoAnim(value float64) {
	t.mMutex.RLock()
	minVal, maxVal := t.mMin, t.mMax
	t.mMutex.RUnlock()
	if value < minVal {
		value = minVal
	}
	if value > maxVal {
		value = maxVal
	}
	t.mMutex.Lock()
	t.mValue = value
	t.mAnimValue = value
	t.mMutex.Unlock()
	t.Refresh()
}

// GetValue returns the current gauge value.
func (t *Tachometer) GetValue() float64 {
	t.mMutex.RLock()
	defer t.mMutex.RUnlock()
	return t.mValue
}

// SetRange sets the min/max range of the gauge.
func (t *Tachometer) SetRange(minVal, maxVal float64) {
	t.mMutex.Lock()
	t.mMin = minVal
	t.mMax = maxVal
	t.mMutex.Unlock()
	t.Refresh()
}

// SetTitle sets the gauge title.
func (t *Tachometer) SetTitle(title string) {
	t.mMutex.Lock()
	t.mTitle = title
	t.mMutex.Unlock()
	t.mTitleLabel.Text = title
	t.Refresh()
}

// SetUnit sets the unit suffix for the value label.
func (t *Tachometer) SetUnit(unit string) {
	t.mMutex.Lock()
	t.mUnit = unit
	t.mMutex.Unlock()
	t.Refresh()
}

// SetNeedleColor sets the needle color.
func (t *Tachometer) SetNeedleColor(c color.Color) {
	t.mMutex.Lock()
	t.mNeedleColor = c
	t.mMutex.Unlock()
	t.Refresh()
}

// SetArcThickness sets the arc thickness in pixels.
func (t *Tachometer) SetArcThickness(thickness float32) {
	t.mMutex.Lock()
	t.mArcThickness = thickness
	t.mMutex.Unlock()
	t.Refresh()
}

// AddZone adds a colored zone to the gauge.
func (t *Tachometer) AddZone(start, end float64, c color.Color) {
	t.mMutex.Lock()
	t.mZones = append(t.mZones, TachometerZone{Start: start, End: end, Color: c})
	t.mMutex.Unlock()
	t.Refresh()
}

// ClearZones removes all colored zones.
func (t *Tachometer) ClearZones() {
	t.mMutex.Lock()
	t.mZones = nil
	t.mMutex.Unlock()
	t.Refresh()
}

// SetShowTicks enables or disables tick marks.
func (t *Tachometer) SetShowTicks(show bool) {
	t.mMutex.Lock()
	t.mShowTicks = show
	t.mMutex.Unlock()
	t.Refresh()
}

// SetShowValue enables or disables the value label.
func (t *Tachometer) SetShowValue(show bool) {
	t.mMutex.Lock()
	t.mShowValue = show
	t.mMutex.Unlock()
	t.Refresh()
}

// SetPublisher sets the data publisher for receiving live updates.
func (t *Tachometer) SetPublisher(publisher dataconnector.DataPublisher) {
	if t.mPublisher != nil && t.mPublisher != publisher {
		t.mPublisher.RemoveListener(t)
	}
	t.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(t)
	}
}

// animateToValue starts a smooth animation from the current animated value to the target.
func (t *Tachometer) animateToValue() {
	t.mMutex.Lock()
	if t.mAnimation != nil {
		t.mAnimation.Stop()
	}
	startValue := t.mAnimValue
	targetValue := t.mValue
	t.mMutex.Unlock()

	anim := fyne.NewAnimation(300*time.Millisecond, func(v float32) {
		t.mMutex.Lock()
		t.mAnimValue = startValue + float64(v)*(targetValue-startValue)
		t.mMutex.Unlock()
		t.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	t.mMutex.Lock()
	t.mAnimation = anim
	t.mMutex.Unlock()
	anim.Start()
}

// NewDataReader is called by a DataPublisher when data is available.
func (t *Tachometer) NewDataReader() bool {
	if !t.IsListening() {
		return false
	}
	t.Refresh()
	return true
}

// MinSize returns the minimum size of the tachometer.
func (t *Tachometer) MinSize() fyne.Size {
	return fyne.NewSize(tachoMinWidth, tachoMinHeight)
}

// CreateRenderer returns a new renderer for the widget.
func (t *Tachometer) CreateRenderer() fyne.WidgetRenderer {
	r := &tachometerRenderer{
		widget:  t,
		objects: []fyne.CanvasObject{t.mBackground, t.mGaugeCanvas, t.mTitleLabel, t.mValueLabel},
	}
	r.Layout(t.Size())
	return r
}

// tachometerRenderer renders the Tachometer widget using canvas.Raster for pixel drawing.
type tachometerRenderer struct {
	widget  *Tachometer
	objects []fyne.CanvasObject
}

func (r *tachometerRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)

	r.widget.mMutex.RLock()
	showValue := r.widget.mShowValue
	thicknessF := float64(r.widget.mArcThickness)
	r.widget.mMutex.RUnlock()

	titlePad := theme.Size(theme.SizeNamePadding)

	// Title at top (clamped horizontally)
	titleSize := r.widget.mTitleLabel.MinSize()
	titleX := (size.Width - titleSize.Width) / 2
	if titleX < 0 {
		titleX = 0
	}
	if titleX+titleSize.Width > size.Width {
		titleX = size.Width - titleSize.Width
	}
	r.widget.mTitleLabel.Move(fyne.NewPos(titleX, titlePad))
	r.widget.mTitleLabel.Resize(titleSize)

	// Value label min size (for space budgeting)
	var valSize fyne.Size
	if showValue {
		valText := r.widget.valueString()
		r.widget.mValueLabel.Text = valText
		valSize = r.widget.mValueLabel.MinSize()
	}

	// Space budget: title + pad + gauge + pad + value must fit in size.Height
	// Available height for the gauge region (top of gauge to bottom of value area)
	valPad := float32(4)
	availGaugeH := size.Height - titlePad - titleSize.Height - titlePad - valSize.Height - valPad
	if availGaugeH < 20 {
		availGaugeH = 20
	}
	availW := float64(size.Width)

	// The arc geometry at a given scale S:
	//   radius = S * 0.35
	//   arcCenterY = S * 0.55
	//   arcTop = arcCenterY - radius - thickness/2 - 10
	//   arcBottom = arcCenterY + thickness/2 + 2
	//   gaugeH = arcBottom - arcTop = radius + thickness + 12
	//   totalH = gaugeH = S*0.35 + thickness + 12
	// We need totalH <= availGaugeH  =>  S <= (availGaugeH - thickness - 12) / 0.35
	// And also 2*(radius + tickLen) <= availW (gauge fits horizontally)
	//   S <= availW / (2 * (0.35 + 10/ S)) -- but tickLen is small, so S <= availW / 0.9 as margin
	thickness := thicknessF

	// Scale from height constraint
	scaleH := (float64(availGaugeH) - thickness - 12) / 0.35
	// Scale from width constraint: total gauge width = 2*(radius + thickness/2 + 10)
	//   = 2*(S*0.35 + thickness/2 + 10) must fit in availW
	//   => S <= (availW/2 - thickness/2 - 10) / 0.35
	scaleW := (availW/2.0 - thickness/2.0 - 10.0) / 0.35
	scale := math.Min(scaleH, scaleW)
	if scale <= 0 {
		scale = float64(tachoMinWidth)
	}

	// Compute arc geometry with chosen scale
	radius := scale * 0.35
	arcCenterY := scale * 0.55
	arcTopRel := arcCenterY - radius - thickness/2 - 10
	arcBottomRel := arcCenterY + thickness/2 + 2
	gaugeH := float32(arcBottomRel - arcTopRel)

	// Clamp gaugeH to available height
	if gaugeH > availGaugeH {
		gaugeH = availGaugeH
	}

	// Store scale for raster callback to use
	r.widget.mMutex.Lock()
	r.widget.mScale = scale
	r.widget.mMutex.Unlock()

	// Position gauge canvas below title
	gaugeTop := titleSize.Height + titlePad
	r.widget.mGaugeCanvas.Move(fyne.NewPos(0, gaugeTop))
	r.widget.mGaugeCanvas.Resize(fyne.NewSize(size.Width, gaugeH))

	// Value label - positioned below the needle pivot, overlaying the gauge canvas
	if showValue {
		r.widget.mValueLabel.Resize(valSize)

		// Arc center (needle pivot) position in widget coordinates
		arcCenterInCanvas := float32(-arcTopRel + arcCenterY)
		// Place label a small gap below the pivot so it doesn't overlap the needle
		needleGap := float32(6)
		valY := gaugeTop + arcCenterInCanvas + needleGap

		// Ensure label stays within widget bounds (don't spill below widget)
		labelBottom := valY + valSize.Height
		if labelBottom > size.Height {
			valY = size.Height - valSize.Height - 2
		}

		// Clamp label horizontally within widget bounds
		valX := (size.Width - valSize.Width) / 2
		if valX < 0 {
			valX = 0
		}
		if valX+valSize.Width > size.Width {
			valX = size.Width - valSize.Width
		}
		r.widget.mValueLabel.Move(fyne.NewPos(valX, valY))
	}
}

// drawArc draws a solid filled arc onto the image using bounding-box pixel scanning.
// This produces smooth results at any resolution (no visible line gaps).
func (t *Tachometer) drawArc(img *image.NRGBA, cx, cy, radius, thickness, startAngle, endAngle float64, c color.Color) {
	halfSW := thickness / 2
	innerR := radius - halfSW
	outerR := radius + halfSW
	innerSq := innerR * innerR
	outerSq := outerR * outerR

	bounds := img.Bounds()
	xMin := int(cx - outerR)
	xMax := int(cx + outerR)
	yMin := int(cy - outerR)
	yMax := int(cy + outerR)

	if xMin < bounds.Min.X {
		xMin = bounds.Min.X
	}
	if yMin < bounds.Min.Y {
		yMin = bounds.Min.Y
	}
	if xMax >= bounds.Max.X {
		xMax = bounds.Max.X - 1
	}
	if yMax >= bounds.Max.Y {
		yMax = bounds.Max.Y - 1
	}

	startRad := math.Pi * startAngle / 180
	endRad := math.Pi * endAngle / 180

	for y := yMin; y <= yMax; y++ {
		for x := xMin; x <= xMax; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			distSq := dx*dx + dy*dy

			if distSq >= innerSq && distSq <= outerSq {
				angle := math.Atan2(dy, dx)
				// Normalize to 0..2π
				if angle < 0 {
					angle += 2 * math.Pi
				}
				if t.angleInArc(angle, startRad, endRad) {
					img.Set(x, y, c)
				}
			}
		}
	}
}

// angleInArc checks if angle (in radians, 0..2π) falls within [start, end].
func (t *Tachometer) angleInArc(angle, start, end float64) bool {
	if start < end {
		return angle >= start && angle <= end
	}
	// Wraps around 2π
	return angle >= start || angle <= end
}

// drawLine draws a line using Bresenham-like approach.
func (t *Tachometer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, width float64, c color.Color) {
	dx := math.Abs(x2 - x1)
	dy := math.Abs(y2 - y1)
	steps := int(math.Max(dx, dy))
	if steps == 0 {
		t.setPixel(img, x1, y1, c)
		return
	}
	for i := 0; i <= steps; i++ {
		frac := float64(i) / float64(steps)
		x := x1 + (x2-x1)*frac
		y := y1 + (y2-y1)*frac
		for wx := -width / 2; wx <= width/2; wx++ {
			for wy := -width / 2; wy <= width/2; wy++ {
				t.setPixel(img, x+float64(wx), y+float64(wy), c)
			}
		}
	}
}

// drawCircle draws a filled circle.
func (t *Tachometer) drawCircle(img *image.NRGBA, cx, cy, radius float64, c color.Color) {
	for x := -radius; x <= radius; x++ {
		for y := -radius; y <= radius; y++ {
			if x*x+y*y <= radius*radius {
				t.setPixel(img, cx+x, cy+y, c)
			}
		}
	}
}

// setPixel sets a single pixel in the image with bounds checking.
func (t *Tachometer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	ix := int(x)
	iy := int(y)
	bounds := img.Bounds()
	if ix >= bounds.Min.X && ix < bounds.Max.X && iy >= bounds.Min.Y && iy < bounds.Max.Y {
		img.Set(ix, iy, c)
	}
}

func (r *tachometerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(tachoMinWidth, tachoMinHeight)
}

func (r *tachometerRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mGaugeCanvas.Refresh()
	r.widget.mTitleLabel.Refresh()
	r.widget.mValueLabel.Refresh()
	r.Layout(r.widget.Size())
}

func (r *tachometerRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *tachometerRenderer) Destroy() {}

// valueString formats the current value with unit.
func (t *Tachometer) valueString() string {
	t.mMutex.RLock()
	showValue := t.mShowValue
	animValue := t.mAnimValue
	digits := t.mValueDigits
	unit := t.mUnit
	t.mMutex.RUnlock()
	if !showValue {
		return ""
	}
	result := strconv.FormatFloat(animValue, 'f', digits, 64)
	if unit != "" {
		result += unit
	}
	return result
}

var _ desktop.Hoverable = (*Tachometer)(nil)

// MouseIn is called when the mouse enters the widget.
func (t *Tachometer) MouseIn(*desktop.MouseEvent) {}

// MouseOut is called when the mouse leaves the widget.
func (t *Tachometer) MouseOut() {}

// MouseMoved is called when the mouse moves over the widget.
func (t *Tachometer) MouseMoved(*desktop.MouseEvent) {}

// Refresh refreshes the widget.
func (t *Tachometer) Refresh() {
	t.BaseWidget.Refresh()
}

// StopListening stops receiving data updates.
func (t *Tachometer) StopListening() {
	t.DataListenerBase.StopListening()
}
