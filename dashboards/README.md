# Dashboards Package

A collection of dashboard widgets for the [Fyne](https://fyne.io) GUI framework. This package provides ready-to-use chart and gauge widgets for building data visualization dashboards in Go.

All widgets share a common architecture:
- **Raster rendering** for shapes, with a reused backing buffer to avoid per-frame allocations.
- **Native `canvas.Text` objects** for all text, giving full Unicode support and crisp labels at any display resolution.
- **Smooth value animations** using `fyne.AnimationEaseOut`.

## Table of Contents

- [Installation](#installation)
- [Widgets Overview](#widgets-overview)
- [API Reference](#api-reference)
  - [BarGraph](#bargraph)
  - [BulletGraph](#bulletgraph)
  - [CircularProgress](#circularprogress)
  - [DonutChart](#donutchart)
  - [GanttChart](#ganttchart)
  - [Histogram](#histogram)
  - [KPICard](#kpicard)
  - [RadarChart](#radarchart)
  - [RangeRadar](#rangeradar)
  - [LinearRange](#linearange)
  - [ScatterPlot](#scatterplot)
  - [SparkLine](#sparkline)
  - [Tachometer](#tachometer)
  - [TrendManager](#trendmanager)
- [Common Features](#common-features)
- [Examples](#examples)
- [Raster Helper](#raster-helper)

---

## Installation

```bash
go get github.com/acs48/wesktop/dashboards
```

## Widgets Overview

| Widget | Description |
|--------|-------------|
| [BarGraph](#bargraph) | Vertical or horizontal bar charts with animated bars |
| [BulletGraph](#bulletgraph) | Performance measure display with qualitative zones |
| [CircularProgress](#circularprogress) | Circular progress indicator with percentage display |
| [DonutChart](#donutchart) | Donut/ring chart with proportional segments and legend |
| [GanttChart](#ganttchart) | Project timeline visualization with task bars |
| [Histogram](#histogram) | Frequency distribution chart with configurable bins |
| [KPICard](#kpicard) | Summary metric card with delta and sparkline |
| [RadarChart](#radarchart) | Multi-dimensional data comparison (spider chart) |
| [RangeRadar](#rangeradar) | Radar chart with min-max range bands and deviation highlighting |
| [LinearRange](#linearange) | Horizontal linear layout with per-axis range bands (alternative to radar) |
| [ScatterPlot](#scatterplot) | X-Y plot of two time series with auto-scaling and hover coordinates |
| [SparkLine](#sparkline) | Compact trend line chart |
| [Tachometer](#tachometer) | Semi-circular gauge with colored zones |
| [TrendManager](#trendmanager) | Stacks TrendPlotter time-series widgets sharing a time axis, cursor, and zoom |

---

## API Reference

### BarGraph

Vertical or horizontal bar chart widget with smooth animations, value labels, and an optional click callback.

#### Types

```go
type BarOrientation int

const (
    BarOrientationVertical BarOrientation = iota
    BarOrientationHorizontal
)

type BarEntry struct {
    Label string      // Bar label
    Value float64     // Bar value
    Color color.Color // Bar color (optional, defaults to mDefaultColor)
}
```

#### Constructor

```go
func NewBarGraph(title string, orientation BarOrientation) *BarGraph
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetEntries(entries []BarEntry)` | Sets all bar entries and animates |
| `SetEntriesNoAnim(entries []BarEntry)` | Sets all bar entries without animation |
| `GetEntries() []BarEntry` | Returns current entries |
| `AddEntry(entry BarEntry)` | Appends a new entry |
| `RemoveEntry(index int)` | Removes an entry by index |
| `UpdateEntry(index int, entry BarEntry)` | Updates a single entry |
| `SetValue(index int, value float64)` | Sets value of a specific entry and animates |
| `SetTitle(title string)` | Sets chart title |
| `SetUnit(unit string)` | Sets unit suffix for value labels |
| `SetOrientation(orientation BarOrientation)` | Sets bar direction |
| `SetDefaultColor(c color.Color)` | Sets default bar color |
| `SetShowLabels(show bool)` | Toggles bar labels |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowValues(show bool)` | Toggles value labels |
| `SetBarGap(gap float32)` | Sets gap between bars |
| `SetBackgroundColor(c color.Color)` | Sets background color |
| `SetScaleMax(scale float64)` | Sets fixed scale (0 = auto) |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher for live updates |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

#### Callback

| Field | Description |
|-------|-------------|
| `OnBarClick func(index int, entry BarEntry)` | Called when a bar is clicked |

---

### BulletGraph

Compact horizontal performance indicator with qualitative zones, an animated value bar, ticks, and a target marker.

#### Types

```go
type BulletZone struct {
    From  float64     // Zone start value
    To    float64     // Zone end value
    Color color.Color // Zone fill color
    Label string      // Optional label
}

type BulletMarker struct {
    Value float64     // Marker position
    Color color.Color // Marker line color
    Width float64     // Line width in pixels
    Style BulletStyle // Line style
}

type BulletStyle int

const (
    BulletStyleLine BulletStyle = iota
    BulletStyleBar
    BulletStyleDiamond
)
```

#### Constructor

```go
func NewBulletGraph(title string, minVal, maxVal, currentVal float64) *BulletGraph
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetValue(v float64)` | Sets the measure value and animates |
| `GetValue() float64` | Returns current value |
| `SetTarget(v float64)` | Sets the comparative target marker |
| `SetTitle(title string)` | Sets the title |
| `SetRange(minVal, maxVal float64)` | Sets the scale range |
| `SetUnit(unit string)` | Sets unit suffix for the value display |
| `SetZones(zones []BulletZone)` | Sets the qualitative range zones |
| `AddZone(from, to float64, c color.Color)` | Appends a zone |
| `SetBarHeight(h float64)` | Sets the value bar height |
| `SetValueColor(c color.Color)` | Sets value bar color |
| `SetTargetColor(c color.Color)` | Sets target marker color |
| `SetShowValue(show bool)` | Toggles the value label |
| `SetShowTarget(show bool)` | Toggles the target marker |
| `SetShowTicks(show bool)` | Toggles tick marks |
| `SetTickCount(n int)` | Sets number of ticks |
| `SetDecimalPlaces(n int)` | Sets decimals for value label (-1 = auto) |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### CircularProgress

Ring-style progress gauge with a percentage/value displayed in the center, optional title, and color zones.

#### Constructor

```go
func NewCircularProgress(min, max, value float64) *CircularProgress
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetValue(v float64)` | Sets progress value and animates |
| `GetValue() float64` | Returns current value |
| `SetMin(v float64)` | Sets minimum value |
| `SetMax(v float64)` | Sets maximum value |
| `SetRange(min, max float64)` | Sets min/max range |
| `SetRingColor(clr color.Color)` | Sets progress ring color |
| `SetTrackColor(clr color.Color)` | Sets track color |
| `SetCenterColor(clr color.Color)` | Sets center text color |
| `SetStrokeWidth(w float32)` | Sets ring thickness |
| `SetShowPercentage(show bool)` | Toggles percentage label |
| `SetUnit(unit string)` | Sets unit suffix for the center value |
| `SetTitle(title string)` | Sets the title |
| `AddZone(start, end float64, clr color.Color)` | Adds a color zone |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### DonutChart

Donut/ring chart with proportional segments, a center label, and a legend.

#### Types

```go
type DonutSegment struct {
    Label string      // Segment label
    Value float64     // Segment value (positive)
    Color color.Color // Segment color
}
```

#### Constructor

```go
func NewDonutChart(title string) *DonutChart
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetSegments(segments []DonutSegment)` | Replaces all segments and animates |
| `GetSegments() []DonutSegment` | Returns current segments |
| `AddSegment(seg DonutSegment)` | Appends a new segment |
| `RemoveSegment(index int)` | Removes a segment by index |
| `SetTitle(title string)` | Sets the title |
| `SetCenterText(text string)` | Sets custom center text (empty = total) |
| `SetCenterColor(clr color.Color)` | Sets center label color |
| `SetStrokeWidth(w float32)` | Sets ring thickness |
| `SetShowLegend(show bool)` | Toggles legend |
| `SetShowValues(show bool)` | Toggles segment value labels |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### GanttChart

Project timeline visualization with task bars, progress fill, a "today" indicator, grid lines, and a date header.

#### Types

```go
type GanttTimeGranularity int

const (
    GanttGranularityAuto    GanttTimeGranularity = iota // Auto-detect from data range
    GanttGranularityMinutes                             // Minute-level
    GanttGranularityHours                               // Hour-level
    GanttGranularityDays                                // Day-level
    GanttGranularityWeeks                               // Week-level
    GanttGranularityMonths                              // Month-level
)

type GanttTask struct {
    Name     string      // Task label
    Start    time.Time   // Start date/time
    End      time.Time   // End date/time
    Progress float64     // 0.0–1.0 completion fraction
    Color    color.Color // Bar color (nil = default)
}
```

#### Constructor

```go
func NewGanttChart(title string) *GanttChart
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetTasks(tasks []GanttTask)` | Sets all tasks |
| `AddTask(task GanttTask)` | Appends a new task |
| `SetTitle(title string)` | Sets chart title |
| `SetDateRange(start, end time.Time)` | Sets visible date range (zero = auto-fit) |
| `SetShowToday(show bool)` | Toggles today marker |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowHeader(show bool)` | Toggles date header |
| `SetDefaultColor(clr color.Color)` | Sets default bar color |
| `SetProgressColor(clr color.Color)` | Sets progress fill color |
| `SetTodayColor(clr color.Color)` | Sets today-marker color |
| `SetRowHeight(h float32)` | Sets task row height |
| `SetGranularity(g GanttTimeGranularity)` | Sets time granularity |
| `SetDateFormat(format string)` | Sets date label format |
| `SetGridLinesCount(count int)` | Sets grid line count (0 = auto) |
| `AnimateProgress()` | Animates progress bars to target values |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### Histogram

Frequency distribution chart with automatic or manual binning, a normal-distribution overlay, and axis labels.

#### Types

```go
type HistogramBin struct {
    Label string      // Bin label (auto-generated if empty)
    Min   float64     // Lower bound (inclusive)
    Max   float64     // Upper bound (exclusive)
    Count int         // Frequency count
    Color color.Color // Bar color (optional)
}
```

#### Constructor

```go
func NewHistogram(title string, data []float64) *Histogram
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetData(data []float64)` | Sets raw data and recomputes bins with animation |
| `SetDataNoAnim(data []float64)` | Sets raw data without animation |
| `GetData() []float64` | Returns raw data |
| `GetBins() []HistogramBin` | Returns current bins |
| `SetBins(bins []HistogramBin)` | Sets bins directly |
| `SetBinCount(count int)` | Sets number of bins (0 = auto) |
| `SetBinWidth(width float64)` | Sets fixed bin width |
| `SetTitle(title string)` | Sets chart title |
| `SetUnit(unit string)` | Sets unit suffix for x-axis labels |
| `SetDefaultColor(c color.Color)` | Sets default bar color |
| `SetShowLabels(show bool)` | Toggles axis labels |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowValues(show bool)` | Toggles bar value labels |
| `SetShowNormal(show bool)` | Toggles normal distribution overlay |
| `SetBarGap(gap float32)` | Sets gap between bars |
| `SetBackgroundColor(c color.Color)` | Sets background color |
| `SetYScaleMax(scale float64)` | Sets Y-axis maximum (0 = auto) |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### KPICard

Summary metric card showing a large value, an optional delta indicator, an optional trend sparkline, and status coloring.

#### Types

```go
type KPITrend int

const (
    KPITrendUp KPITrend = iota
    KPITrendDown
    KPITrendNeutral
)

type DeltaType int

const (
    DeltaTypeAbsolute DeltaType = iota
    DeltaTypePercentage
)
```

#### Constructor

```go
func NewKPICard(title string, value float64) *KPICard
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetValue(v float64)` | Sets the main metric value and animates |
| `GetValue() float64` | Returns the current target value |
| `SetTitle(title string)` | Sets the card title |
| `SetTitleColor(clr color.Color)` | Sets the title text color |
| `SetValueColor(clr color.Color)` | Sets the main value text color |
| `SetValueFormat(format string)` | Sets format string (e.g., "%.0f", "%.2f") |
| `SetValueUnit(unit string)` | Sets unit suffix (e.g., "k", "%", "ms") |
| `SetDelta(delta float64, trend KPITrend)` | Sets delta value and trend direction |
| `ClearDelta()` | Removes the delta indicator |
| `SetDeltaType(t DeltaType)` | Sets whether delta is absolute or percentage |
| `SetPositiveColor(clr color.Color)` | Sets color for Up trend |
| `SetNegativeColor(clr color.Color)` | Sets color for Down trend |
| `SetNeutralColor(clr color.Color)` | Sets color for Neutral trend |
| `SetBgColor(clr color.Color)` | Sets card background color |
| `SetBorderColor(clr color.Color)` | Sets border color |
| `SetShowBorder(show bool)` | Toggles card border |
| `SetSparklineData(data []float64)` | Sets trend sparkline data |
| `SetSparklineMode(m SparkLineMode)` | Sets sparkline rendering mode |
| `SetSparklineColor(clr color.Color)` | Sets sparkline color |
| `ClearSparkline()` | Removes the sparkline |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### RadarChart

Radar/spider chart widget for multi-dimensional data comparison. Supports multiple overlaid series, animated transitions, grid, and legend.

#### Types

```go
type RadarAxis struct {
    Label string      // Axis label
    Min   float64     // Minimum value for this axis (default 0)
    Max   float64     // Maximum value for this axis
    Color color.Color // Axis label color
    Ticks int         // Number of grid ticks (0 = default)
}

type RadarSeries struct {
    Name    string      // Series name for legend
    Values  []float64   // Values per axis
    Fill    color.Color // Polygon fill color
    Stroke  color.Color // Polygon stroke color
    Opacity float64     // Fill opacity 0.0-1.0 (default 0.02; 0 = no fill)
}
```

#### Constructor

```go
func NewRadarChart(title string) *RadarChart
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetAxes(axes []RadarAxis)` | Sets the axes (dimensions) |
| `GetAxes() []RadarAxis` | Returns the current axes |
| `SetSeries(series []RadarSeries)` | Sets all data series |
| `GetSeries() []RadarSeries` | Returns the current series |
| `AddSeries(s RadarSeries)` | Appends a new data series |
| `RemoveSeries(index int)` | Removes a series by index |
| `SetValue(seriesIndex, axisIndex int, value float64)` | Sets value for a specific series and axis |
| `SetTitle(title string)` | Sets chart title |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowLabels(show bool)` | Toggles axis labels |
| `SetShowLegend(show bool)` | Toggles legend |
| `SetShowValues(show bool)` | Toggles value labels on data points |
| `SetLevels(levels int)` | Sets number of concentric grid levels |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### RangeRadar

Radar/spider chart with per-axis min-max "typical range" bands, designed for machinery instrumentation and monitoring dashboards. Each axis represents a different measurement with its own engineering units and normal range. The current status is drawn as a line overlay, with out-of-range points highlighted in a distinct alert color.

#### Types

```go
// Each axis has a full-scale range [RangeMin, RangeMax] for normalization
// (so different engineering units fit the same chart), and a typical band.
type RangeRadarAxis struct {
    Label    string      // Axis label (dimension name)
    RangeMin float64     // Full scale minimum (axis base / chart center)
    RangeMax float64     // Full scale maximum (axis tip / chart outer edge)
    BandMin  float64     // Typical range minimum (normal lower bound)
    BandMax  float64     // Typical range maximum (normal upper bound)
    Color    color.Color // Axis label color (optional)
}

type RangeRadarStatus struct {
    Name   string      // Status name for legend
    Values []float64   // Current values per axis
    Color  color.Color // Line/point color when in-range
}
```

#### Constructor

```go
func NewRangeRadar(title string) *RangeRadar
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetAxes(axes []RangeRadarAxis)` | Sets the axes with their full-scale and typical band ranges |
| `GetAxes() []RangeRadarAxis` | Returns the current axes |
| `SetStatus(status RangeRadarStatus)` | Sets the current status values and animates |
| `GetStatus() RangeRadarStatus` | Returns the current status |
| `SetValues(values []float64)` | Shorthand to update values without building a RangeRadarStatus |
| `AddAxis(axis RangeRadarAxis)` | Appends a new axis dimension |
| `RemoveAxis(index int)` | Removes an axis by index |
| `SetValue(axisIndex int, value float64)` | Sets a single axis value |
| `SetTitle(title string)` | Sets chart title |
| `SetShowBand(show bool)` | Toggles the normal range band overlay |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowLabels(show bool)` | Toggles axis labels |
| `SetShowValues(show bool)` | Toggles value labels on data points |
| `SetShowDeviation(show bool)` | Toggles deviation highlighting (out-of-range coloring) |
| `SetBandColor(c color.Color)` | Sets the normal range band fill color |
| `SetInRangeColor(c color.Color)` | Sets color for in-range points and line segments |
| `SetOutOfRangeColor(c color.Color)` | Sets color for out-of-range points |
| `SetLevels(levels int)` | Sets number of concentric grid levels |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

#### Callback

| Field | Description |
|-------|-------------|
| `OnPointHover func(axisIndex int, value float64, inRange bool)` | Called when hovering a data point |

---

### LinearRange

Horizontal linear layout displaying per-axis range bands side-by-side, sharing the same `RangeRadarAxis` and `RangeRadarStatus` types as `RangeRadar`. Each axis is rendered as a vertical column with a shaded typical-range band, a status dot, and labels. Ideal for many variables (12+) where a circular radar would be too crowded.

#### Types

Uses the same types as `RangeRadar`: `RangeRadarAxis` and `RangeRadarStatus`.

#### Constructor

```go
func NewLinearRange(title string) *LinearRange
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetAxes(axes []RangeRadarAxis)` | Sets the axes with their typical min-max ranges |
| `GetAxes() []RangeRadarAxis` | Returns the current axes |
| `SetStatus(status RangeRadarStatus)` | Sets the current status values and animates |
| `GetStatus() RangeRadarStatus` | Returns the current status |
| `SetValue(axisIndex int, value float64)` | Sets a single axis value |
| `GetOutOfRangeCount() int` | Returns the number of axes currently out of range |
| `SetTitle(title string)` | Sets chart title |
| `SetShowBand(show bool)` | Toggles the normal range band overlay |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowLabels(show bool)` | Toggles axis labels |
| `SetShowValues(show bool)` | Toggles value labels on data points |
| `SetShowDeviation(show bool)` | Toggles deviation highlighting |
| `SetBandColor(c color.Color)` | Sets the normal range band fill color |
| `SetInRangeColor(c color.Color)` | Sets color for in-range points |
| `SetOutOfRangeColor(c color.Color)` | Sets color for out-of-range points |
| `SetLevels(levels int)` | Sets number of grid levels |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

#### Callback

| Field | Description |
|-------|-------------|
| `OnStatusClick func(axisIndex int)` | Called when a column is clicked |

---

### ScatterPlot

Single widget that plots two time series against each other in an X-Y plane. The two series must share the same frequency, start time and length; the i-th sample of the Y series is plotted against the i-th sample of the X series. Both axes are auto-scaled from the data, and a mouse hover shows the positional X-Y data coordinates.

#### Types

```go
type ScatterPoint struct {
    T time.Time // Sample timestamp
    V float64   // Sample value
}
```

#### Constructor

```go
func NewScatterPlot(title string) *ScatterPlot
```

#### Passing data

Both series must have the **same length** (same frequency, start time, and sample count):

```go
n := 20
start := time.Now()
xSeries := make([]dashboards.ScatterPoint, n)
ySeries := make([]dashboards.ScatterPoint, n)
for i := 0; i < n; i++ {
    xv := float64(i)
    xSeries[i] = dashboards.ScatterPoint{T: start.Add(time.Duration(i) * time.Second), V: xv}
    ySeries[i] = dashboards.ScatterPoint{T: start.Add(time.Duration(i) * time.Second), V: -2*xv + 10}
}
scatter.SetSeries(xSeries, ySeries)
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetSeries(xSeries, ySeries []ScatterPoint)` | Sets the X and Y time series (equal length) |
| `SetTags(xTag, yTag string)` | Sets the axis tag labels |
| `SetUnits(xUnit, yUnit string)` | Sets the axis unit labels (shown in parentheses) |
| `SetPointColor(c color.Color)` | Sets the point color |
| `SetPointRadius(r float64)` | Sets the point radius in pixels |
| `SetGridColor(c color.Color)` | Sets the grid line color |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowLabels(show bool)` | Toggles axis tick and tag labels |
| `Refresh()` | Refreshes the widget |

#### Hover

Moving the mouse over the plot shows a semi-transparent label with the **positional X-Y data coordinates** at the cursor — even if no data point is there. It is always active and requires no setup.

#### Example

```go
scatter := dashboards.NewScatterPlot("Line y = -2x + 10")
scatter.SetSeries(xSeries, ySeries)
scatter.SetTags("X", "Y")
scatter.SetPointColor(color.NRGBA{R: 100, G: 180, B: 100, A: 255})
scatter.SetPointRadius(4)
```

---

### SparkLine

Compact trend line chart with multiple rendering modes, optional area fill, point markers, and axis labels.

#### Types

```go
type SparkLineMode int

const (
    SparkLineModeLine       SparkLineMode = iota // Line chart with points
    SparkLineModeArea                            // Area chart with gradient fill
    SparkLineModeSmooth                          // Smooth curved line
    SparkLineModeSmoothArea                      // Smooth line with area fill
)
```

#### Constructor

```go
func NewSparkLine(title string, data []float64) *SparkLine
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetValue(data []float64)` | Sets data points and animates the draw |
| `GetValue() []float64` | Returns current data |
| `SetTitle(title string)` | Sets the title |
| `SetMode(mode SparkLineMode)` | Sets rendering mode |
| `SetLineColor(c color.Color)` | Sets line/point color |
| `SetAreaColor(c color.Color)` | Sets area fill color |
| `SetShowPoints(show bool)` | Toggles point markers |
| `SetShowArea(show bool)` | Toggles area fill |
| `SetShowGrid(show bool)` | Toggles grid lines |
| `SetShowXLabels(show bool)` | Toggles x-axis labels |
| `SetShowYLabels(show bool)` | Toggles y-axis labels |
| `SetShowTooltip(show bool)` | Toggles tooltip on hover |
| `SetShowMinMax(show bool)` | Toggles min/max labels |
| `SetAnimateDraw(animate bool)` | Toggles draw animation |
| `SetAnimationDuration(ms int)` | Sets draw animation duration |
| `SetPointRadius(r float64)` | Sets point marker radius |
| `SetYRange(minY, maxY float64)` | Sets manual Y range (0 = auto) |
| `SetLabels(labels []string)` | Sets optional x-axis labels |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### Tachometer

Semi-circular gauge widget with smooth needle animation, colored zones, and live data update support.

#### Types

```go
type TachometerZone struct {
    Start float64     // Start value of the zone
    End   float64     // End value of the zone
    Color color.Color // Fill color for this zone
}
```

#### Constructor

```go
func NewTachometer(title string, minVal, maxVal, initialValue float64) *Tachometer
```

#### Methods

| Method | Description |
|--------|-------------|
| `SetValue(value float64)` | Sets gauge value with smooth animation |
| `SetValueNoAnim(value float64)` | Sets gauge value without animation |
| `GetValue() float64` | Returns current gauge value |
| `SetRange(minVal, maxVal float64)` | Sets min/max range |
| `SetTitle(title string)` | Sets gauge title |
| `SetUnit(unit string)` | Sets unit suffix |
| `SetNeedleColor(c color.Color)` | Sets needle color |
| `SetArcThickness(thickness float32)` | Sets arc thickness in pixels |
| `AddZone(start, end float64, c color.Color)` | Adds a colored zone |
| `ClearZones()` | Removes all zones |
| `SetShowTicks(show bool)` | Toggles tick marks |
| `SetShowValue(show bool)` | Toggles the value label |
| `SetPublisher(publisher DataPublisher)` | Sets data publisher |
| `StopListening()` | Stops receiving data updates |
| `Refresh()` | Refreshes the widget |

---

### TrendManager

A manager widget that stacks `TrendPlotter` sub-widgets vertically and coordinates the features they share: a single time (X) span, a single cursor time, and zoom/pan. Each `TrendPlotter` renders one or more time series on its own auto-shared Y axis, plus vertical gridlines, time labels, and per-series value readouts at the shared cursor.

**Number of plots** = number of `AddPlotter()` calls. Series that must share a Y scale go in the **same** plotter; series that need a separate Y scale go in a **separate** plotter (a new line in the stack). A manager is limited to `MaxPlotters` (8) plotters; once reached, `AddPlotter()` returns `nil`.

#### Types

```go
// A single time-series sample
type TrendPoint struct {
    T time.Time // Timestamp
    V float64   // Value
}

// One line within a TrendPlotter; all series in a plotter share its Y axis
type TrendSeries struct {
    Tag         string         // Short name shown on the cursor label
    Description string         // Longer description (fallback name)
    Unit        string         // Unit shown after the value
    Color       color.Color    // nil = automatic palette color
    Points      []TrendPoint   // The data, time-ascending
    Aggregate   TrendAggregate // How to summarize dense data (see below)
    Hidden      bool           // true = skip rendering (default false)
}

// How a dense series is summarized per pixel column
type TrendAggregate int

const (
    TrendAggAuto   TrendAggregate = iota // MinMax if many samples/column, else a point
    TrendAggMinMax                       // vertical band covering min..max per column
    TrendAggAvg                          // single point at the column mean
    TrendAggMedian                       // single point at the column median
)
```

#### Constructor

```go
func NewTrendManager() *TrendManager
```

#### Defining the number of plots

Each call to `AddPlotter` appends a plot to the vertical stack and returns it:

```go
mgr := dashboards.NewTrendManager()

// Plot 1: process value + setpoint overlaid on one shared Y axis
p1 := mgr.AddPlotter()
p1.SetTitle("Process")
p1.SetUnit("°C")
p1.AddSeries(dashboards.TrendSeries{Tag: "PV", Points: pvPts, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}})
p1.AddSeries(dashboards.TrendSeries{Tag: "SP", Points: spPts, Aggregate: dashboards.TrendAggAvg, Color: color.NRGBA{R: 220, G: 50, B: 50, A: 255}})

// Plot 2: vibration on its own Y axis
p2 := mgr.AddPlotter()
p2.SetTitle("Vibration")
p2.SetUnit("mm/s")
p2.AddSeries(dashboards.TrendSeries{Tag: "VIB", Points: noisePts, Aggregate: dashboards.TrendAggMinMax})
```

#### Manager methods

| Method | Description |
|--------|-------------|
| `AddPlotter() *TrendPlotter` | Appends a plot to the stack and returns it (nil after `MaxPlotters`) |
| `RemovePlotter(p *TrendPlotter)` | Removes the given plotter |
| `PlotterCount() int` | Number of plotters in the stack |
| `PlotterAt(i int) *TrendPlotter` | Returns the plotter at index `i` (or nil) |
| `Plotters() []*TrendPlotter` | Returns all plotters |
| `SetXRange(start, end time.Time)` | Sets the shared visible time window (zero = auto-fit) |
| `SetTimeFormat(format string)` | Sets the cursor timestamp / time label format |
| `SetCursorTime(t time.Time)` | Sets the shared cursor (zero = clear) |
| `ZoomIn()` / `ZoomOut()` | Zoom in/out around the window center (golden-ratio steps) |
| `PanLeft()` / `PanRight()` | Pan the window by 10% of its span |
| `ZoomFull()` | Reset to auto-fit the union of all data |
| `Refresh()` | Refreshes the widget |

#### Plotter methods

| Method | Description |
|--------|-------------|
| `SetSeries(series []TrendSeries)` | Replaces all series on this plotter |
| `AddSeries(s TrendSeries)` | Appends a series |
| `RemoveSeries(index int)` | Removes a series by index |
| `Series() []TrendSeries` | Returns the current series |
| `SetTitle(title string)` | Sets the plot title (overlaid, top-center) |
| `SetUnit(unit string)` | Sets the fallback unit label |
| `SetShowGrid(show bool)` | Toggles horizontal gridlines |
| `SetShowYLabels(show bool)` | Toggles Y-axis labels |
| `SetGridColor(c color.Color)` | Sets the gridline color |
| `SetLabelColor(c color.Color)` | Sets the label color |
| `SetBaselineColor(c color.Color)` | Sets the zero-baseline color |

#### Shared X axis

All plotters share one time window. `SetXRange` sets it explicitly; passing zero times auto-fits to the union of all plotter data:

```go
mgr.SetXRange(trendStart, trendNow)              // explicit
mgr.SetXRange(time.Time{}, time.Time{})          // auto-fit
```

#### Shared cursor

The manager owns a single cursor time that all plotters draw. Moving the mouse over any plotter updates it everywhere (each plotter shows the series value readout at the cursor). Set it programmatically with `SetCursorTime(t)`, clear it with `SetCursorTime(time.Time{})`.

#### Zoom / pan (keyboard)

Hover a plot to focus it, then:
- `+` / `-` zoom in / out (golden-ratio steps)
- `←` / `→` pan left / right
- `↑` reset to full zoom (auto-fit)

Programmatic equivalents: `ZoomIn()`, `ZoomOut()`, `PanLeft()`, `PanRight()`, `ZoomFull()`.

---

## Common Features

### Data Publisher / Listener

All dashboard widgets embed `dataconnector.DataListenerBase` and support live data updates:

```go
// Set a data publisher for live updates
widget.SetPublisher(publisher)

// Stop receiving updates
widget.StopListening()
```

### Animation

All widgets support smooth value animations using Fyne's animation system with the `fyne.AnimationEaseOut` curve.

### Text Rendering

All labels (titles, axis labels, values, legends) are rendered as native `canvas.Text` objects. This provides:
- Full Unicode support (including unit symbols like `°C`, arrows, and non-ASCII text).
- Crisp text at any display resolution, independent of the raster scaling.

### MinSize

Each widget defines a minimum size constraint. Typical minimum sizes:
- KPICard: 150x100
- BulletGraph: 200x70
- Tachometer: 200x200
- BarGraph: 300x200 (grows with entry count)
- RadarChart: 350x350
- ScatterPlot: 320x320
- TrendManager: 480x560 (sized for 4 plotters; fewer expand to fill it, more grow its height)

---

## Examples

### Basic Dashboard with KPICards

```go
package main

import (
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/container"

    "github.com/acs48/wesktop/dashboards"
)

func main() {
    myApp := app.New()
    myWindow := myApp.NewWindow("Dashboard")
    myWindow.Resize(fyne.NewSize(800, 600))

    kpi1 := dashboards.NewKPICard("Revenue", 125000)
    kpi1.SetValueFormat("%.0f")
    kpi1.SetValueUnit("$")
    kpi1.SetDelta(12.5, dashboards.KPITrendUp)
    kpi1.SetDeltaType(dashboards.DeltaTypePercentage)
    kpi1.SetSparklineData([]float64{100, 110, 105, 120, 115, 125, 130})

    kpi2 := dashboards.NewKPICard("Users", 4520)
    kpi2.SetValueFormat("%.0f")
    kpi2.SetDelta(-3.2, dashboards.KPITrendDown)
    kpi2.SetDeltaType(dashboards.DeltaTypePercentage)

    kpi3 := dashboards.NewKPICard("Orders", 890)
    kpi3.SetValueFormat("%.0f")
    kpi3.SetDelta(5.7, dashboards.KPITrendUp)
    kpi3.SetDeltaType(dashboards.DeltaTypePercentage)

    cards := container.NewGridWithRows(1, kpi1, kpi2, kpi3)
    myWindow.SetContent(cards)
    myWindow.ShowAndRun()
}
```

### BarGraph with Fixed Scale

```go
barGraph := dashboards.NewBarGraph("Monthly Sales", dashboards.BarOrientationVertical)
barGraph.SetScaleMax(100)
barGraph.SetEntries([]dashboards.BarEntry{
    {Label: "Jan", Value: 20},
    {Label: "Feb", Value: 40},
    {Label: "Mar", Value: 60},
    {Label: "Apr", Value: 30},
    {Label: "May", Value: 80},
    {Label: "Jun", Value: 50},
})
```

### Tachometer with Zones

```go
tacho := dashboards.NewTachometer("CPU Load", 0, 100, 65)
tacho.SetUnit("%")
tacho.AddZone(0, 50, theme.Color(theme.ColorNamePrimary))
tacho.AddZone(50, 80, color.NRGBA{R: 255, G: 180, B: 50, A: 255})
tacho.AddZone(80, 100, theme.Color(theme.ColorNameError))
```

### DonutChart

```go
donut := dashboards.NewDonutChart("Market Share")
donut.SetSegments([]dashboards.DonutSegment{
    {Label: "Product A", Value: 35, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
    {Label: "Product B", Value: 25, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
    {Label: "Product C", Value: 20, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
    {Label: "Other", Value: 20, Color: color.NRGBA{R: 200, G: 200, B: 200, A: 255}},
})
donut.SetShowLegend(true)
```

### RadarChart with Multiple Series

```go
radar := dashboards.NewRadarChart("Skills")
radar.SetAxes([]dashboards.RadarAxis{
    {Label: "Design", Max: 100},
    {Label: "Development", Max: 100},
    {Label: "Testing", Max: 100},
    {Label: "DevOps", Max: 100},
    {Label: "Management", Max: 100},
})
radar.SetSeries([]dashboards.RadarSeries{
    {Name: "Team A", Values: []float64{85, 90, 70, 60, 75}, Fill: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
    {Name: "Team B", Values: []float64{70, 75, 85, 80, 65}, Fill: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
})
```

### CircularProgress

```go
progress := dashboards.NewCircularProgress(0, 100, 75)
progress.SetRingColor(theme.Color(theme.ColorNamePrimary))
progress.SetStrokeWidth(12)
progress.SetShowPercentage(true)
```

### BulletGraph

```go
bullet := dashboards.NewBulletGraph("Sales Performance", 0, 100, 75)
bullet.SetZones([]dashboards.BulletZone{
    {From: 0, To: 40, Color: color.NRGBA{R: 200, G: 200, B: 200, A: 100}},
    {From: 40, To: 70, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 100}},
    {From: 70, To: 100, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 100}},
})
bullet.SetTarget(85)
```

### Histogram

```go
hist := dashboards.NewHistogram("Distribution", data) // data is []float64
hist.SetShowGrid(true)
hist.SetShowLabels(true)
hist.SetShowNormal(true) // overlay normal distribution curve
```

### RangeRadar with Machinery Monitoring

```go
rangeRadar := dashboards.NewRangeRadar("Engine Health")
// Each axis: RangeMin/RangeMax define full scale, BandMin/BandMax define typical band
rangeRadar.SetAxes([]dashboards.RangeRadarAxis{
    {Label: "Temp (°C)",     RangeMin: 0,   RangeMax: 150, BandMin: 80,  BandMax: 100},
    {Label: "Pressure (bar)", RangeMin: 0,  RangeMax: 5,   BandMin: 2.5, BandMax: 3.5},
    {Label: "RPM",           RangeMin: 0,   RangeMax: 4000, BandMin: 2800, BandMax: 3200},
    {Label: "Fuel Flow (L/h)", RangeMin: 0, RangeMax: 40,  BandMin: 18,  BandMax: 25},
    {Label: "Vibration (mm/s)", RangeMin: 0, RangeMax: 10, BandMin: 0,   BandMax: 4.5},
    {Label: "Oil Temp (°C)", RangeMin: 0,   RangeMax: 120, BandMin: 60,  BandMax: 85},
})
// Temp (108) and Vibration (6.2) are out of the typical band -> red markers
rangeRadar.SetStatus(dashboards.RangeRadarStatus{
    Name:   "Current",
    Values: []float64{108, 3.0, 3100, 22, 6.2, 75},
})
rangeRadar.SetOutOfRangeColor(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
rangeRadar.SetShowDeviation(true)
rangeRadar.SetShowValues(true)
```

### LinearRange

```go
axes := []dashboards.RangeRadarAxis{
    {Label: "Temp",    RangeMin: 0, RangeMax: 150, BandMin: 80,  BandMax: 100},
    {Label: "Pressure", RangeMin: 0, RangeMax: 5,   BandMin: 2.5, BandMax: 3.5},
    {Label: "RPM",     RangeMin: 0, RangeMax: 4000, BandMin: 2800, BandMax: 3200},
    {Label: "Fuel",    RangeMin: 0, RangeMax: 40,  BandMin: 15,  BandMax: 25},
}
linearRange := dashboards.NewLinearRange("Instrument Panel")
linearRange.SetAxes(axes)
linearRange.SetStatus(dashboards.RangeRadarStatus{
    Name:   "Current",
    Values: []float64{92, 3.1, 3200, 22},
})
// Shows out-of-range count
fmt.Println("Out of range:", linearRange.GetOutOfRangeCount())
```

### SparkLine

```go
spark := dashboards.NewSparkLine("Trend", []float64{10, 15, 13, 17, 14, 20, 18, 22, 25, 23})
spark.SetLineColor(theme.Color(theme.ColorNamePrimary))
spark.SetMode(dashboards.SparkLineModeSmoothArea)
```

### TrendManager (stacked time series)

```go
mgr := dashboards.NewTrendManager()

// Plot 1: PV + SP overlaid on a shared Y axis
p1 := mgr.AddPlotter()
p1.SetTitle("Process")
p1.SetUnit("°C")
p1.AddSeries(dashboards.TrendSeries{Tag: "PV", Points: pvPts, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}})
p1.AddSeries(dashboards.TrendSeries{Tag: "SP", Points: spPts, Color: color.NRGBA{R: 220, G: 50, B: 50, A: 255}})

// Plot 2: a dense sensor on its own Y axis, using min/max bands
p2 := mgr.AddPlotter()
p2.SetTitle("Vibration")
p2.SetUnit("mm/s")
p2.AddSeries(dashboards.TrendSeries{
    Tag: "VIB", Points: noisePts, Aggregate: dashboards.TrendAggMinMax,
})

mgr.SetXRange(startTime, endTime) // or zero times for auto-fit
```

### ScatterPlot (X-Y of two time series)

```go
n := 20
start := time.Now()
xSeries := make([]dashboards.ScatterPoint, n)
ySeries := make([]dashboards.ScatterPoint, n)
for i := 0; i < n; i++ {
    xv := float64(i)
    xSeries[i] = dashboards.ScatterPoint{T: start.Add(time.Duration(i) * time.Second), V: xv}
    ySeries[i] = dashboards.ScatterPoint{T: start.Add(time.Duration(i) * time.Second), V: -2*xv + 10}
}

scatter := dashboards.NewScatterPlot("Line y = -2x + 10")
scatter.SetSeries(xSeries, ySeries)
scatter.SetTags("X", "Y")
scatter.SetPointColor(color.NRGBA{R: 100, G: 180, B: 100, A: 255})
```

---

## Raster Helper

The package provides a raster source helper for custom rendering:

```go
func NewScalingRasterSource(img **image.NRGBA) func(w, h int) image.Image
```

Creates a raster image source callback that scales the provided NRGBA image via nearest-neighbor sampling whenever the raster's requested size changes. The callback reuses the backing buffer where possible to avoid per-frame allocations. Used internally by all dashboard widgets for efficient rendering.

---

## License

See [LICENSE](../LICENSE) in the parent directory.
