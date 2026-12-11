// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package dashboards provides dashboard-specific widgets for the wesktop package,
// designed for web-based and desktop dashboards using Fyne (https://fyne.io/).
//
// The package includes interactive, animated widgets suitable for real-time data
// visualization and monitoring dashboards. All widgets support live data updates
// through the dataconnector publisher-listener pattern.
//
// # Widgets
//
//   - Tachometer: Semi-circular gauge with animated needle, color zones, and hover effects
//   - BarGraph: Bar chart widget with vertical/horizontal orientation and smooth animations
//   - BulletGraph: Performance measure display with qualitative ranges
//   - CircularProgress: Circular progress indicator with percentage display
//   - DonutChart: Donut/ring chart with proportional segments
//   - GanttChart: Project timeline visualization with task bars
//   - Histogram: Frequency distribution chart with configurable bins
//   - KPICard: Summary metric card with delta and sparkline
//   - RadarChart: Multi-dimensional data comparison (spider chart)
//   - RangeRadar: Radar chart with min-max range bands and deviation highlighting
//   - LinearRange: Horizontal linear range bands with per-axis typical ranges
//   - SparkLine: Compact trend line chart
//   - ScatterPlot: X-Y plot of two time series with auto-scaling
//   - TrendManager: Stacks TrendPlotter time-series widgets sharing a time axis and cursor
//
// # Data Connector Integration
//
// Each widget implements the DataListener interface from the dataconnector subpackage,
// enabling real-time updates when connected to a DataPublisher. To use:
//
//	tach := dashboards.NewTachometer("CPU", 0, 100, 0)
//	publisher.AddListener(tach)
//	tach.SetPublisher(&myDataSource)
//
// # Animation
//
// Widgets use fyne.Animation for smooth transitions when values change.
// Hover effects provide interactive feedback on desktop and web platforms.
//
// # Platform Support
//
// All widgets are compatible with both desktop (Windows, macOS, Linux) and
// WebAssembly (WASM) targets, making them suitable for web-based dashboards.
package dashboards
