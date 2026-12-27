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
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop/dataconnector"
)

// GanttTimeGranularity controls the time unit used for grid lines and labels.
type GanttTimeGranularity int

// GanttTimeGranularity values.
const (
	GanttGranularityAuto    GanttTimeGranularity = iota // Auto-detect from data range
	GanttGranularityMinutes                             // Minute-level (for short procedures)
	GanttGranularityHours                               // Hour-level
	GanttGranularityDays                                // Day-level
	GanttGranularityWeeks                               // Week-level
	GanttGranularityMonths                              // Month-level
)

// GanttTask represents a single task row in the Gantt chart.
type GanttTask struct {
	Name     string      // Task label
	Start    time.Time   // Start date/time
	End      time.Time   // End date/time
	Progress float64     // 0.0–1.0 completion fraction
	Color    color.Color // Bar color (nil = default)
}

// GanttChart renders a Gantt timeline with task bars, progress fill,
// a "today" indicator, grid lines, and a date header.
type GanttChart struct {
	widget.BaseWidget
	dataconnector.DataListenerBase

	mTasks     []GanttTask
	mPublisher dataconnector.DataPublisher

	// Appearance
	mTitle         string
	mDefaultColor  color.Color
	mProgressColor color.Color
	mLabelColor    color.Color
	mHeaderColor   color.Color
	mGridColor     color.Color
	mTodayColor    color.Color
	mBgColor       color.Color

	// Layout
	mShowToday  bool
	mShowGrid   bool
	mShowHeader bool

	// Date range – zero values mean auto-fit to task range
	mDateStart time.Time
	mDateEnd   time.Time

	// Time granularity control
	mGranularity GanttTimeGranularity

	// Date/time label format (go time format string)
	mDateFormat string

	// Grid lines count (0 = auto)
	mGridLinesCount int

	// Row sizing
	mRowHeight float32

	// Animation
	mAnimProgress []float64
	mAnimation    *fyne.Animation
	mAnimMutex    sync.Mutex

	// Rendering
	mBackground   *canvas.Rectangle
	mCanvas       *canvas.Raster
	mImg          *image.NRGBA
	mTitleLabel   *canvas.Text
	mTaskLabels   []*canvas.Text
	mHeaderLabels []*canvas.Text
}

// NewGanttChart creates a new Gantt chart widget.
func NewGanttChart(title string) *GanttChart {
	c := &GanttChart{
		mTitle:         title,
		mShowToday:     true,
		mShowGrid:      true,
		mShowHeader:    true,
		mRowHeight:     32.0,
		mDefaultColor:  theme.Color(theme.ColorNamePrimary),
		mProgressColor: color.NRGBA{R: 144, G: 238, B: 128, A: 255}, // light green, visible on dark theme
		mLabelColor:    theme.Color(theme.ColorNameForeground),
		mHeaderColor:   theme.Color(theme.ColorNameForeground),
		mGridColor:     theme.Color(theme.ColorNameInputBorder),
		mTodayColor:    theme.Color(theme.ColorNameError),
		mBgColor:       theme.Color(theme.ColorNameBackground),
	}

	c.mBackground = canvas.NewRectangle(color.Transparent)
	c.mImg = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	c.mCanvas = canvas.NewRaster(NewScalingRasterSource(&c.mImg))

	c.mTitleLabel = canvas.NewText("", c.mHeaderColor)
	c.mTitleLabel.TextSize = 14
	c.mTitleLabel.TextStyle = fyne.TextStyle{Bold: true}
	c.mTaskLabels = make([]*canvas.Text, 0, 8)
	c.mHeaderLabels = make([]*canvas.Text, 0, 16)

	c.ExtendBaseWidget(c)
	return c
}

// SetTasks replaces all tasks and refreshes.
func (c *GanttChart) SetTasks(tasks []GanttTask) {
	c.mTasks = tasks
	c.mAnimProgress = make([]float64, len(tasks))
	for i, t := range tasks {
		c.mAnimProgress[i] = t.Progress
	}
	c.Refresh()
}

// AddTask appends a task and refreshes.
func (c *GanttChart) AddTask(t GanttTask) {
	c.mTasks = append(c.mTasks, t)
	c.mAnimProgress = append(c.mAnimProgress, t.Progress)
	c.Refresh()
}

// SetTitle sets the chart title.
func (c *GanttChart) SetTitle(title string) {
	c.mTitle = title
	c.Refresh()
}

// SetDateRange sets a fixed visible date range.
// Use zero times for auto-fit.
func (c *GanttChart) SetDateRange(start, end time.Time) {
	c.mDateStart = start
	c.mDateEnd = end
	c.Refresh()
}

// SetShowToday toggles the today indicator line.
func (c *GanttChart) SetShowToday(show bool) {
	c.mShowToday = show
	c.Refresh()
}

// SetShowGrid toggles the vertical grid lines.
func (c *GanttChart) SetShowGrid(show bool) {
	c.mShowGrid = show
	c.Refresh()
}

// SetShowHeader toggles the date header row.
func (c *GanttChart) SetShowHeader(show bool) {
	c.mShowHeader = show
	c.Refresh()
}

// SetDefaultColor sets the default bar color.
func (c *GanttChart) SetDefaultColor(clr color.Color) {
	c.mDefaultColor = clr
	c.Refresh()
}

// SetProgressColor sets the progress overlay color.
func (c *GanttChart) SetProgressColor(clr color.Color) {
	c.mProgressColor = clr
	c.Refresh()
}

// SetTodayColor sets the today line color.
func (c *GanttChart) SetTodayColor(clr color.Color) {
	c.mTodayColor = clr
	c.Refresh()
}

// SetRowHeight sets the row height in pixels.
func (c *GanttChart) SetRowHeight(h float32) {
	c.mRowHeight = h
	c.Refresh()
}

// SetGranularity sets the time granularity for grid lines and labels.
func (c *GanttChart) SetGranularity(g GanttTimeGranularity) {
	c.mGranularity = g
	c.Refresh()
}

// SetDateFormat sets a custom date/time format string (go time format).
// Example: "2006-01-02 15:04" for hour-level, "15:04:05" for minute-level.
func (c *GanttChart) SetDateFormat(format string) {
	c.mDateFormat = format
	c.Refresh()
}

// SetGridLinesCount sets the number of vertical grid lines (0 = auto).
func (c *GanttChart) SetGridLinesCount(count int) {
	c.mGridLinesCount = count
	c.Refresh()
}

// SetPublisher sets the data publisher for live updates.
func (c *GanttChart) SetPublisher(publisher dataconnector.DataPublisher) {
	if c.mPublisher != nil && c.mPublisher != publisher {
		c.mPublisher.RemoveListener(c)
	}
	c.mPublisher = publisher
	if publisher != nil {
		publisher.AddListener(c)
	}
}

// NewDataReader is called by a DataPublisher when data is available.
func (c *GanttChart) NewDataReader() bool {
	if !c.IsListening() {
		return false
	}
	c.Refresh()
	return true
}

// StopListening stops receiving data updates.
func (c *GanttChart) StopListening() {
	c.DataListenerBase.StopListening()
}

// MinSize returns the minimum size calculated from task count and layout.
// This matches the render() layout constants exactly.
func (c *GanttChart) MinSize() fyne.Size {
	rowH := c.mRowHeight
	if rowH <= 0 {
		rowH = 32.0
	}
	gap := float32(4)

	// Match render() layout:
	// y starts at titleH(20), title drawn, y += titleH → y=40
	// tlY = y = 40, then if header: tlY += headerH(24) → tlY=64
	// tasks start at tlY, each takes rowH+gap
	// need padBot after last task
	titleH := float32(20)
	headerH := float32(24)
	padBot := float32(20) // extra space for last task bar + row separator

	y := titleH  // start
	y += titleH  // after title draw → 40
	y += headerH // after header → 64
	taskH := float32(len(c.mTasks)) * (rowH + gap)
	if len(c.mTasks) == 0 {
		taskH = rowH + gap
	}
	y += taskH + padBot // tasks + bottom padding

	return fyne.NewSize(300, y)
}

// CreateRenderer returns the renderer.
func (c *GanttChart) CreateRenderer() fyne.WidgetRenderer {
	return &ganttRenderer{
		widget:  c,
		objects: []fyne.CanvasObject{c.mBackground, c.mCanvas, c.mTitleLabel},
	}
}

// ganttRenderer renders the GanttChart widget.
type ganttRenderer struct {
	widget  *GanttChart
	objects []fyne.CanvasObject
}

func (r *ganttRenderer) Layout(size fyne.Size) {
	r.widget.mBackground.Resize(size)
	r.widget.mCanvas.Move(fyne.NewPos(0, 0))
	r.widget.mCanvas.Resize(size)
	r.render(size)
}

func (r *ganttRenderer) render(size fyne.Size) {
	c := r.widget
	w := int(size.Width)
	h := int(size.Height)
	if w <= 0 || h <= 0 || len(c.mTasks) == 0 {
		return
	}

	img := ensureNRGBABounds(c.mImg, w, h)

	// Fill background
	r.fillRect(img, 0, 0, float32(w), float32(h), c.mBgColor)

	// Determine date range
	dateStart, dateEnd := c.mDateStart, c.mDateEnd
	if dateStart.IsZero() || dateEnd.IsZero() || !dateEnd.After(dateStart) {
		dateStart = c.mTasks[0].Start
		dateEnd = c.mTasks[0].End
		for _, t := range c.mTasks {
			if t.Start.Before(dateStart) {
				dateStart = t.Start
			}
			if t.End.After(dateEnd) {
				dateEnd = t.End
			}
		}
		// Add padding based on granularity
		dateStart, dateEnd = r.addPadding(dateStart, dateEnd, c.mGranularity)
	}

	totalDuration := dateEnd.Sub(dateStart)
	if totalDuration <= 0 {
		totalDuration = 24 * time.Hour
	}

	// Layout constants
	pad := float32(12)
	labelColW := float32(120)
	headerH := float32(24)
	titleH := float32(20)
	y := titleH

	// Title
	c.mTitleLabel.Text = c.mTitle
	c.mTitleLabel.Color = c.mHeaderColor
	c.mTitleLabel.Resize(fyne.NewSize(float32(w)-pad*2, titleH))
	c.mTitleLabel.Move(fyne.NewPos(pad, 0))
	if c.mTitle != "" {
		y += titleH
	}

	// Timeline area
	tlX := labelColW + pad
	tlW := float32(w) - tlX - pad
	tlY := y

	// Calculate the actual task area height to limit grid lines
	rowH_tmp := c.mRowHeight
	if rowH_tmp <= 0 {
		rowH_tmp = 32.0
	}
	gap_tmp := float32(4)
	tlH := float32(len(c.mTasks))*(rowH_tmp+gap_tmp) + gap_tmp

	// Calculate grid steps
	gridCount, stepDuration := r.calcGridSteps(c.mGranularity, totalDuration, c.mGridLinesCount)

	if c.mShowHeader {
		r.renderHeader(img, dateStart, dateEnd, stepDuration, gridCount, tlX, tlY, tlW, headerH)
		r.positionHeaderLabels(dateStart, dateEnd, stepDuration, gridCount, tlX, tlY, tlW, headerH)
		tlY += headerH
		tlH -= headerH
	}

	// Calculate the actual bottom of the last task row for grid extent
	lastTaskBottom := tlY + float32(len(c.mTasks)-1)*(rowH_tmp+gap_tmp) + rowH_tmp
	gridBottom := lastTaskBottom + gap_tmp/2 // small margin below last task

	// Draw grid lines (2px wide for visibility) - extend to bottom of last task
	if c.mShowGrid {
		d := dateStart
		for !d.After(dateEnd) {
			frac := float32(d.Sub(dateStart).Seconds()) / float32(totalDuration.Seconds())
			x := tlX + tlW*frac
			r.drawVerticalLine(img, x, tlY, gridBottom, c.mGridColor)
			r.drawVerticalLine(img, x+1, tlY, gridBottom, c.mGridColor)
			d = d.Add(stepDuration)
		}
	}

	// Draw task rows
	rowH := c.mRowHeight
	gap := float32(4)
	for i, task := range c.mTasks {
		rowY := tlY + float32(i)*(rowH+gap)

		// Row background (alternating)
		if i%2 == 0 {
			r.fillRect(img, pad, rowY, labelColW, rowH, color.NRGBA{R: 50, G: 50, B: 50, A: 40})
		}

		// Bar position (use fractional time for sub-day precision)
		fracStart := float32(task.Start.Sub(dateStart).Seconds()) / float32(totalDuration.Seconds())
		fracEnd := float32(task.End.Sub(dateStart).Seconds()) / float32(totalDuration.Seconds())
		barX := tlX + tlW*fracStart
		barW := tlW * (fracEnd - fracStart)
		if barW < 2 {
			barW = 2
		}
		barY := rowY + (rowH-8)/2
		barH := float32(8)

		// Bar color
		barClr := task.Color
		if barClr == nil {
			barClr = c.mDefaultColor
		}

		// Draw bar background
		r.fillRoundedRect(img, barX, barY, barW, barH, float32(3), barClr)

		// Draw progress overlay
		c.mAnimMutex.Lock()
		progress := c.mAnimProgress[i]
		c.mAnimMutex.Unlock()

		if progress > 0 && barW > 4 {
			progW := barW * float32(progress)
			r.fillRoundedRect(img, barX, barY, progW, barH, float32(3), c.mProgressColor)
		}

		// Row separator
		r.drawLine(img, pad, rowY+rowH, float32(w)-pad, rowY+rowH, float32(0.5), c.mGridColor)
	}
	r.positionTaskLabels(tlY, rowH, gap)

	// Today line (red, 2px wide for prominence)
	if c.mShowToday {
		now := time.Now()
		if now.After(dateStart) && now.Before(dateEnd) {
			fracNow := float32(now.Sub(dateStart).Seconds()) / float32(totalDuration.Seconds())
			todayX := float32(int(tlX + tlW*fracNow)) // snap to integer pixel for alignment

			// Draw vertical line through task area only (2px wide)
			r.drawVerticalLine(img, todayX, tlY, tlY+tlH, c.mTodayColor)
			r.drawVerticalLine(img, todayX+1, tlY, tlY+tlH, c.mTodayColor)

			// Triangle marker at top edge, pointing down, centered on the 2px line.
			// The 2px line spans todayX..todayX+1, so center = todayX+0.5
			// Draw explicitly row-by-row to avoid degenerate edge issues in scanline fill.
			centerX := float32(todayX) + 0.5
			baseW := float32(6) // half-width of base = 6px
			tipY := int(tlY) + 10
			for triY := int(tlY); triY <= tipY; triY++ {
				t := float32(triY-int(tlY)) / float32(tipY-int(tlY))
				halfW := baseW * (1.0 - t)
				left := centerX - halfW
				right := centerX + halfW
				for triX := int(left); triX <= int(right); triX++ {
					img.Set(triX, triY, c.mTodayColor)
				}
			}
		}
	}

	c.mImg = img
	r.widget.mCanvas.Resize(fyne.NewSize(float32(w), float32(h)))
}

// positionTaskLabels positions task name labels as Fyne text objects.
func (r *ganttRenderer) positionTaskLabels(tlY, rowH, gap float32) {
	c := r.widget
	n := len(c.mTasks)
	for len(c.mTaskLabels) < n {
		txt := canvas.NewText("", c.mLabelColor)
		txt.TextSize = 13
		c.mTaskLabels = append(c.mTaskLabels, txt)
	}
	for i, task := range c.mTasks {
		rowY := tlY + float32(i)*(rowH+gap)
		label := task.Name
		if len(label) > 14 {
			label = label[:13] + "…"
		}
		txt := c.mTaskLabels[i]
		txt.Text = label
		txt.Color = c.mLabelColor
		txt.Resize(fyne.NewSize(116, rowH))
		txt.Move(fyne.NewPos(16, rowY))
	}
	for i := n; i < len(c.mTaskLabels); i++ {
		c.mTaskLabels[i].Text = ""
	}
}

// positionHeaderLabels positions date labels in the header row as Fyne text objects.
func (r *ganttRenderer) positionHeaderLabels(dateStart, dateEnd time.Time, stepDuration time.Duration, gridCount int, x, y, w, h float32) {
	c := r.widget
	format := r.dateFormatForStep(stepDuration)
	minLabelSpace := float32(55)
	if len(format) > 8 {
		minLabelSpace = float32(len(format)*7 + 10)
	}
	lastLabelX := float32(-1000)
	count := 0
	for len(c.mHeaderLabels) < gridCount+1 {
		txt := canvas.NewText("", color.NRGBA{R: 200, G: 200, B: 200, A: 255})
		txt.TextSize = 12
		c.mHeaderLabels = append(c.mHeaderLabels, txt)
	}
	d := dateStart
	idx := 0
	for !d.After(dateEnd) && count <= gridCount {
		frac := float32(d.Sub(dateStart).Seconds()) / float32(dateEnd.Sub(dateStart).Seconds())
		labelX := x + w*frac
		if labelX-lastLabelX >= minLabelSpace || lastLabelX < 0 {
			if idx < len(c.mHeaderLabels) {
				txt := c.mHeaderLabels[idx]
				txt.Text = d.Format(format)
				txt.Resize(fyne.NewSize(minLabelSpace, h))
				txt.Move(fyne.NewPos(labelX+2, y))
				idx++
			}
			lastLabelX = labelX
		}
		d = d.Add(stepDuration)
		count++
	}
	for i := idx; i < len(c.mHeaderLabels); i++ {
		c.mHeaderLabels[i].Text = ""
	}
}

// renderHeader draws the date header row with labels, skipping overlapping ones.
func (r *ganttRenderer) renderHeader(img *image.NRGBA, dateStart, dateEnd time.Time, stepDuration time.Duration, gridCount int, x, y, w, h float32) {
	// Draw header background
	r.fillRect(img, x, y, w, h, color.NRGBA{R: 40, G: 40, B: 40, A: 180})

	// Separator line
	r.drawLine(img, x, y+h, x+w, y+h, float32(1), color.NRGBA{R: 80, G: 80, B: 80, A: 200})

	// Determine format based on stepDuration so auto-granularity picks the right format
	format := r.dateFormatForStep(stepDuration)

	// Estimate minimum pixel width per label dynamically based on format length.
	// ~7px per char: "15:04" = 5 chars ~35px, "Jan 02 15:04" = 12 chars ~84px.
	minLabelSpace := float32(55)
	if len(format) > 8 {
		minLabelSpace = float32(len(format)*7 + 10) // dynamic based on format string length
	}
	lastLabelX := float32(-1000)

	d := dateStart
	count := 0
	for !d.After(dateEnd) && count <= gridCount {
		frac := float32(d.Sub(dateStart).Seconds()) / float32(dateEnd.Sub(dateStart).Seconds())
		labelX := x + w*frac

		// Skip if too close to the previous label
		if labelX-lastLabelX >= minLabelSpace || lastLabelX < 0 {
			lastLabelX = labelX
		}

		d = d.Add(stepDuration)
		count++
	}
}

// dateFormatForStep returns the date format string appropriate for the given step duration.
// This is used when granularity is Auto to pick a format that matches the detected step.
func (r *ganttRenderer) dateFormatForStep(stepDuration time.Duration) string {
	c := r.widget
	if c.mDateFormat != "" {
		return c.mDateFormat
	}

	// Choose format based on the step duration
	stepHours := stepDuration.Hours()
	if stepHours < 1 {
		// Sub-hour steps: show minutes
		return "15:04"
	} else if stepHours < 48 {
		// Hour-level steps: show date + time
		return "Jan 02 15:04"
	} else if stepHours < 7*24 {
		// Day-level steps: show date only
		return "Jan 02"
	} else if stepHours < 14*24 {
		// Week-level: show week
		return "Week 01"
	}
	// Month-level and beyond
	return "2006-01"
}

// addPadding adds appropriate padding to the date range based on granularity.
// For auto granularity, padding is proportional to the data range:
//   - Short durations (< 24h): 10% of range (min 30min)
//   - Medium durations (1-30 days): 1 day
//   - Long durations (> 30 days): 1 week/month
func (r *ganttRenderer) addPadding(dateStart, dateEnd time.Time, gran GanttTimeGranularity) (time.Time, time.Time) {
	switch gran {
	case GanttGranularityMinutes:
		return dateStart.Add(-5 * time.Minute), dateEnd.Add(5 * time.Minute)
	case GanttGranularityHours:
		return dateStart.Add(-1 * time.Hour), dateEnd.Add(1 * time.Hour)
	case GanttGranularityWeeks:
		pad := 7 * 24 * time.Hour
		return dateStart.Add(-pad), dateEnd.Add(pad)
	case GanttGranularityMonths:
		return dateStart.AddDate(0, -1, 0), dateEnd.AddDate(0, 1, 0)
	default:
		// Auto: choose padding proportional to data range
		duration := dateEnd.Sub(dateStart)
		if duration < 24*time.Hour {
			// Short duration (hours): 10% padding, minimum 30 minutes
			pad := duration / 10
			if pad < 30*time.Minute {
				pad = 30 * time.Minute
			}
			return dateStart.Add(-pad), dateEnd.Add(pad)
		} else if duration < 30*24*time.Hour {
			// Medium duration (days): 1 day padding
			return dateStart.AddDate(0, 0, -1), dateEnd.AddDate(0, 0, 1)
		} else if duration < 90*24*time.Hour {
			// Long duration (weeks): 1 week padding
			pad := 7 * 24 * time.Hour
			return dateStart.Add(-pad), dateEnd.Add(pad)
		} else {
			// Very long duration (months): 1 month padding
			return dateStart.AddDate(0, -1, 0), dateEnd.AddDate(0, 1, 0)
		}
	}
}

// calcGridSteps calculates the number of grid lines and the step duration.
func (r *ganttRenderer) calcGridSteps(gran GanttTimeGranularity, totalDuration time.Duration, requestedCount int) (int, time.Duration) {
	// Determine target count
	targetCount := requestedCount
	if targetCount <= 0 {
		targetCount = 10
	}

	// Determine base step based on granularity
	var baseStep time.Duration
	switch gran {
	case GanttGranularityMinutes:
		baseStep = 5 * time.Minute
		if totalDuration < 30*time.Minute {
			baseStep = 1 * time.Minute
		} else if totalDuration > 2*time.Hour {
			baseStep = 15 * time.Minute
		}
	case GanttGranularityHours:
		baseStep = 1 * time.Hour
		if totalDuration > 48*time.Hour {
			baseStep = 4 * time.Hour
		}
	case GanttGranularityWeeks:
		baseStep = 7 * 24 * time.Hour
	case GanttGranularityMonths:
		baseStep = 30 * 24 * time.Hour
	default:
		// Auto-detect
		totalDays := totalDuration.Hours() / 24
		if totalDays < 1 {
			baseStep = 1 * time.Hour
		} else if totalDays < 7 {
			baseStep = 12 * time.Hour
		} else if totalDays < 30 {
			baseStep = 24 * time.Hour
		} else if totalDays < 90 {
			baseStep = 7 * 24 * time.Hour
		} else {
			baseStep = 30 * 24 * time.Hour
		}
	}

	// Adjust step to match target count
	idealStep := totalDuration / time.Duration(targetCount)
	if baseStep > idealStep {
		// Step is too large, try smaller
		switch {
		case baseStep >= 30*24*time.Hour:
			baseStep = 7 * 24 * time.Hour
		case baseStep >= 7*24*time.Hour:
			baseStep = 1 * 24 * time.Hour
		case baseStep >= 4*time.Hour:
			baseStep = 1 * time.Hour
		case baseStep >= 15*time.Minute:
			baseStep = 5 * time.Minute
		}
	} else if baseStep < idealStep/2 {
		// Step is too small, try larger
		switch {
		case baseStep <= 1*time.Minute:
			baseStep = 5 * time.Minute
		case baseStep <= 5*time.Minute:
			baseStep = 15 * time.Minute
		case baseStep <= 15*time.Minute:
			baseStep = 30 * time.Minute
		case baseStep <= 30*time.Minute:
			baseStep = 1 * time.Hour
		case baseStep <= 1*time.Hour:
			baseStep = 4 * time.Hour
		case baseStep <= 4*time.Hour:
			baseStep = 12 * time.Hour
		case baseStep <= 12*time.Hour:
			baseStep = 24 * time.Hour
		case baseStep <= 24*time.Hour:
			baseStep = 7 * 24 * time.Hour
		case baseStep <= 7*24*time.Hour:
			baseStep = 30 * 24 * time.Hour
		}
	}

	// Calculate actual grid count
	actualCount := int(totalDuration/baseStep) + 1
	if actualCount < 2 {
		actualCount = 2
	}

	return actualCount, baseStep
}

// --- Drawing helpers ---

func (r *ganttRenderer) fillRect(img *image.NRGBA, x, y, w, h float32, clr color.Color) {
	fillRectPx(img, float64(x), float64(y), float64(w), float64(h), clr)
}

func (r *ganttRenderer) fillRoundedRect(img *image.NRGBA, x, y, w, h, radius float32, clr color.Color) {
	bounds := img.Bounds()
	x0 := int(x)
	y0 := int(y)
	x1 := int(x + w)
	y1 := int(y + h)
	rad := int(radius)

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
			// Check corner circles
			inCorner := false
			if rad > 0 {
				corners := [][2]int{{x0 + rad, y0 + rad}, {x1 - rad, y0 + rad}, {x0 + rad, y1 - rad}, {x1 - rad, y1 - rad}}
				for _, c := range corners {
					dx := xx - c[0]
					dy := yy - c[1]
					if dx*dx+dy*dy <= rad*rad {
						inCorner = true
						break
					}
				}
				// Check if point is in the non-corner rectangular regions
				if xx >= x0+rad && xx <= x1-rad {
					inCorner = true
				}
				if yy >= y0+rad && yy <= y1-rad {
					inCorner = true
				}
			} else {
				inCorner = true
			}
			if inCorner {
				img.Set(xx, yy, clr)
			}
		}
	}
}

func (r *ganttRenderer) drawLine(img *image.NRGBA, x1, y1, x2, y2 float32, width float32, clr color.Color) {
	dx := x2 - x1
	dy := y2 - y1
	steps := int(math.Max(math.Abs(float64(dx)), math.Abs(float64(dy))))
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		t := float32(i) / float32(steps)
		x := x1 + dx*t
		y := y1 + dy*t
		r.fillCircle(img, x, y, width/2, clr)
	}
}

// drawVerticalLine draws a solid vertical line at pixel x from y0 to y1.
func (r *ganttRenderer) drawVerticalLine(img *image.NRGBA, x, y0, y1 float32, clr color.Color) {
	bounds := img.Bounds()
	xx := int(x)
	if xx < bounds.Min.X {
		xx = bounds.Min.X
	}
	if xx >= bounds.Max.X {
		xx = bounds.Max.X - 1
	}
	yy0 := int(y0)
	yy1 := int(y1)
	if yy0 < bounds.Min.Y {
		yy0 = bounds.Min.Y
	}
	if yy1 >= bounds.Max.Y {
		yy1 = bounds.Max.Y - 1
	}
	for yy := yy0; yy <= yy1; yy++ {
		img.Set(xx, yy, clr)
	}
}

func (r *ganttRenderer) fillCircle(img *image.NRGBA, cx, cy, rad float32, clr color.Color) {
	fillCirclePx(img, float64(cx), float64(cy), float64(rad), clr)
}

func (r *ganttRenderer) MinSize() fyne.Size {
	return r.widget.MinSize()
}

func (r *ganttRenderer) Refresh() {
	r.widget.mBackground.Refresh()
	r.widget.mCanvas.Refresh()
	r.Layout(r.widget.Size())
}

func (r *ganttRenderer) Objects() []fyne.CanvasObject {
	c := r.widget
	objs := make([]fyne.CanvasObject, 0, len(r.objects)+len(c.mTaskLabels)+len(c.mHeaderLabels))
	objs = append(objs, r.objects...)
	for _, txt := range c.mTaskLabels {
		objs = append(objs, txt)
	}
	for _, txt := range c.mHeaderLabels {
		objs = append(objs, txt)
	}
	return objs
}

func (r *ganttRenderer) Destroy() {}

// Refresh refreshes the widget.
func (c *GanttChart) Refresh() {
	c.BaseWidget.Refresh()
}

// AnimateProgress animates all task progress bars from current values to the
// values stored in the tasks.
func (c *GanttChart) AnimateProgress() {
	c.mAnimMutex.Lock()
	if c.mAnimation != nil {
		c.mAnimation.Stop()
	}
	oldProgress := make([]float64, len(c.mTasks))
	newProgress := make([]float64, len(c.mTasks))
	for i, t := range c.mTasks {
		oldProgress[i] = c.mAnimProgress[i]
		newProgress[i] = t.Progress
	}
	c.mAnimMutex.Unlock()

	anim := fyne.NewAnimation(500*time.Millisecond, func(val float32) {
		c.mAnimMutex.Lock()
		for i := range c.mTasks {
			c.mAnimProgress[i] = oldProgress[i] + float64(val)*(newProgress[i]-oldProgress[i])
		}
		c.mAnimMutex.Unlock()
		c.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut

	c.mAnimMutex.Lock()
	c.mAnimation = anim
	c.mAnimMutex.Unlock()
	anim.Start()
}

// FormatDuration returns a human-readable duration string.
func FormatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	if days > 0 && hours > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if days > 0 {
		return fmt.Sprintf("%dd", days)
	}
	return fmt.Sprintf("%dh", hours)
}

// TruncateString truncates s to maxLen bytes, appending "…" if truncated.
// A negative maxLen is treated as 0. The cut point is backed off to the
// nearest UTF-8 rune boundary, so the result never contains a split rune.
func TruncateString(s string, maxLen int) string {
	if maxLen < 0 {
		maxLen = 0
	}
	if len(s) <= maxLen {
		return s
	}
	end := maxLen
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return strings.TrimRight(s[:end], " ") + "…"
}
