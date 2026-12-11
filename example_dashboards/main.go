// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

// example_dashboards demonstrates dashboard widgets: BarGraph, Tachometer,
// CircularProgress, DonutChart, RadarChart, BulletGraph, SparkLine, GanttChart,
// RangeRadar, and LinearRange.
// Each widget is shown in a clean horizontal layout with a "Animate" button
// to trigger smooth value changes.
// Run with: go run main.go

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
	"github.com/acs48/wesktop/dashboards"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	myApp := app.New()
	myWindow := myApp.NewWindow("Dashboard Widgets Demo")
	myWindow.Resize(fyne.NewSize(1200, 750))

	// --- 1. BarGraph (fixed scale 100) ---
	barGraph := dashboards.NewBarGraph("Sales", dashboards.BarOrientationVertical)
	barGraph.SetScaleMax(100)
	barGraph.SetEntries([]dashboards.BarEntry{
		{Label: "Jan", Value: 20, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "Feb", Value: 40, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "Mar", Value: 60, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "Apr", Value: 30, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "May", Value: 80, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "Jun", Value: 50, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
	})

	// --- 1b. BarGraph (auto scale – max based on highest bar) ---
	barGraphAuto := dashboards.NewBarGraph("Auto Scale", dashboards.BarOrientationVertical)
	barGraphAuto.SetScaleMax(0) // auto
	barGraphAuto.SetEntries([]dashboards.BarEntry{
		{Label: "Q1", Value: 4.5, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		{Label: "Q2", Value: 7.2, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		{Label: "Q3", Value: 3.8, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		{Label: "Q4", Value: 9.1, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
	})

	// --- 1c. BarGraph (horizontal) ---
	barGraphH := dashboards.NewBarGraph("Regional", dashboards.BarOrientationHorizontal)
	barGraphH.SetScaleMax(100)
	barGraphH.SetEntries([]dashboards.BarEntry{
		{Label: "North", Value: 85, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
		{Label: "South", Value: 62, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
		{Label: "East", Value: 47, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
		{Label: "West", Value: 73, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
	})

	// --- 2. Tachometer ---
	tach := dashboards.NewTachometer("Speed", 0, 240, 120)
	tach.SetUnit(" km/h")
	tach.SetNeedleColor(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
	tach.SetShowTicks(true)
	tach.AddZone(0, 120, color.NRGBA{R: 50, G: 200, B: 50, A: 255})
	tach.AddZone(120, 180, color.NRGBA{R: 255, G: 200, B: 50, A: 255})
	tach.AddZone(180, 240, color.NRGBA{R: 220, G: 50, B: 50, A: 255})

	// --- 3. CircularProgress ---
	circProg := dashboards.NewCircularProgress(0, 100, 72)
	circProg.SetRingColor(color.NRGBA{R: 50, G: 180, B: 220, A: 255})
	circProg.SetStrokeWidth(12)
	circProg.SetShowPercentage(true)
	circProg.SetUnit("%")
	circProg.SetTitle("CPU")

	// --- 5. RadarChart ---
	radar := dashboards.NewRadarChart("Skills")
	radar.SetAxes([]dashboards.RadarAxis{
		{Label: "Speed", Max: 100},
		{Label: "Strength", Max: 100},
		{Label: "Defense", Max: 100},
		{Label: "Magic", Max: 100},
		{Label: "Stamina", Max: 100},
		{Label: "Luck", Max: 100},
	})
	radar.SetSeries([]dashboards.RadarSeries{
		{
			Name:    "Player A",
			Values:  []float64{85, 60, 70, 40, 75, 55},
			Fill:    color.NRGBA{R: 70, G: 130, B: 180, A: 255},
			Stroke:  color.NRGBA{R: 50, G: 100, B: 150, A: 255},
			Opacity: 0.25,
		},
		{
			Name:    "Player B",
			Values:  []float64{50, 80, 55, 90, 45, 70},
			Fill:    color.NRGBA{R: 255, G: 100, B: 100, A: 255},
			Stroke:  color.NRGBA{R: 200, G: 70, B: 70, A: 255},
			Opacity: 0.2,
		},
	})

	// --- 6. BulletGraph ---
	bullet1 := dashboards.NewBulletGraph("Revenue", 0, 100, 67)
	bullet1.SetUnit(" k")
	bullet1.SetTarget(80)
	bullet1.AddZone(0, 40, color.NRGBA{R: 220, G: 220, B: 220, A: 255})
	bullet1.AddZone(40, 70, color.NRGBA{R: 255, G: 200, B: 50, A: 255})
	bullet1.AddZone(70, 100, color.NRGBA{R: 50, G: 200, B: 50, A: 255})

	bullet2 := dashboards.NewBulletGraph("Performance", 0, 100, 45)
	bullet2.SetBarHeight(20)
	bullet2.SetValueColor(color.NRGBA{R: 100, G: 180, B: 100, A: 255})
	bullet2.SetTarget(75)
	bullet2.AddZone(0, 50, color.NRGBA{R: 220, G: 220, B: 220, A: 255})
	bullet2.AddZone(50, 80, color.NRGBA{R: 255, G: 200, B: 50, A: 255})
	bullet2.AddZone(80, 100, color.NRGBA{R: 50, G: 200, B: 50, A: 255})

	bullet3 := dashboards.NewBulletGraph("Satisfaction", 0, 100, 88)
	bullet3.SetBarHeight(12)
	bullet3.SetValueColor(color.NRGBA{R: 255, G: 180, B: 50, A: 255})
	bullet3.SetTarget(90)
	bullet3.SetTargetColor(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
	bullet3.AddZone(0, 60, color.NRGBA{R: 220, G: 50, B: 50, A: 180})
	bullet3.AddZone(60, 85, color.NRGBA{R: 255, G: 200, B: 50, A: 180})
	bullet3.AddZone(85, 100, color.NRGBA{R: 50, G: 200, B: 50, A: 180})

	// --- 7. SparkLine (line chart) ---
	sparkLineData := []float64{12, 18, 14, 22, 28, 24, 32, 38, 35, 42, 48, 55}
	sparkLine := dashboards.NewSparkLine("Monthly Revenue", sparkLineData)
	sparkLine.SetLineColor(color.NRGBA{R: 70, G: 130, B: 180, A: 255})
	sparkLine.SetShowPoints(true)
	sparkLine.SetShowGrid(true)
	sparkLine.SetShowXLabels(true)
	sparkLine.SetShowYLabels(true)
	sparkLine.SetShowMinMax(true)
	sparkLine.SetAnimateDraw(true)
	sparkLine.SetAnimationDuration(800)
	sparkLine.SetLabels([]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"})

	// --- 7b. SparkLine (smooth area) ---
	sparkAreaData := []float64{30, 25, 35, 40, 33, 45, 50, 48, 55, 60, 58, 65}
	sparkArea := dashboards.NewSparkLine("User Growth", sparkAreaData)
	sparkArea.SetMode(dashboards.SparkLineModeSmoothArea)
	sparkArea.SetLineColor(color.NRGBA{R: 100, G: 180, B: 100, A: 255})
	sparkArea.SetAreaColor(color.NRGBA{R: 100, G: 180, B: 100, A: 80})
	sparkArea.SetShowPoints(false)
	sparkArea.SetShowGrid(true)
	sparkArea.SetShowXLabels(true)
	sparkArea.SetShowYLabels(true)
	sparkArea.SetShowMinMax(true)
	sparkArea.SetAnimateDraw(true)
	sparkArea.SetAnimationDuration(800)

	// --- 4. DonutChart ---
	donut := dashboards.NewDonutChart("Traffic")
	donut.SetStrokeWidth(24)
	donut.SetShowLegend(true)
	donut.SetShowValues(true)
	donut.SetSegments([]dashboards.DonutSegment{
		{Label: "Direct", Value: 35, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
		{Label: "Organic", Value: 28, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		{Label: "Referral", Value: 18, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
		{Label: "Social", Value: 12, Color: color.NRGBA{R: 255, G: 100, B: 100, A: 255}},
		{Label: "Email", Value: 7, Color: color.NRGBA{R: 180, G: 100, B: 255, A: 255}},
	})

	// --- 8. KPICard ---
	kpi1 := dashboards.NewKPICard("Revenue", 124500)
	kpi1.SetValueFormat("%.0f")
	kpi1.SetValueUnit("$")
	kpi1.SetDelta(12.5, dashboards.KPITrendUp)
	kpi1.SetDeltaType(dashboards.DeltaTypePercentage)
	kpi1.SetSparklineData([]float64{80, 85, 78, 92, 95, 88, 102, 110, 105, 115, 120, 124.5})

	kpi2 := dashboards.NewKPICard("Users", 3842)
	kpi2.SetValueFormat("%.0f")
	kpi2.SetDelta(-2.3, dashboards.KPITrendDown)
	kpi2.SetDeltaType(dashboards.DeltaTypePercentage)
	kpi2.SetSparklineData([]float64{4200, 4100, 4050, 3980, 4000, 3920, 3890, 3870, 3860, 3850, 3845, 3842})

	kpi3 := dashboards.NewKPICard("Latency", 42)
	kpi3.SetValueFormat("%.0f")
	kpi3.SetValueUnit(" ms")
	kpi3.SetDelta(0, dashboards.KPITrendNeutral)
	kpi3.SetDeltaType(dashboards.DeltaTypeAbsolute)

	kpi4 := dashboards.NewKPICard("Uptime", 99.95)
	kpi4.SetValueFormat("%.2f")
	kpi4.SetValueUnit("%")
	kpi4.SetDelta(0.02, dashboards.KPITrendUp)
	kpi4.SetDeltaType(dashboards.DeltaTypeAbsolute)

	// --- 9. Histogram ---
	histogramData := []float64{
		23, 45, 67, 12, 89, 34, 56, 78, 90, 11,
		25, 47, 69, 13, 88, 36, 58, 77, 92, 15,
		28, 42, 65, 18, 85, 38, 52, 73, 95, 20,
		30, 48, 62, 22, 82, 35, 55, 70, 98, 25,
		27, 44, 68, 16, 86, 33, 59, 74, 91, 19,
	}
	histogram := dashboards.NewHistogram("Data Distribution", histogramData)
	histogram.SetBinCount(10)
	histogram.SetShowLabels(true)
	histogram.SetShowGrid(true)
	histogram.SetShowValues(true)
	histogram.SetShowNormal(true)
	histogram.SetDefaultColor(color.NRGBA{R: 70, G: 130, B: 180, A: 200})
	histogram.SetBarGap(2)

	// --- 9b. GanttChart ---
	now := time.Now()
	gantt := dashboards.NewGanttChart("Project Timeline")
	gantt.SetTasks([]dashboards.GanttTask{
		{
			Name:     "Requirements",
			Start:    now.AddDate(0, 0, -10),
			End:      now.AddDate(0, 0, -5),
			Progress: 1.0,
		},
		{
			Name:     "Design",
			Start:    now.AddDate(0, 0, -6),
			End:      now.AddDate(0, 0, -1),
			Progress: 0.85,
		},
		{
			Name:     "Development",
			Start:    now.AddDate(0, 0, -2),
			End:      now.AddDate(0, 0, 10),
			Progress: 0.30,
		},
		{
			Name:     "Testing",
			Start:    now.AddDate(0, 0, 5),
			End:      now.AddDate(0, 0, 15),
			Progress: 0.0,
		},
		{
			Name:     "Deployment",
			Start:    now.AddDate(0, 0, 12),
			End:      now.AddDate(0, 0, 18),
			Progress: 0.0,
		},
		{
			Name:     "Verification",
			Start:    now.AddDate(0, 0, 12),
			End:      now.AddDate(0, 0, 18),
			Progress: 1.0,
		},
	})
	gantt.SetRowHeight(36)
	gantt.AnimateProgress()

	// --- 9d. RangeRadar (machinery health monitoring with min-max bands) ---
	// Each axis has independent units and scale ranges.
	// RangeMin/RangeMax define the full scale (center → outer edge of chart).
	// BandMin/BandMax define the "typical" operating band drawn as a green ring.
	rangeRadar := dashboards.NewRangeRadar("Engine Health")
	rangeRadar.SetAxes([]dashboards.RangeRadarAxis{
		{Label: "Temp (°C)", RangeMin: 0, RangeMax: 150, BandMin: 80, BandMax: 100},
		{Label: "Pressure (bar)", RangeMin: 0, RangeMax: 5, BandMin: 2.5, BandMax: 3.5},
		{Label: "RPM", RangeMin: 0, RangeMax: 4000, BandMin: 2800, BandMax: 3200},
		{Label: "Fuel Flow (L/h)", RangeMin: 0, RangeMax: 40, BandMin: 18, BandMax: 25},
		{Label: "Vibration (mm/s)", RangeMin: 0, RangeMax: 10, BandMin: 0, BandMax: 4.5},
		{Label: "Oil Temp (°C)", RangeMin: 0, RangeMax: 120, BandMin: 60, BandMax: 85},
	})
	// Current readings: Temp (108) and Vibration (6.2) are out of typical band → red markers
	rangeRadar.SetStatus(dashboards.RangeRadarStatus{
		Name:   "Current",
		Values: []float64{108, 3.0, 3100, 22, 6.2, 75},
		Color:  color.NRGBA{R: 50, G: 200, B: 100, A: 255},
	})
	rangeRadar.SetOutOfRangeColor(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
	rangeRadar.SetShowValues(true)
	rangeRadar.SetShowDeviation(true)

	// --- 9e. LinearRange (same axes as RangeRadar, horizontal layout) ---
	// LinearRange shows the same per-axis band concept as RangeRadar but in a
	// horizontal layout: each axis is a vertical column placed side-by-side.
	// This is ideal for many variables where the circular radar would be crowded.
	linearRange := dashboards.NewLinearRange("Engine Health (Linear)")
	linearRange.SetAxes([]dashboards.RangeRadarAxis{
		{Label: "Temp (°C)", RangeMin: 0, RangeMax: 150, BandMin: 80, BandMax: 100},
		{Label: "Pressure", RangeMin: 0, RangeMax: 5, BandMin: 2.5, BandMax: 3.5},
		{Label: "RPM", RangeMin: 0, RangeMax: 4000, BandMin: 2800, BandMax: 3200},
		{Label: "Fuel Flow", RangeMin: 0, RangeMax: 40, BandMin: 18, BandMax: 25},
		{Label: "Vibration", RangeMin: 0, RangeMax: 10, BandMin: 0, BandMax: 4.5},
		{Label: "Oil Temp", RangeMin: 0, RangeMax: 120, BandMin: 60, BandMax: 85},
	})
	// Same current readings as the RangeRadar above
	linearRange.SetStatus(dashboards.RangeRadarStatus{
		Name:   "Current",
		Values: []float64{108, 3.0, 3100, 22, 6.2, 75},
		Color:  color.NRGBA{R: 50, G: 200, B: 100, A: 255},
	})
	linearRange.SetOutOfRangeColor(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
	linearRange.SetShowDeviation(true)

	// --- 9c. GanttChart (short timeline, minute granularity) ---
	// Center tasks around 'now' so the "today" vertical line is visible
	ganttShort := dashboards.NewGanttChart("Machinery Startup Procedure")
	//ganttShort.SetGranularity(dashboards.GanttGranularityMinutes)
	//ganttShort.SetDateFormat("15:04")
	//ganttShort.SetGridLinesCount(12)
	ganttShort.SetTasks([]dashboards.GanttTask{
		{
			Name:     "Pre-Startup Check",
			Start:    now.Add(-45 * time.Minute),
			End:      now.Add(-20 * time.Minute),
			Progress: 1.0,
		},
		{
			Name:     "Fuel Priming",
			Start:    now.Add(-20 * time.Minute),
			End:      now.Add(-5 * time.Minute),
			Progress: 1.0,
		},
		{
			Name:     "Engine Ignition",
			Start:    now.Add(-5 * time.Minute),
			End:      now.Add(10 * time.Minute),
			Progress: 0.67,
		},
		{
			Name:     "Warm-Up Phase",
			Start:    now.Add(10 * time.Minute),
			End:      now.Add(30 * time.Minute),
			Progress: 0.0,
		},
		{
			Name:     "Load Ramp-Up",
			Start:    now.Add(30 * time.Minute),
			End:      now.Add(50 * time.Minute),
			Progress: 0.0,
		},
	})
	ganttShort.SetRowHeight(36)
	ganttShort.AnimateProgress()

	// --- 10. TrendManager + TrendPlotter (stacked time series) ---
	// Build a week of 10-second samples (~60k points) to exercise per-pixel
	// aggregation. PV and SP overlay in one plotter on a shared auto scale; a
	// dense noisy sensor uses MinMax bands in a separate plotter (different Y
	// scale); a sparse series uses Avg.
	trendNow := time.Now()
	trendStart := trendNow.AddDate(0, 0, -7) // 1 week ago
	totalSamples := 7 * 24 * 3600 / 10       // 60480 samples at 10s interval
	pvPts := make([]dashboards.TrendPoint, totalSamples)
	spPts := make([]dashboards.TrendPoint, totalSamples)
	noisePts := make([]dashboards.TrendPoint, totalSamples)
	for i := 0; i < totalSamples; i++ {
		t := trendStart.Add(time.Duration(i) * 10 * time.Second)
		// A slowly drifting process value with a step change
		base := 50 + 30*math.Sin(float64(i)/2000)
		pvPts[i] = dashboards.TrendPoint{T: t, V: base + float64(rand.Intn(10)) - 5}
		spPts[i] = dashboards.TrendPoint{T: t, V: 60}
		// Noisy sensor
		noisePts[i] = dashboards.TrendPoint{T: t, V: 10 + float64(rand.Intn(80)) + 5*math.Sin(float64(i)/500)}
	}

	trend := dashboards.NewTrendManager()
	trend.SetXRange(trendStart, trendNow)

	trendProcess := trend.AddPlotter()
	trendProcess.SetTitle("Process")
	trendProcess.SetUnit("°C")
	trendProcess.AddSeries(dashboards.TrendSeries{Tag: "PV", Description: "Process Value", Unit: "°C", Points: pvPts, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}})
	trendProcess.AddSeries(dashboards.TrendSeries{Tag: "SP", Description: "Setpoint", Unit: "°C", Points: spPts, Color: color.NRGBA{R: 220, G: 50, B: 50, A: 255}})

	trendVibration := trend.AddPlotter()
	trendVibration.SetTitle("Vibration")
	trendVibration.SetUnit("mm/s")
	trendVibration.AddSeries(dashboards.TrendSeries{Tag: "VIB", Description: "Vibration sensor (min/max)", Unit: "mm/s", Points: noisePts, Aggregate: dashboards.TrendAggMinMax, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}})

	trendSparse := trend.AddPlotter()
	trendSparse.SetTitle("Sparse")
	trendSparse.SetUnit("bar")
	trendSparse.AddSeries(dashboards.TrendSeries{Tag: "PR", Description: "Sparse pressure (avg)", Unit: "bar", Points: []dashboards.TrendPoint{
		{T: trendStart, V: 2.0},
		{T: trendStart.Add(24 * time.Hour), V: 2.4},
		{T: trendStart.Add(48 * time.Hour), V: 2.1},
		{T: trendStart.Add(72 * time.Hour), V: 2.8},
		{T: trendStart.Add(96 * time.Hour), V: 2.3},
		{T: trendStart.Add(120 * time.Hour), V: 2.6},
		{T: trendStart.Add(144 * time.Hour), V: 2.2},
	}, Aggregate: dashboards.TrendAggAvg, Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}})

	// --- 11. ScatterPlot (X-Y of two time series) ---
	// A small dataset aligned on the line y = -2x + 10, so the relationship is obvious.
	const scatterN = 20
	scatterStart := time.Now()
	scatterX := make([]dashboards.ScatterPoint, scatterN)
	scatterY := make([]dashboards.ScatterPoint, scatterN)
	for i := 0; i < scatterN; i++ {
		xv := float64(i)
		scatterX[i] = dashboards.ScatterPoint{T: scatterStart.Add(time.Duration(i) * time.Second), V: xv}
		scatterY[i] = dashboards.ScatterPoint{T: scatterStart.Add(time.Duration(i) * time.Second), V: -2*xv + 10}
	}
	scatter := dashboards.NewScatterPlot("Line y = -2x + 10")
	scatter.SetSeries(scatterX, scatterY)
	scatter.SetTags("X", "Y")
	scatter.SetPointColor(color.NRGBA{R: 100, G: 180, B: 100, A: 255})
	scatter.SetPointRadius(4)

	// --- Animate button ---
	btn := widget.NewButton("⟳ Animate", func() {
		// Randomize KPI cards
		kpi1.SetValue(float64(80000 + rand.Intn(60000)))
		kpi1.SetDelta(float64(rand.Intn(30))-10, dashboards.KPITrend(rand.Intn(3)))
		kpi1.SetSparklineData(func() []float64 {
			d := make([]float64, 12)
			for i := range d {
				d[i] = float64(60 + rand.Intn(70))
			}
			return d
		}())

		kpi2.SetValue(float64(2000 + rand.Intn(4000)))
		kpi2.SetDelta(float64(rand.Intn(20))-10, dashboards.KPITrend(rand.Intn(3)))

		kpi3.SetValue(float64(20 + rand.Intn(80)))
		kpi3.SetDelta(0, dashboards.KPITrendNeutral)

		kpi4.SetValue(99 + float64(rand.Intn(100))/100)
		kpi4.SetDelta(float64(rand.Intn(50))/100, dashboards.KPITrendUp)

		// Randomize fixed-scale bar graph
		entries := []dashboards.BarEntry{}
		for _, m := range []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"} {
			entries = append(entries, dashboards.BarEntry{
				Label: m,
				Value: float64(rand.Intn(100)),
				Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255},
			})
		}
		barGraph.SetEntries(entries)

		// Randomize auto-scale bar graph
		barGraphAuto.SetEntries([]dashboards.BarEntry{
			{Label: "Q1", Value: float64(rand.Intn(20)) + 1, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
			{Label: "Q2", Value: float64(rand.Intn(20)) + 1, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
			{Label: "Q3", Value: float64(rand.Intn(20)) + 1, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
			{Label: "Q4", Value: float64(rand.Intn(20)) + 1, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		})

		// Randomize horizontal bar graph
		barGraphH.SetEntries([]dashboards.BarEntry{
			{Label: "North", Value: float64(rand.Intn(100)), Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
			{Label: "South", Value: float64(rand.Intn(100)), Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
			{Label: "East", Value: float64(rand.Intn(100)), Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
			{Label: "West", Value: float64(rand.Intn(100)), Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
		})

		// Randomize tachometer
		tach.SetValue(float64(rand.Intn(240)))

		// Randomize circular progress
		circProg.SetValue(float64(rand.Intn(100)))

		// Randomize donut chart
		donut.SetSegments([]dashboards.DonutSegment{
			{Label: "Direct", Value: float64(rand.Intn(50)), Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
			{Label: "Organic", Value: float64(rand.Intn(50)), Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
			{Label: "Referral", Value: float64(rand.Intn(50)), Color: color.NRGBA{R: 255, G: 180, B: 50, A: 255}},
			{Label: "Social", Value: float64(rand.Intn(50)), Color: color.NRGBA{R: 255, G: 100, B: 100, A: 255}},
			{Label: "Email", Value: float64(rand.Intn(50)), Color: color.NRGBA{R: 180, G: 100, B: 255, A: 255}},
		})

		// Randomize radar chart
		radar.SetSeries([]dashboards.RadarSeries{
			{
				Name:    "Player A",
				Values:  []float64{float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100))},
				Fill:    color.NRGBA{R: 70, G: 130, B: 180, A: 255},
				Stroke:  color.NRGBA{R: 50, G: 100, B: 150, A: 255},
				Opacity: 0.25,
			},
			{
				Name:    "Player B",
				Values:  []float64{float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100)), float64(rand.Intn(100))},
				Fill:    color.NRGBA{R: 255, G: 100, B: 100, A: 255},
				Stroke:  color.NRGBA{R: 200, G: 70, B: 70, A: 255},
				Opacity: 0.2,
			},
		})

		// Randomize bullet graphs
		bullet1.SetValue(float64(rand.Intn(100)))
		bullet2.SetValue(float64(rand.Intn(100)))
		bullet3.SetValue(float64(rand.Intn(100)))

		// Randomize sparkline
		slData := make([]float64, 12)
		for i := range slData {
			slData[i] = float64(10 + rand.Intn(50))
		}
		sparkLine.SetValue(slData)

		// Randomize spark area
		saData := make([]float64, 12)
		for i := range saData {
			saData[i] = float64(10 + rand.Intn(60))
		}
		sparkArea.SetValue(saData)

		// Randomize histogram data
		histData := make([]float64, 60)
		for i := range histData {
			histData[i] = float64(10 + rand.Intn(90))
		}
		histogram.SetData(histData)

		// Randomize RangeRadar status values (some in-range, some out-of-range)
		rangeRadar.SetStatus(dashboards.RangeRadarStatus{
			Name: "Current",
			Values: []float64{
				float64(60 + rand.Intn(100)),                        // Temp: band 80-100, scale 0-150
				float64(1+rand.Intn(4)) + float64(rand.Intn(10))/10, // Pressure: band 2.5-3.5, scale 0-5
				float64(2000 + rand.Intn(2500)),                     // RPM: band 2800-3200, scale 0-4000
				float64(5 + rand.Intn(35)),                          // Fuel Flow: band 18-25, scale 0-40
				float64(rand.Intn(10)),                              // Vibration: band 0-4.5, scale 0-10
				float64(40 + rand.Intn(80)),                         // Oil Temp: band 60-85, scale 0-120
			},
			Color: color.NRGBA{R: 50, G: 200, B: 100, A: 255},
		})

		// Randomize LinearRange with same values as RangeRadar
		linearRange.SetStatus(dashboards.RangeRadarStatus{
			Name: "Current",
			Values: []float64{
				float64(60 + rand.Intn(100)),                        // Temp: band 80-100, scale 0-150
				float64(1+rand.Intn(4)) + float64(rand.Intn(10))/10, // Pressure: band 2.5-3.5, scale 0-5
				float64(2000 + rand.Intn(2500)),                     // RPM: band 2800-3200, scale 0-4000
				float64(5 + rand.Intn(35)),                          // Fuel Flow: band 18-25, scale 0-40
				float64(rand.Intn(10)),                              // Vibration: band 0-4.5, scale 0-10
				float64(40 + rand.Intn(80)),                         // Oil Temp: band 60-85, scale 0-120
			},
			Color: color.NRGBA{R: 50, G: 200, B: 100, A: 255},
		})

		// Randomize GanttChart progress
		gantt.SetTasks(func() []dashboards.GanttTask {
			tasks := []dashboards.GanttTask{
				{
					Name:     "Requirements",
					Start:    now.AddDate(0, 0, -10),
					End:      now.AddDate(0, 0, -5),
					Progress: float64(rand.Intn(101)) / 100,
				},
				{
					Name:     "Design",
					Start:    now.AddDate(0, 0, -6),
					End:      now.AddDate(0, 0, -1),
					Progress: float64(rand.Intn(101)) / 100,
				},
				{
					Name:     "Development",
					Start:    now.AddDate(0, 0, -2),
					End:      now.AddDate(0, 0, 10),
					Progress: float64(rand.Intn(101)) / 100,
				},
				{
					Name:     "Testing",
					Start:    now.AddDate(0, 0, 5),
					End:      now.AddDate(0, 0, 15),
					Progress: float64(rand.Intn(101)) / 100,
				},
				{
					Name:     "Deployment",
					Start:    now.AddDate(0, 0, 12),
					End:      now.AddDate(0, 0, 18),
					Progress: float64(rand.Intn(101)) / 100,
				},
			}
			return tasks
		}())
		gantt.AnimateProgress()

		// Randomize TrendManager data (regenerate the dense PV/noise series)
		trendPv := make([]dashboards.TrendPoint, totalSamples)
		trendNoise := make([]dashboards.TrendPoint, totalSamples)
		for i := 0; i < totalSamples; i++ {
			t := trendStart.Add(time.Duration(i) * 10 * time.Second)
			base := 50 + 30*math.Sin(float64(i)/2000)
			trendPv[i] = dashboards.TrendPoint{T: t, V: base + float64(rand.Intn(10)) - 5}
			trendNoise[i] = dashboards.TrendPoint{T: t, V: 10 + float64(rand.Intn(80)) + 5*math.Sin(float64(i)/500)}
		}
		trendProcess.SetSeries([]dashboards.TrendSeries{
			{Tag: "PV", Description: "Process Value", Unit: "°C", Points: trendPv, Color: color.NRGBA{R: 70, G: 130, B: 180, A: 255}},
			{Tag: "SP", Description: "Setpoint", Unit: "°C", Points: spPts, Color: color.NRGBA{R: 220, G: 50, B: 50, A: 255}},
		})
		trendVibration.SetSeries([]dashboards.TrendSeries{
			{Tag: "VIB", Description: "Vibration sensor (min/max)", Unit: "mm/s", Points: trendNoise, Aggregate: dashboards.TrendAggMinMax, Color: color.NRGBA{R: 100, G: 180, B: 100, A: 255}},
		})
	})

	// --- Layout: rows ---
	// KPI row: four KPI cards
	kpiRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("KPICard", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(kpi1, kpi2, kpi3, kpi4),
		),
		layout.NewSpacer(),
	)

	// Top row: three bar graphs
	topRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("BarGraph (scale=100)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			barGraph,
		),
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("BarGraph (auto scale)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			barGraphAuto,
		),
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("BarGraph (horizontal)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			barGraphH,
		),
		layout.NewSpacer(),
	)

	// Middle row: tachometer, circular progress, donut
	middleRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("Tachometer", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			tach,
		),
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("CircularProgress", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			circProg,
		),
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("DonutChart", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			donut,
		),
		layout.NewSpacer(),
	)

	// Bottom row: radar chart
	bottomRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("RadarChart (multi-series)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			radar,
		),
		layout.NewSpacer(),
		layout.NewSpacer(),
	)

	// Bullet row: three bullet graphs stacked
	bulletRow := container.NewVBox(
		widget.NewLabelWithStyle("BulletGraph (performance indicators)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewVBox(bullet1, bullet2, bullet3),
	)

	// SparkLine row: two charts side by side
	sparkRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("SparkLine (line + points)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			sparkLine,
		),
		layout.NewSpacer(),
		container.NewVBox(
			widget.NewLabelWithStyle("SparkLine (smooth area)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			sparkArea,
		),
		layout.NewSpacer(),
	)

	// Gantt row
	ganttRow := container.NewVBox(
		widget.NewLabelWithStyle("GanttChart (project timeline)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		gantt,
	)

	// Gantt short-timeline row
	ganttShortRow := container.NewVBox(
		widget.NewLabelWithStyle("GanttChart (minute granularity)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		ganttShort,
	)

	// Histogram row
	histogramRow := container.NewVBox(
		widget.NewLabelWithStyle("Histogram (frequency distribution)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		histogram,
	)

	// RangeRadar row
	rangeRadarRow := container.NewVBox(
		widget.NewLabelWithStyle("RangeRadar (min-max band with deviation)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		rangeRadar,
	)

	// LinearRange row
	linearRangeRow := container.NewVBox(
		widget.NewLabelWithStyle("LinearRange (horizontal band view)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		linearRange,
	)

	// TrendManager row
	trendRow := container.NewVBox(
		widget.NewLabelWithStyle("TrendManager (stacked time-series plotters, hover for shared cursor)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		trend,
	)

	// ScatterPlot row
	scatterRow := container.NewVBox(
		widget.NewLabelWithStyle("ScatterPlot (X-Y of two time series)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(layout.NewSpacer(), scatter, layout.NewSpacer()),
	)

	content := container.NewVBox(kpiRow, topRow, middleRow, bottomRow, bulletRow, sparkRow, histogramRow, ganttRow, ganttShortRow, rangeRadarRow, linearRangeRow, trendRow, scatterRow)

	myWindow.SetContent(container.New(&wesktop.ExpandingLastUnpaddedVBox{}, btn, container.NewVScroll(content)))
	myWindow.ShowAndRun()
}
