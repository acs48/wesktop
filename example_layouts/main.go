// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

// example_layouts demonstrates every custom layout provided by wesktop,
// one demo box per layout, organized in left-side tabs.
// Give-up layouts are demoed with a size slider so elements are visibly
// sacrificed and shown back. No scroll containers anywhere: a scroll would
// give children their desired size and prevent give-up from ever triggering.
// Run with: go run . (or fyne serve for WASM)

import (
	"fmt"
	"image/color"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/logutil"
	"github.com/acs48/wesktop"
)

var (
	colA = color.NRGBA{R: 70, G: 130, B: 180, A: 210}
	colB = color.NRGBA{R: 220, G: 120, B: 60, A: 210}
	colC = color.NRGBA{R: 100, G: 170, B: 110, A: 210}
	colD = color.NRGBA{R: 180, G: 100, B: 160, A: 210}
	// fixed mid-gray: theme.ShadowColor() is near-black and invisible on dark themes
	colShadow = color.NRGBA{R: 128, G: 128, B: 128, A: 200}
)

func tile(c color.Color, text string) *fyne.Container {
	r := canvas.NewRectangle(c)
	r.CornerRadius = 4
	return container.NewStack(r, container.NewCenter(widget.NewLabel(text)))
}

func box(title string, body fyne.CanvasObject) *fyne.Container {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewBorder(head, nil, nil, nil, body)
}

func boxedTab() fyne.CanvasObject {
	padded := container.New(&wesktop.PaddedBox{},
		canvas.NewRectangle(theme.Color(theme.ColorNameButton)),
		tile(colA, "object 1: centered, 1 padding border"),
	)
	maxmin := container.New(&wesktop.MaxMinBox{},
		canvas.NewRectangle(colC),
		widget.NewLabel("object 1: MinSize, centered"),
	)
	maxmax := container.New(&wesktop.MaxMaxBox{},
		tile(colB, "object 0"),
		tile(color.NRGBA{R: 180, G: 100, B: 160, A: 110}, "object 1 on top"),
	)
	return container.NewGridWithColumns(3,
		box("PaddedBox", padded),
		box("MaxMinBox", maxmin),
		box("MaxMaxBox", maxmax),
	)
}

func shadowedTab() fyne.CanvasObject {
	layoutDemo := container.New(&wesktop.ShadowedLayout{},
		canvas.NewRectangle(colShadow),
		tile(colA, "content (object 1)"),
	)
	widgetDemo := container.NewCenter(wesktop.NewShadowedWidget(tile(colC, "ShadowedWidget")))
	return container.NewGridWithColumns(2,
		box("ShadowedLayout: shadow obj0 (forced gray), content obj1", layoutDemo),
		box("ShadowedWidget (theme shadow color)", widgetDemo),
	)
}

func equallyHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.EquallySpacedUnpaddedHBox{},
		tile(colA, "1"), tile(colB, "2"), tile(colC, "3"))
	padded := container.New(&wesktop.EquallySpacedPaddedHBox{},
		tile(colA, "1"), tile(colB, "2"), tile(colC, "3"))
	return container.NewGridWithColumns(2,
		box("EquallySpacedUnpaddedHBox", unpadded),
		box("EquallySpacedPaddedHBox", padded),
	)
}

func equallyVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.EquallySpacedUnpaddedVBox{},
		tile(colA, "1"), tile(colB, "2"), tile(colC, "3"))
	padded := container.New(&wesktop.EquallySpacedPaddedVBox{},
		tile(colA, "1"), tile(colB, "2"), tile(colC, "3"))
	return container.NewGridWithColumns(2,
		box("EquallySpacedUnpaddedVBox", unpadded),
		box("EquallySpacedPaddedVBox", padded),
	)
}

func expandFirstHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingFirstUnpaddedHBox{},
		tile(colA, "first expands"), tile(colB, "min"), tile(colC, "min"))
	padded := container.New(&wesktop.ExpandingFirstPaddedHBox{},
		tile(colA, "first expands"), tile(colB, "min"), tile(colC, "min"))
	return container.NewGridWithColumns(2,
		box("ExpandingFirstUnpaddedHBox", unpadded),
		box("ExpandingFirstPaddedHBox", padded),
	)
}

func expandLastHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingLastUnpaddedHBox{},
		tile(colA, "min"), tile(colB, "min"), tile(colC, "last expands"))
	return container.NewGridWithColumns(1,
		box("ExpandingLastUnpaddedHBox", unpadded),
	)
}

func expandFirstVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingFirstUnpaddedVBox{},
		tile(colA, "first expands"), tile(colB, "min"), tile(colC, "min"))
	padded := container.New(&wesktop.ExpandingFirstPaddedVBox{},
		tile(colA, "first expands"), tile(colB, "min"), tile(colC, "min"))
	return container.NewGridWithColumns(2,
		box("ExpandingFirstUnpaddedVBox", unpadded),
		box("ExpandingFirstPaddedVBox", padded),
	)
}

func expandLastVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingLastUnpaddedVBox{},
		tile(colA, "min"), tile(colB, "min"), tile(colC, "last expands"))
	padded := container.New(&wesktop.ExpandingLastPaddedVBox{},
		tile(colA, "min"), tile(colB, "min"), tile(colC, "last expands"))
	helper := wesktop.NewExpandingLastVBox(
		tile(colA, "min"), tile(colB, "min"), tile(colC, "last expands"))
	return container.NewGridWithColumns(3,
		box("ExpandingLastUnpaddedVBox", unpadded),
		box("ExpandingLastPaddedVBox", padded),
		box("NewExpandingLastVBox helper", helper),
	)
}

func proportionalTab() fyne.CanvasObject {
	proportional := container.New(&wesktop.ExpandingAllProportionallyPaddedHBox{},
		tile(colA, "grows 30"), tile(colB, "grows 40"), tile(colC, "grows 50"))
	return container.NewGridWithColumns(1,
		box("ExpandingAllProportionallyPaddedHBox — extra width split proportionally to MinSize", proportional),
	)
}

func giveUpHTab() fyne.CanvasObject {
	demo := container.New(&wesktop.GiveUpLastExpandingUnpaddedHBox{},
		tile(colA, "Expands"), tile(colB, "Secondary"))
	demoH := float32(70)
	sizeLabel := widget.NewLabel("")
	gw := container.New(layout.NewGridWrapLayout(fyne.NewSize(300, demoH)), demo)
	slider := widget.NewSlider(80, 520)
	slider.Value = 300
	slider.Step = 1
	slider.OnChanged = func(v float64) {
		gw.Layout = layout.NewGridWrapLayout(fyne.NewSize(float32(v), demoH))
		gw.Refresh()
		sizeLabel.SetText(fmt.Sprintf("box: %.0f × %.0f px — drag left: second element gives up", v, demoH))
	}
	slider.OnChanged(slider.Value)
	head := widget.NewLabelWithStyle("GiveUpLastExpandingUnpaddedHBox", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	foot := container.NewBorder(nil, sizeLabel, nil, nil, slider)
	return container.NewBorder(head, foot, nil, nil, container.NewCenter(gw))
}

func giveUpVTab() fyne.CanvasObject {
	demo := container.New(&wesktop.GiveUpLastExpandingUnpaddedVBox{},
		tile(colA, "Expands"), tile(colB, "Footer"))
	demoW := float32(260)
	sizeLabel := widget.NewLabel("")
	gw := container.New(layout.NewGridWrapLayout(fyne.NewSize(demoW, 110)), demo)
	slider := widget.NewSlider(30, 240)
	slider.Value = 110
	slider.Step = 1
	slider.OnChanged = func(v float64) {
		gw.Layout = layout.NewGridWrapLayout(fyne.NewSize(demoW, float32(v)))
		gw.Refresh()
		sizeLabel.SetText(fmt.Sprintf("box: %.0f × %.0f px — drag left: second element gives up", demoW, v))
	}
	slider.OnChanged(slider.Value)
	head := widget.NewLabelWithStyle("GiveUpLastExpandingUnpaddedVBox", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	foot := container.NewBorder(nil, sizeLabel, nil, nil, slider)
	return container.NewBorder(head, foot, nil, nil, container.NewCenter(gw))
}

func stackTab() fyne.CanvasObject {
	wide := func() fyne.CanvasObject {
		l := widget.NewLabel("WIDE CHILD — long min width")
		return container.NewStack(canvas.NewRectangle(colA), container.NewCenter(l))
	}
	narrow := func() fyne.CanvasObject {
		l := widget.NewLabel("t\na\nl\nl")
		return container.NewStack(canvas.NewRectangle(colB), container.NewCenter(l))
	}
	unpadded := container.New(&wesktop.StackFixedRatioUnpadded{}, wide(), narrow())
	padded := container.New(&wesktop.StackFixedRatioPadded{}, wide(), narrow())
	spadded := container.New(&wesktop.StackPadded{},
		tile(colA, "fills"), tile(colB, "fills too, padded"))
	return container.NewGridWithColumns(3,
		box("StackFixedRatioUnpadded — each child keeps its MinSize ratio", unpadded),
		box("StackFixedRatioPadded", padded),
		box("StackPadded", spadded),
	)
}

func gridColsTab() fyne.CanvasObject {
	grid := container.New(&wesktop.GridWithSizedColumns{
		Cols:          3,
		RelativeSizes: []float32{1, 2, 1},
	}, tile(colA, "1×"), tile(colB, "2× weight"), tile(colC, "1×"))
	return container.NewGridWithColumns(1,
		box("GridWithSizedColumns: weights 1:2:1, single row", grid),
	)
}

func main() {
	logutil.SetGlobalLogger(logutil.NewSimpleLogger(os.Stdout, logutil.DefaultFilter()))
	logutil.Info("main", "wesktop layouts example starting")

	myApp := app.New()
	myWindow := myApp.NewWindow("wesktop — custom layouts")
	myWindow.Resize(fyne.NewSize(1060, 720))

	tabs := container.NewAppTabs(
		container.NewTabItem("Boxed", boxedTab()),
		container.NewTabItem("Shadowed", shadowedTab()),
		container.NewTabItem("Equally H", equallyHTab()),
		container.NewTabItem("Equally V", equallyVTab()),
		container.NewTabItem("Expand 1st H", expandFirstHTab()),
		container.NewTabItem("Expand last H", expandLastHTab()),
		container.NewTabItem("Expand 1st V", expandFirstVTab()),
		container.NewTabItem("Expand last V", expandLastVTab()),
		container.NewTabItem("Proportional H", proportionalTab()),
		container.NewTabItem("Give-up H", giveUpHTab()),
		container.NewTabItem("Give-up V", giveUpVTab()),
		container.NewTabItem("Stack", stackTab()),
		container.NewTabItem("Grid cols", gridColsTab()),
	)
	tabs.SetTabLocation(container.TabLocationLeading)

	myWindow.SetContent(tabs)
	myWindow.ShowAndRun()
}
