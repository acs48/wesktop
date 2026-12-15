// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

// Package wesktop provides additional utilities and helpers to extend
// the functionality of the Fyne toolkit (https://fyne.io/). These extensions
// offer extended layouts, custom widgets, and additional conveniences to
// simplify the creation of user interfaces.
//
// The package includes:
//
// # Fyne-compatible Layouts
//
// Use these with container.New() for custom arrangement of canvas objects:
//
//   - PaddedBox, MaxMinBox, MaxMaxBox: Two-object layouts with different sizing strategies
//   - EquallySpacedUnpaddedVBox, EquallySpacedUnpaddedHBox: Space objects equally without padding
//   - EquallySpacedPaddedVBox, EquallySpacedPaddedHBox: Space objects equally with padding
//   - ExpandingLastUnpaddedVBox, ExpandingFirstUnpaddedVBox: Expand one axis vertically
//   - ExpandingLastUnpaddedHBox, ExpandingFirstUnpaddedHBox: Expand one axis horizontally
//   - ExpandingFirstPaddedVBox, ExpandingLastPaddedVBox: Padded vertical expanding layouts
//   - ExpandingFirstPaddedHBox, ExpandingAllProportionallyPaddedHBox: Padded horizontal layouts
//   - GiveUpLastExpandingUnpaddedVBox, GiveUpLastExpandingUnpaddedHBox: Sacrifice last object
//   - ShadowedLayout: Two-object layout with offset shadow effect
//   - StackFixedRatioUnpadded, StackFixedRatioPadded, StackPadded: Stacked layouts with ratio support
//   - GridWithSizedColumns: Single-row grid with relative column widths
//
// Ready-made containers: NewExpandingFirstVBox, NewExpandingLastVBox.
//
// # Fyne-compatible Widgets
//
// Custom widgets that extend Fyne's standard widget set:
//
//   - SizableLabel: Label whose font size auto-fits a set widget height,
//     with optional width truncation and full-text hover popup
//   - MiniWidget: Compact container widget for toolbars and ribbons
//   - FlexButton: Highly customizable button with images, text, and tooltips
//   - ListableSearchableWidget: Widget with built-in list and search functionality
//   - Ribbon: Ribbon-style toolbar with hierarchical action menus
//   - SideBar: Vertical sidebar widget for navigation
//   - DateTimePicker: Date and time selection widget
//   - ShadowedWidget: Content wrapper rendering a background shadow rectangle
//
// # Utilities
//
// Helper types and functions for common UI patterns:
//
//   - FormGenUtility: Automatic form generation from data structures
//   - ActionItem: Hierarchical action representation for menus and ribbons
//   - ActionableMenu: Menu generation from ActionItem hierarchies
//   - MainWindow: Pre-configured main window with ribbon, sidebar, and status bar
//
// # Data Connectors
//
// The dataconnector subpackage provides publisher-listener patterns for
// data binding and reactive UI updates:
//
//   - DataListener: Interface for receiving data update notifications
//   - DataPublisher: Interface for broadcasting data updates
//   - DataListenerBase: Base implementation for data listeners
package wesktop
