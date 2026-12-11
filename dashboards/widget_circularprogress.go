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
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// CircularProgress is a ring-style progress gauge with a percentage value displayed in the center.
type CircularProgress struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mValue     float64
	mMin       float64
	mMax       float64
	mPublisher dataconnector.DataPublisher

	mRingColor      color.Color
	mTrackColor     color.Color
	mCenterColor    color.Color
	mZoneColors     []TachometerZone
	mStrokeWidth    float32
	mShowPercentage bool
	mUnit           string
	mTitle          string
	mShowTitle      bool

	mAnimValue float64
	mAnimation *fyne.Animation
	mAnimMutex sync.Mutex

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mCenterImg  *image.NRGBA

	mTitleLabel *canvas.Text
	mValueLabel *canvas.Text
}

// NewCircularProgress creates a new CircularProgress gauge.
func NewCircularProgress(min, max, value float64) *CircularProgress {
	c := &CircularProgress{
		mMin:            min,
		mMax:            max,
		mValue:          value,
		mAnimValue:      min,
		mRingColor:      theme.Color(theme.ColorNamePrimary),
		mTrackColor:     theme.Color(theme.ColorNameInputBorder),
		mCenterColor:    theme.Color(theme.ColorNameForeground),
		mStrokeWidth:    12,
		mShowPercentage: true,
	}

	c.mBackground = canvas.NewRectangle(color.Transparent)
	c.mCenterImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	c.mCanvas = canvas.NewRaster(NewScalingRasterSource(&c.mCenterImg))

	c.mTitleLabel = canvas.NewText("", c.mCenterColor)
	c.mTitleLabel.TextSize = 12
	c.mTitleLabel.Alignment = fyne.TextAlignCenter
	c.mValueLabel = canvas.NewText("", c.mCenterColor)
	c.mValueLabel.TextSize = 16
	c.mValueLabel.Alignment = fyne.TextAlignCenter
	c.mValueLabel.TextStyle = fyne.TextStyle{Bold: true}

	c.ExtendBaseWidget(c)

	c.mAnimValue = min
	go func() {
		time.Sleep(100 * time.Millisecond)
		c.SetValue(value)
	}()

	return c
}

// SetValue sets the gauge value and animates smoothly.
func (c *CircularProgress) SetValue(v float64) {
	if v < c.mMin {
		v = c.mMin
	}
	if v > c.mMax {
		v = c.mMax
	}
	c.mValue = v

	c.mAnimMutex.Lock()
	if c.mAnimation != nil {
		c.mAnimation.Stop()
	}
	start := c.mAnimValue
	c.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(500*time.Millisecond, func(val float32) {
		c.mAnimMutex.Lock()
		c.mAnimValue = start + float64(val)*(v-start)
		c.mAnimMutex.Unlock()
		c.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	c.mAnimMutex.Lock()
	c.mAnimation = anim
	c.mAnimMutex.Unlock()
	anim.Start()
}

// GetValue returns the current target value.
func (c *CircularProgress) GetValue() float64 {
	return c.mValue
}

// SetMin sets the minimum value of the range.
func (c *CircularProgress) SetMin(v float64) {
	c.mMin = v
	c.Refresh()
}

// SetMax sets the maximum value of the range.
func (c *CircularProgress) SetMax(v float64) {
	c.mMax = v
	c.Refresh()
}

// SetRange sets the min and max values.
func (c *CircularProgress) SetRange(min, max float64) {
	c.mMin = min
	c.mMax = max
	c.Refresh()
}

// SetRingColor sets the primary ring color.
func (c *CircularProgress) SetRingColor(clr color.Color) {
	c.mRingColor = clr
	c.Refresh()
}

// SetTrackColor sets the background track color.
func (c *CircularProgress) SetTrackColor(clr color.Color) {
	c.mTrackColor = clr
	c.Refresh()
}

// SetCenterColor sets the center text color.
func (c *CircularProgress) SetCenterColor(clr color.Color) {
	c.mCenterColor = clr
	c.Refresh()
}

// SetStrokeWidth sets the ring stroke width in pixels.
func (c *CircularProgress) SetStrokeWidth(w float32) {
	c.mStrokeWidth = w
	c.Refresh()
}

// SetShowPercentage toggles the percentage text in the center.
func (c *CircularProgress) SetShowPercentage(show bool) {
	c.mShowPercentage = show
	c.Refresh()
}

// SetUnit sets the unit suffix for the center value.
func (c *CircularProgress) SetUnit(unit string) {
	c.mUnit = unit
	c.Refresh()
}

// SetTitle sets the title above the ring.
func (c *CircularProgress) SetTitle(title string) {
	c.mTitle = title
	c.mShowTitle = title != ""
	c.Refresh()
}

// AddZone adds a color zone for a value range.
func (c *CircularProgress) AddZone(start, end float64, clr color.Color) {
	c.mZoneColors = append(c.mZoneColors, TachometerZone{
		Start: start,
		End:   end,
		Color: clr,
	})
	c.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (c *CircularProgress) SetPublisher(publisher dataconnector.DataPublisher) {
	if c.mPublisher != nil && c.mPublisher != publisher {
		c.mPublisher.RemoveListener(c)
	}
	c.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(c)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (c *CircularProgress) NewDataReader() bool {
	if !c.IsListening() {
		return false
	}
	c.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (c *CircularProgress) StopListening() {
	c.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (c *CircularProgress) MinSize() fyne.Size {
	return fyne.NewSize(100, 100)
}

// CreateRenderer returns the renderer.
func (c *CircularProgress) CreateRenderer() fyne.WidgetRenderer {
	return &circularProgressRenderer{
		widget:  c,
		objects: []fyne.CanvasObject{c.mBackground, c.mCanvas, c.mTitleLabel, c.mValueLabel},
	}
}

// circularProgressRenderer renders the CircularProgress widget.
type circularProgressRenderer struct {
	widget  *CircularProgress
	objects []fyne.CanvasObject
}

func (r *circularProgressRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *circularProgressRenderer) render(size fyne.Size) {
	c := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(c.mCenterImg, w, h)

	cx := float64(w) / 2
	cy := float64(h) / 2

	radius := float64(w)
	if float64(h) < radius {
		radius = float64(h)
	}
	radius /= 2
	sw := float64(c.mStrokeWidth)
	radius -= sw / 2

	if radius < 5 {
		radius = 5
	}

	titleOffset := 0.0
	if c.mShowTitle {
		titleOffset = 20
		cy += titleOffset * 0.3
		radius -= titleOffset * 0.3
	}

	rangeVal := c.mMax - c.mMin
	if rangeVal == 0 {
		rangeVal = 1
	}

	ringClr := c.mRingColor
	c.mAnimMutex.Lock()
	currentVal := c.mAnimValue
	c.mAnimMutex.Unlock()

	for _, z := range c.mZoneColors {
		if currentVal >= z.Start && currentVal <= z.End {
			ringClr = z.Color
			break
		}
	}

	r.drawArc(img, cx, cy, radius, sw, 0, 1.0, c.mTrackColor)

	fraction := (currentVal - c.mMin) / rangeVal
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	r.drawArc(img, cx, cy, radius, sw, 0, fraction, ringClr)

	if c.mShowTitle {
		c.mTitleLabel.Text = c.mTitle
		c.mTitleLabel.Color = c.mCenterColor
		c.mTitleLabel.Resize(fyne.NewSize(float32(w), 20))
		c.mTitleLabel.Move(fyne.NewPos(0, float32(cy-radius)-28))
	} else {
		c.mTitleLabel.Text = ""
	}

	if c.mShowPercentage {
		pct := int(fraction * 100)
		text := strconv.Itoa(pct) + "%"
		if c.mUnit != "" {
			text = strconv.FormatFloat(currentVal, 'f', 1, 64) + c.mUnit
		}
		c.mValueLabel.Text = text
		c.mValueLabel.Color = c.mCenterColor
		c.mValueLabel.Resize(fyne.NewSize(float32(w), 24))
		// Center the value label vertically on the circle center. `cy` is already
		// shifted down when a title is shown, so this keeps the value dead center.
		c.mValueLabel.Move(fyne.NewPos(0, float32(cy-12)))
	} else {
		c.mValueLabel.Text = ""
	}

	c.mCenterImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

func (r *circularProgressRenderer) drawArc(img *image.NRGBA, cx, cy, radius, strokeWidth, startFrac, endFrac float64, c color.Color) {
	totalSweep := 3.0 / 4.0 * 2 * math.Pi
	startAngle := -math.Pi / 2.0

	actualStart := startAngle + startFrac*totalSweep
	actualEnd := startAngle + endFrac*totalSweep

	halfSW := strokeWidth / 2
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

	for y := yMin; y <= yMax; y++ {
		for x := xMin; x <= xMax; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			distSq := dx*dx + dy*dy

			if distSq >= innerSq && distSq <= outerSq {
				angle := math.Atan2(dy, dx)
				if r.angleInArc(angle, actualStart, actualEnd) {
					r.setPixel(img, float64(x), float64(y), c)
				}
			}
		}
	}
}

func (r *circularProgressRenderer) angleInArc(angle, startAngle, endAngle float64) bool {
	norm := func(a float64) float64 {
		a = math.Remainder(a, 2*math.Pi)
		if a < 0 {
			a += 2 * math.Pi
		}
		return a
	}

	a := norm(angle)
	s := norm(startAngle)
	e := norm(endAngle)

	if s < e {
		return a >= s && a <= e
	}
	return a >= s || a <= e
}

func (r *circularProgressRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *circularProgressRenderer) MinSize() fyne.Size {
	return fyne.NewSize(100, 100)
}

func (r *circularProgressRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *circularProgressRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *circularProgressRenderer) Destroy() {}

// Refresh refreshes the widget.
func (c *CircularProgress) Refresh() {
	c.BaseWidget.Refresh()
}
