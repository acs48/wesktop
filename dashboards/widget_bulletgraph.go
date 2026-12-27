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

// BulletZone represents a qualitative range band on the bullet graph.
type BulletZone struct {
	From  float64     // Start of the zone
	To    float64     // End of the zone
	Color color.Color // Fill color for this zone
	Label string      // Optional label
}

// BulletMarker represents a comparative marker on the bullet graph.
type BulletMarker struct {
	Value float64     // Marker position
	Color color.Color // Marker line color
	Width float64     // Line width in pixels
	Style BulletStyle // Line style
}

// BulletStyle defines the visual style of a marker.
type BulletStyle int

// BulletStyle values.
const (
	BulletStyleLine    BulletStyle = iota // Solid vertical line
	BulletStyleBar                        // Horizontal bar/block
	BulletStyleDiamond                    // Diamond shape
)

// BulletGraph is a compact horizontal performance indicator.
// Shows a primary measure against qualitative range bands and an optional comparative marker.
// Ideal for dashboards where space is limited.
type BulletGraph struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mPublisher dataconnector.DataPublisher

	mTitle         string
	mValue         float64
	mTarget        float64      // Comparative target (0 = hidden)
	mMin           float64      // Scale minimum
	mMax           float64      // Scale maximum
	mZones         []BulletZone // Qualitative range bands
	mUnit          string       // Unit suffix
	mShowValue     bool         // Show current value label
	mShowTarget    bool         // Show target marker
	mShowTicks     bool         // Show tick marks
	mTickCount     int          // Number of tick marks
	mBarHeight     float64      // Height of the value bar in pixels
	mValueColor    color.Color  // Color of the value bar
	mTargetColor   color.Color  // Color of the target marker
	mLabelColor    color.Color  // Color of labels/ticks
	mTitleColor    color.Color  // Color of the title
	mDecimalPlaces int          // Decimal places for value label (-1 = auto/no trailing zeros)

	mAnimValue float64
	mAnimation *fyne.Animation
	mAnimMutex sync.Mutex

	mRenderer *bulletGraphRenderer // Stored renderer reference for animations

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mBulletImg  *image.NRGBA

	mTitleLabel *canvas.Text
	mValueLabel *canvas.Text
	mValueBG    *canvas.Rectangle // Semi-transparent background behind the value label
	mTickLabels []*canvas.Text
}

// NewBulletGraph creates a new BulletGraph widget.
func NewBulletGraph(title string, minVal, maxVal, currentVal float64) *BulletGraph {
	b := &BulletGraph{
		mTitle:         title,
		mMin:           minVal,
		mMax:           maxVal,
		mValue:         currentVal,
		mAnimValue:     currentVal,
		mShowValue:     true,
		mShowTarget:    false,
		mShowTicks:     true,
		mTickCount:     5,
		mBarHeight:     16,
		mValueColor:    color.NRGBA{R: 70, G: 130, B: 180, A: 255},
		mTargetColor:   color.NRGBA{R: 220, G: 50, B: 50, A: 255},
		mLabelColor:    theme.Color(theme.ColorNameForeground),
		mTitleColor:    theme.Color(theme.ColorNameForeground),
		mDecimalPlaces: 0,
	}

	b.mBackground = canvas.NewRectangle(color.Transparent)
	b.mBulletImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	b.mCanvas = canvas.NewRaster(NewScalingRasterSource(&b.mBulletImg))

	b.mTitleLabel = canvas.NewText("", b.mTitleColor)
	b.mTitleLabel.TextSize = 14
	b.mValueLabel = canvas.NewText("", b.mLabelColor)
	b.mValueLabel.TextSize = 12
	b.mValueBG = canvas.NewRectangle(color.NRGBA{R: 30, G: 30, B: 30, A: 170})
	b.mValueBG.Hide()
	b.mTickLabels = make([]*canvas.Text, 0, 8)

	b.ExtendBaseWidget(b)
	return b
}

// SetValue sets the current value.
func (b *BulletGraph) SetValue(v float64) {
	b.mValue = v
	b.animateToValue()
}

// GetValue returns the current value.
func (b *BulletGraph) GetValue() float64 {
	return b.mValue
}

// SetTarget sets the comparative target value.
func (b *BulletGraph) SetTarget(v float64) {
	b.mTarget = v
	b.mShowTarget = true
	b.Refresh()
}

// SetTitle sets the title label.
func (b *BulletGraph) SetTitle(title string) {
	b.mTitle = title
	b.Refresh()
}

// SetRange sets the min/max scale range.
func (b *BulletGraph) SetRange(minVal, maxVal float64) {
	b.mMin = minVal
	b.mMax = maxVal
	b.Refresh()
}

// SetUnit sets the unit suffix for the value display.
func (b *BulletGraph) SetUnit(unit string) {
	b.mUnit = unit
	b.Refresh()
}

// SetZones sets the qualitative range zones.
// Empty or nil slices are accepted - the widget will render without zones.
func (b *BulletGraph) SetZones(zones []BulletZone) {
	b.mZones = zones
	b.Refresh()
}

// AddZone adds a qualitative range zone.
func (b *BulletGraph) AddZone(from, to float64, c color.Color) {
	b.mZones = append(b.mZones, BulletZone{From: from, To: to, Color: c})
	b.Refresh()
}

// SetBarHeight sets the height of the value bar in pixels.
func (b *BulletGraph) SetBarHeight(h float64) {
	b.mBarHeight = h
	b.Refresh()
}

// SetValueColor sets the color of the value bar.
func (b *BulletGraph) SetValueColor(c color.Color) {
	b.mValueColor = c
	b.Refresh()
}

// SetTargetColor sets the color of the target marker.
func (b *BulletGraph) SetTargetColor(c color.Color) {
	b.mTargetColor = c
	b.Refresh()
}

// SetShowValue toggles the value label.
func (b *BulletGraph) SetShowValue(show bool) {
	b.mShowValue = show
	b.Refresh()
}

// SetShowTarget toggles the target marker.
func (b *BulletGraph) SetShowTarget(show bool) {
	b.mShowTarget = show
	b.Refresh()
}

// SetShowTicks toggles the tick marks.
func (b *BulletGraph) SetShowTicks(show bool) {
	b.mShowTicks = show
	b.Refresh()
}

// SetTickCount sets the number of tick marks.
// Values <= 0 will be treated as 0 (no ticks rendered).
func (b *BulletGraph) SetTickCount(n int) {
	b.mTickCount = n
	b.Refresh()
}

// SetDecimalPlaces sets the number of decimal places for the value label.
// Use -1 for automatic (no trailing zeros), 0 for integers, or a positive
// number. Values below -1 are clamped to -1.
func (b *BulletGraph) SetDecimalPlaces(n int) {
	if n < -1 {
		n = -1
	}
	b.mDecimalPlaces = n
	b.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (b *BulletGraph) SetPublisher(publisher dataconnector.DataPublisher) {
	if b.mPublisher != nil && b.mPublisher != publisher {
		b.mPublisher.RemoveListener(b)
	}
	b.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(b)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (b *BulletGraph) NewDataReader() bool {
	if !b.IsListening() {
		return false
	}
	b.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (b *BulletGraph) StopListening() {
	b.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (b *BulletGraph) MinSize() fyne.Size {
	return fyne.NewSize(200, 70)
}

// CreateRenderer returns the renderer.
func (b *BulletGraph) CreateRenderer() fyne.WidgetRenderer {
	r := &bulletGraphRenderer{
		widget:  b,
		objects: []fyne.CanvasObject{b.mBackground, b.mCanvas, b.mTitleLabel, b.mValueBG, b.mValueLabel},
	}
	b.mRenderer = r
	return r
}

// bulletGraphRenderer renders the BulletGraph widget.
type bulletGraphRenderer struct {
	widget  *BulletGraph
	objects []fyne.CanvasObject
}

func (r *bulletGraphRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *bulletGraphRenderer) render(size fyne.Size) {
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(r.widget.mBulletImg, w, h)

	// Layout constants - well-spaced to avoid text overlap
	paddingLeft := 10.0
	paddingRight := 10.0
	barHeight := r.widget.mBarHeight
	if barHeight <= 0 {
		barHeight = 16
	}

	// Bar row: start below title with gap
	barY := 30.0

	// Tick row: below bar with gap
	tickY := barY + barHeight + 6.0

	barLeft := paddingLeft
	barRight := float64(w) - paddingRight
	barWidth := barRight - barLeft
	if barWidth <= 0 {
		barWidth = float64(w) - 20
		barRight = barLeft + barWidth
	}

	scaleRange := r.widget.mMax - r.widget.mMin
	if scaleRange <= 0 {
		scaleRange = 1
	}

	// Background zones - safe iteration over potentially empty slice
	for _, zone := range r.widget.mZones {
		x1 := barLeft + (zone.From-r.widget.mMin)/scaleRange*barWidth
		x2 := barLeft + (zone.To-r.widget.mMin)/scaleRange*barWidth
		if x1 < barLeft {
			x1 = barLeft
		}
		if x2 > barRight {
			x2 = barRight
		}
		if x2 > x1 {
			r.fillRect(img, x1, barY, x2-x1, barHeight, zone.Color)
		}
	}

	// Value bar (animated)
	animVal := r.widget.mAnimValue
	clampedVal := animVal
	if clampedVal < r.widget.mMin {
		clampedVal = r.widget.mMin
	}
	if clampedVal > r.widget.mMax {
		clampedVal = r.widget.mMax
	}
	valueWidth := (clampedVal - r.widget.mMin) / scaleRange * barWidth
	if valueWidth < 0 {
		valueWidth = 0
	}
	if valueWidth > 0 {
		// Draw the value bar slightly taller than the zones so it stands out.
		valBarInset := float64(2)
		r.fillRect(img, barLeft, barY-valBarInset, valueWidth, barHeight+valBarInset*2, r.widget.mValueColor)
		// Draw rhombus marker at the end of the value bar
		rhombusX := barLeft + valueWidth
		rhombusY := barY + barHeight/2
		rhombusSize := barHeight/2 + 2
		r.drawRhombus(img, rhombusX, rhombusY, rhombusSize, r.widget.mValueColor)
	}

	// Target marker
	if r.widget.mShowTarget && r.widget.mTarget != 0 {
		targetX := barLeft + (r.widget.mTarget-r.widget.mMin)/scaleRange*barWidth
		if targetX >= barLeft && targetX <= barRight {
			r.drawLine(img, targetX, barY-3, targetX, barY+barHeight+3, 2, r.widget.mTargetColor)
		}
	}

	// Ticks and labels - safe handling of tickCount
	tickCount := r.widget.mTickCount
	if tickCount <= 0 {
		tickCount = 5
	}
	r.positionLabels(barLeft, barWidth, barHeight, barY, tickY, tickCount, scaleRange, valueWidth)

	r.widget.mBulletImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// positionLabels positions the title, tick and value labels as Fyne text objects
// for native Unicode support.
func (r *bulletGraphRenderer) positionLabels(barLeft, barWidth, barHeight, barY, tickY float64, tickCount int, scaleRange, valueWidth float64) {
	b := r.widget
	labelH := float32(16)

	// Title
	if b.mTitle != "" {
		b.mTitleLabel.Text = b.mTitle
		b.mTitleLabel.Color = b.mTitleColor
		b.mTitleLabel.Resize(fyne.NewSize(float32(barWidth), labelH))
		b.mTitleLabel.Move(fyne.NewPos(float32(barLeft), float32(0)))
	} else {
		b.mTitleLabel.Text = ""
	}

	// Tick labels
	for len(b.mTickLabels) < tickCount+1 {
		txt := canvas.NewText("", b.mLabelColor)
		txt.TextSize = 12
		txt.Alignment = fyne.TextAlignCenter
		b.mTickLabels = append(b.mTickLabels, txt)
	}
	for i := 0; i <= tickCount && i < len(b.mTickLabels); i++ {
		fraction := float64(i) / float64(tickCount)
		tickX := barLeft + fraction*barWidth
		tickVal := b.mMin + fraction*scaleRange
		label := strconv.FormatFloat(math.Round(tickVal*100)/100, 'f', -1, 64)
		txt := b.mTickLabels[i]
		txt.Text = label
		txt.Color = b.mLabelColor
		txt.Resize(fyne.NewSize(60, 16))
		txt.Move(fyne.NewPos(float32(tickX-30), float32(tickY)))
	}
	for i := tickCount + 1; i < len(b.mTickLabels); i++ {
		b.mTickLabels[i].Text = ""
	}

	// Current value label
	if b.mShowValue {
		valueLabel := strconv.FormatFloat(b.mAnimValue, 'f', b.mDecimalPlaces, 64)
		if b.mUnit != "" {
			valueLabel += b.mUnit
		}
		b.mValueLabel.Text = valueLabel
		b.mValueLabel.Color = b.mLabelColor
		lblW := b.mValueLabel.MinSize().Width
		lblH := b.mValueLabel.MinSize().Height
		if lblH > labelH {
			lblH = labelH
		}
		// Vertically center the label on the value bar (with a slight nudge down)
		// and place it at the right end, inside the progress bar.
		barCenterY := barY + barHeight/2
		labelY := barCenterY - float64(labelH)/2 + 1
		labelX := barLeft + valueWidth - float64(lblW) - 20
		if labelX < barLeft {
			labelX = barLeft
		}
		b.mValueLabel.Resize(fyne.NewSize(lblW, labelH))
		b.mValueLabel.Move(fyne.NewPos(float32(labelX), float32(labelY)))

		b.mValueBG.Resize(fyne.NewSize(lblW+8, lblH))
		b.mValueBG.Move(fyne.NewPos(float32(labelX-4), float32(barCenterY-float64(lblH)/2+1)))
		b.mValueBG.Show()
	} else {
		b.mValueLabel.Text = ""
		b.mValueBG.Hide()
	}
}

// fillRect fills a rectangle.
func (r *bulletGraphRenderer) fillRect(img *image.NRGBA, x, y, w, h float64, c color.Color) {
	fillRectPx(img, x, y, w, h, c)
}

// drawLine draws a vertical or horizontal line.
func (r *bulletGraphRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float64, width float64, c color.Color) {
	drawLinePx(img, x1, y1, x2, y2, width, c)
}

// drawRhombus draws a filled diamond/rhombus shape centered at (cx,cy) with given size.
// Handles zero-size safely to prevent division by zero.
func (r *bulletGraphRenderer) drawRhombus(img *image.NRGBA, cx, cy, size float64, c color.Color) {
	if size <= 0 {
		return
	}
	for y := -size; y <= size; y++ {
		fraction := float64(y) / size
		halfWidth := size * (1 - math.Abs(fraction))
		for x := -halfWidth; x <= halfWidth; x++ {
			r.setPixel(img, cx+x, cy+y, c)
		}
	}
}

// setPixel sets a single pixel with bounds checking.
func (r *bulletGraphRenderer) setPixel(img *image.NRGBA, x, y float64, c color.Color) {
	setPixelPx(img, x, y, c)
}

func (r *bulletGraphRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 70)
}

func (r *bulletGraphRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *bulletGraphRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(r.widget.mTickLabels))
	objs = append(objs, r.objects...)
	for _, txt := range r.widget.mTickLabels {
		objs = append(objs, txt)
	}
	return objs
}

func (r *bulletGraphRenderer) Destroy() {}

// animateToValue animates the value bar to the target value.
func (b *BulletGraph) animateToValue() {
	b.mAnimMutex.Lock()
	if b.mAnimation != nil {
		b.mAnimation.Stop()
	}
	startVal := b.mAnimValue
	targetVal := b.mValue
	br := b.mRenderer // Use stored renderer reference
	b.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(300*time.Millisecond, func(v float32) {
		b.mAnimMutex.Lock()
		b.mAnimValue = startVal + float64(v)*(targetVal-startVal)
		b.mAnimMutex.Unlock()
		if br != nil {
			br.Layout(b.Size())
			b.mCanvas.Refresh()
		}
	})
	anim.Curve = fyne.AnimationEaseOut

	b.mAnimMutex.Lock()
	b.mAnimation = anim
	b.mAnimMutex.Unlock()
	anim.Start()
}

// Refresh refreshes the widget.
func (b *BulletGraph) Refresh() {
	b.BaseWidget.Refresh()
}
