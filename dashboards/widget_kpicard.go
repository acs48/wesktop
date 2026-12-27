// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package dashboards

import (
	"fmt"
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

// KPITrend indicates the direction of change for the delta.
type KPITrend int

// KPITrend values.
const (
	KPITrendUp      KPITrend = iota // ↑ positive or neutral increase
	KPITrendDown                    // ↓ negative or neutral decrease
	KPITrendNeutral                 // → no significant change
)

// trendArrow characters.
const (
	trendUpArrow    = "+"
	trendDownArrow  = "-"
	trendNeutralStr = "="
)

// KPICard is a summary metric card showing a large value, optional delta indicator,
// optional trend sparkline, and status coloring. Commonly used as a top-row tile
// in dashboards.
type KPICard struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mTitle       string
	mValue       float64
	mValueFormat string
	mValueUnit   string

	mDelta     float64
	mDeltaType DeltaType
	mTrend     KPITrend

	mPositiveColor color.Color
	mNegativeColor color.Color
	mNeutralColor  color.Color
	mTitleColor    color.Color
	mValueColor    color.Color
	mBgColor       color.Color
	mBorderColor   color.Color

	mShowDelta     bool
	mShowTrend     bool
	mShowBorder    bool
	mShowSparkline bool

	mSparklineData []float64
	mSparklineMode SparkLineMode
	mSparklineClr  color.Color

	mPublisher dataconnector.DataPublisher

	mAnimValue          float64
	mAnimDelta          float64
	mAnimDeltaStart     float64
	mAnimDeltaTarget    float64
	mAnimation          *fyne.Animation
	mAnimMutex          sync.Mutex
	mLastAnimValueStart float64
	mLastAnimValueEnd   float64

	mBackground *canvas.Rectangle
	mCanvas     *canvas.Raster
	mImg        *image.NRGBA

	mTitleLabel *canvas.Text
	mValueLabel *canvas.Text
	mDeltaLabel *canvas.Text
}

// DeltaType indicates how the delta is displayed.
type DeltaType int

// DeltaType values.
const (
	DeltaTypeAbsolute DeltaType = iota
	DeltaTypePercentage
)

// NewKPICard creates a new KPI card widget.
func NewKPICard(title string, value float64) *KPICard {
	c := &KPICard{
		mTitle:         title,
		mValue:         value,
		mAnimValue:     value,
		mValueFormat:   "%.2f",
		mPositiveColor: theme.Color(theme.ColorNamePrimary),
		mNegativeColor: theme.Color(theme.ColorNameError),
		mNeutralColor:  theme.Color(theme.ColorNameForeground),
		mTitleColor:    theme.Color(theme.ColorNameForeground),
		mValueColor:    theme.Color(theme.ColorNameForeground),
		mBgColor:       theme.Color(theme.ColorNameBackground),
		mBorderColor:   theme.Color(theme.ColorNameInputBorder),
		mSparklineClr:  theme.Color(theme.ColorNamePrimary),
		mShowBorder:    true,
	}

	c.mBackground = canvas.NewRectangle(color.Transparent)
	c.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	c.mCanvas = canvas.NewRaster(NewScalingRasterSource(&c.mImg))

	c.mTitleLabel = canvas.NewText("", c.mTitleColor)
	c.mTitleLabel.TextSize = 13
	c.mValueLabel = canvas.NewText("", c.mValueColor)
	c.mValueLabel.TextSize = 20
	c.mValueLabel.TextStyle = fyne.TextStyle{Bold: true}
	c.mDeltaLabel = canvas.NewText("", c.mNeutralColor)
	c.mDeltaLabel.TextSize = 12

	c.ExtendBaseWidget(c)
	return c
}

// SetValue sets the main metric value and animates smoothly.
func (c *KPICard) SetValue(v float64) {
	c.mValue = v

	c.mAnimMutex.Lock()
	if c.mAnimation != nil {
		c.mAnimation.Stop()
	}
	start := c.mAnimValue
	c.mLastAnimValueStart = start
	c.mLastAnimValueEnd = v
	deltaStart := c.mAnimDelta
	deltaTarget := c.mAnimDeltaTarget
	c.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(400*time.Millisecond, func(val float32) {
		c.mAnimMutex.Lock()
		c.mAnimValue = start + float64(val)*(v-start)
		c.mAnimDelta = deltaStart + float64(val)*(deltaTarget-deltaStart)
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
func (c *KPICard) GetValue() float64 {
	return c.mValue
}

// SetTitle sets the card title.
func (c *KPICard) SetTitle(title string) {
	c.mTitle = title
	c.Refresh()
}

// SetTitleColor sets the title text color.
func (c *KPICard) SetTitleColor(clr color.Color) {
	c.mTitleColor = clr
	c.Refresh()
}

// SetValueColor sets the main value text color.
func (c *KPICard) SetValueColor(clr color.Color) {
	c.mValueColor = clr
	c.Refresh()
}

// SetValueFormat sets the format string (e.g., "%.0f", "%.1f").
func (c *KPICard) SetValueFormat(format string) {
	c.mValueFormat = format
	c.Refresh()
}

// SetValueUnit sets the unit suffix (e.g., "k", "%", "ms").
func (c *KPICard) SetValueUnit(unit string) {
	c.mValueUnit = unit
	c.Refresh()
}

// SetDelta sets the delta value and trend direction.
func (c *KPICard) SetDelta(delta float64, trend KPITrend) {
	c.mDelta = delta
	c.mTrend = trend
	c.mShowDelta = true
	c.mShowTrend = true

	c.mAnimMutex.Lock()
	c.mAnimDeltaStart = c.mAnimDelta
	c.mAnimDeltaTarget = delta
	c.mAnimMutex.Unlock()

	// If there's already a value animation running, the delta is animated together.
	// Otherwise start a standalone delta animation.
	c.mAnimMutex.Lock()
	hasRunningAnim := c.mAnimation != nil
	c.mAnimMutex.Unlock()

	if !hasRunningAnim {
		deltaStart := c.mAnimDeltaStart
		target := c.mAnimDeltaTarget
		anim := fyne.NewAnimation(400*time.Millisecond, func(val float32) {
			c.mAnimMutex.Lock()
			c.mAnimDelta = deltaStart + float64(val)*(target-deltaStart)
			c.mAnimMutex.Unlock()
			c.Refresh()
		})
		anim.Curve = fyne.AnimationEaseOut
		c.mAnimMutex.Lock()
		c.mAnimation = anim
		c.mAnimMutex.Unlock()
		anim.Start()
	}
	c.Refresh()
}

// ClearDelta removes the delta indicator.
func (c *KPICard) ClearDelta() {
	c.mShowDelta = false
	c.mShowTrend = false
	c.mDelta = 0
	c.Refresh()
}

// SetDeltaType sets whether delta is absolute or percentage.
func (c *KPICard) SetDeltaType(t DeltaType) {
	c.mDeltaType = t
	c.Refresh()
}

// SetPositiveColor sets the color used when trend is Up.
func (c *KPICard) SetPositiveColor(clr color.Color) {
	c.mPositiveColor = clr
	c.Refresh()
}

// SetNegativeColor sets the color used when trend is Down.
func (c *KPICard) SetNegativeColor(clr color.Color) {
	c.mNegativeColor = clr
	c.Refresh()
}

// SetNeutralColor sets the color used when trend is Neutral.
func (c *KPICard) SetNeutralColor(clr color.Color) {
	c.mNeutralColor = clr
	c.Refresh()
}

// SetBgColor sets the card background color.
func (c *KPICard) SetBgColor(clr color.Color) {
	c.mBgColor = clr
	c.mBackground.FillColor = clr
	c.mBackground.Refresh()
	c.Refresh()
}

// SetBorderColor sets the border color.
func (c *KPICard) SetBorderColor(clr color.Color) {
	c.mBorderColor = clr
	c.Refresh()
}

// SetShowBorder toggles the card border.
func (c *KPICard) SetShowBorder(show bool) {
	c.mShowBorder = show
	c.Refresh()
}

// SetSparklineData sets the trend sparkline data and enables it.
func (c *KPICard) SetSparklineData(data []float64) {
	c.mSparklineData = data
	c.mShowSparkline = len(data) > 0
	c.Refresh()
}

// SetSparklineMode sets the sparkline rendering mode.
func (c *KPICard) SetSparklineMode(m SparkLineMode) {
	c.mSparklineMode = m
	c.Refresh()
}

// SetSparklineColor sets the sparkline line color.
func (c *KPICard) SetSparklineColor(clr color.Color) {
	c.mSparklineClr = clr
	c.Refresh()
}

// ClearSparkline removes the sparkline.
func (c *KPICard) ClearSparkline() {
	c.mShowSparkline = false
	c.mSparklineData = nil
	c.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (c *KPICard) SetPublisher(publisher dataconnector.DataPublisher) {
	if c.mPublisher != nil && c.mPublisher != publisher {
		c.mPublisher.RemoveListener(c)
	}
	c.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(c)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (c *KPICard) NewDataReader() bool {
	if !c.IsListening() {
		return false
	}
	c.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (c *KPICard) StopListening() {
	c.DataListenerBase.StopListening()
}

// MinSize returns the minimum size.
func (c *KPICard) MinSize() fyne.Size {
	return fyne.NewSize(150, 100)
}

// CreateRenderer returns the renderer.
func (c *KPICard) CreateRenderer() fyne.WidgetRenderer {
	return &kpiCardRenderer{
		widget:  c,
		objects: []fyne.CanvasObject{c.mBackground, c.mCanvas, c.mTitleLabel, c.mValueLabel, c.mDeltaLabel},
	}
}

// kpiCardRenderer renders the KPICard widget.
type kpiCardRenderer struct {
	widget  *KPICard
	objects []fyne.CanvasObject
}

func (r *kpiCardRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *kpiCardRenderer) render(size fyne.Size) {
	c := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 {
		return
	}

	img := ensureNRGBABounds(c.mImg, w, h)

	pad := float32(12)
	innerX := pad
	innerW := float32(w) - pad*2
	innerH := float32(h) - pad*2

	if innerW <= 0 || innerH <= 0 {
		c.mImg = img
		return
	}

	y := innerX // start y = pad

	// Draw border
	if c.mShowBorder {
		r.drawBorder(img, pad/2, pad/2, float32(w)-pad, float32(h)-pad, float32(4), float32(1), c.mBorderColor)
	}

	// Title
	titleY := y + 4
	c.mTitleLabel.Text = c.mTitle
	c.mTitleLabel.Color = c.mTitleColor
	c.mTitleLabel.Resize(fyne.NewSize(innerW, 18))
	c.mTitleLabel.Move(fyne.NewPos(innerX, titleY))
	y = titleY + 16 // gap after title

	// Determine value color from trend
	valueClr := c.mValueColor
	if c.mShowTrend {
		switch c.mTrend {
		case KPITrendUp:
			valueClr = c.mPositiveColor
		case KPITrendDown:
			valueClr = c.mNegativeColor
		}
	}

	// Main value
	c.mAnimMutex.Lock()
	currentVal := c.mAnimValue
	currentDelta := c.mAnimDelta
	c.mAnimMutex.Unlock()

	valueStr := r.formatValue(currentVal, c.mValueFormat)
	if c.mValueUnit != "" {
		valueStr += c.mValueUnit
	}

	// Value font size – scale with card height
	valueFontSize := float32(math.Max(20, float64(h)*0.25))

	// If sparkline is shown, reserve space on the right
	sparkW := float32(0)
	if c.mShowSparkline && len(c.mSparklineData) > 0 {
		sparkW = innerW * 0.35
		innerW -= sparkW + 8
	}

	c.mValueLabel.Text = valueStr
	c.mValueLabel.Color = valueClr
	c.mValueLabel.TextSize = valueFontSize
	c.mValueLabel.Resize(fyne.NewSize(innerW, valueFontSize+6))
	c.mValueLabel.Move(fyne.NewPos(innerX, y))

	// Delta row
	deltaY := y + valueFontSize + 8
	if c.mShowDelta {
		deltaStr := ""
		deltaClr := c.mNeutralColor

		switch c.mTrend {
		case KPITrendUp:
			deltaClr = c.mPositiveColor
			deltaStr = trendUpArrow + " " + strconv.FormatFloat(currentDelta, 'f', 1, 64)
		case KPITrendDown:
			deltaClr = c.mNegativeColor
			deltaStr = trendDownArrow + " " + strconv.FormatFloat(currentDelta, 'f', 1, 64)
		default:
			deltaStr = trendNeutralStr + " " + strconv.FormatFloat(currentDelta, 'f', 1, 64)
		}

		if c.mDeltaType == DeltaTypePercentage {
			deltaStr += "%"
		}

		c.mDeltaLabel.Text = deltaStr
		c.mDeltaLabel.Color = deltaClr
		c.mDeltaLabel.Resize(fyne.NewSize(innerW, 16))
		c.mDeltaLabel.Move(fyne.NewPos(innerX, deltaY))
	} else {
		c.mDeltaLabel.Text = ""
	}

	// Sparkline
	if c.mShowSparkline && len(c.mSparklineData) > 0 {
		sparkX := innerX + innerW + 8
		sparkY := y
		sparkH := float32(h) - pad*2 - 10

		r.drawMiniSparkline(img, c.mSparklineData, sparkX, sparkY, sparkW, sparkH, c.mSparklineClr)
	}

	c.mImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// formatValue formats the float using the format string.
func (r *kpiCardRenderer) formatValue(v float64, format string) string {
	if format == "" || format == "%v" {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	// Use fmt.Sprintf which correctly handles "%.0f", "%.2f", etc.
	return fmt.Sprintf(format, v)
}

func (r *kpiCardRenderer) drawMiniSparkline(img *image.NRGBA, data []float64, x, y, w, h float32, clr color.Color) {
	if len(data) < 2 {
		return
	}

	minV := data[0]
	maxV := data[0]
	for _, v := range data {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	rangeV := maxV - minV
	if rangeV == 0 {
		rangeV = 1
	}

	padding := float32(4)
	dw := (w - padding*2) / float32(len(data)-1)

	for i := 0; i < len(data)-1; i++ {
		x1 := x + padding + float32(i)*dw
		y1 := y + h - padding - float32((data[i]-minV)/rangeV)*(h-2*padding)
		x2 := x + padding + float32(i+1)*dw
		y2 := y + h - padding - float32((data[i+1]-minV)/rangeV)*(h-2*padding)
		r.drawLine(img, x1, y1, x2, y2, float32(1.5), clr)
	}
}

func (r *kpiCardRenderer) drawBorder(img *image.NRGBA, x, y, w, h, radius, width float32, clr color.Color) {
	r.drawLine(img, x, y+radius, x, y+h-radius, width, clr)
	r.drawLine(img, x+w, y+radius, x+w, y+h-radius, width, clr)
	r.drawLine(img, x+radius, y, x+w-radius, y, width, clr)
	r.drawLine(img, x+radius, y+h, x+w-radius, y+h, width, clr)
}

func (r *kpiCardRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float32, width float32, clr color.Color) {
	dx := x2 - x1
	dy := y2 - y1
	steps := int(math.Max(math.Abs(float64(dx)), math.Abs(float64(dy))))
	if steps < 1 {
		steps = 1
	}
	halfW := width / 2
	for i := 0; i <= steps; i++ {
		t := float32(i) / float32(steps)
		x := x1 + dx*t
		y := y1 + dy*t
		r.fillCircle(img, x, y, halfW, clr)
	}
}

func (r *kpiCardRenderer) fillCircle(img *image.NRGBA, cx, cy, rad float32, clr color.Color) {
	fillCirclePx(img, float64(cx), float64(cy), float64(rad), clr)
}

func (r *kpiCardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(150, 100)
}

func (r *kpiCardRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *kpiCardRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *kpiCardRenderer) Destroy() {}

// Refresh refreshes the widget.
func (c *KPICard) Refresh() {
	c.BaseWidget.Refresh()
}
