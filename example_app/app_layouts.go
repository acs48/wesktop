// Ported from example_layouts — every custom layout, one demo box per
// layout. No scroll containers in the give-up demos (a scroll would hand
// children their desired size and prevent give-up from triggering).
package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

var (
	layColA = color.NRGBA{R: 70, G: 130, B: 180, A: 210}
	layColB = color.NRGBA{R: 220, G: 120, B: 60, A: 210}
	layColC = color.NRGBA{R: 100, G: 170, B: 110, A: 210}
	// fixed mid-gray: theme.ShadowColor() is near-black and invisible on dark themes
	layColShadow = color.NRGBA{R: 128, G: 128, B: 128, A: 200}
)

func layTile(c color.Color, text string) *fyne.Container {
	r := canvas.NewRectangle(c)
	r.CornerRadius = 4
	return container.NewStack(r, container.NewCenter(widget.NewLabel(text)))
}

func layBox(title string, body fyne.CanvasObject) *fyne.Container {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewBorder(head, nil, nil, nil, body)
}

func layBoxedTab() fyne.CanvasObject {
	padded := container.New(&wesktop.PaddedBox{},
		canvas.NewRectangle(theme.Color(theme.ColorNameButton)),
		layTile(layColA, "object 1: centered, 1 padding border"),
	)
	maxmin := container.New(&wesktop.MaxMinBox{},
		canvas.NewRectangle(layColC),
		widget.NewLabel("object 1: MinSize, centered"),
	)
	maxmax := container.New(&wesktop.MaxMaxBox{},
		layTile(layColB, "object 0"),
		layTile(color.NRGBA{R: 180, G: 100, B: 160, A: 110}, "object 1 on top"),
	)
	return container.NewGridWithColumns(3,
		layBox("PaddedBox", padded),
		layBox("MaxMinBox", maxmin),
		layBox("MaxMaxBox", maxmax),
	)
}

func layShadowedTab() fyne.CanvasObject {
	layoutDemo := container.New(&wesktop.ShadowedLayout{},
		canvas.NewRectangle(layColShadow),
		layTile(layColA, "content (object 1)"),
	)
	widgetDemo := container.NewCenter(wesktop.NewShadowedWidget(layTile(layColC, "ShadowedWidget")))
	return container.NewGridWithColumns(2,
		layBox("ShadowedLayout: shadow obj0 (forced gray), content obj1", layoutDemo),
		layBox("ShadowedWidget (theme shadow color)", widgetDemo),
	)
}

func layEquallyHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.EquallySpacedUnpaddedHBox{},
		layTile(layColA, "1"), layTile(layColB, "2"), layTile(layColC, "3"))
	padded := container.New(&wesktop.EquallySpacedPaddedHBox{},
		layTile(layColA, "1"), layTile(layColB, "2"), layTile(layColC, "3"))
	return container.NewGridWithColumns(2,
		layBox("EquallySpacedUnpaddedHBox", unpadded),
		layBox("EquallySpacedPaddedHBox", padded),
	)
}

func layEquallyVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.EquallySpacedUnpaddedVBox{},
		layTile(layColA, "1"), layTile(layColB, "2"), layTile(layColC, "3"))
	padded := container.New(&wesktop.EquallySpacedPaddedVBox{},
		layTile(layColA, "1"), layTile(layColB, "2"), layTile(layColC, "3"))
	return container.NewGridWithColumns(2,
		layBox("EquallySpacedUnpaddedVBox", unpadded),
		layBox("EquallySpacedPaddedVBox", padded),
	)
}

func layExpandFirstHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingFirstUnpaddedHBox{},
		layTile(layColA, "first expands"), layTile(layColB, "min"), layTile(layColC, "min"))
	padded := container.New(&wesktop.ExpandingFirstPaddedHBox{},
		layTile(layColA, "first expands"), layTile(layColB, "min"), layTile(layColC, "min"))
	return container.NewGridWithColumns(2,
		layBox("ExpandingFirstUnpaddedHBox", unpadded),
		layBox("ExpandingFirstPaddedHBox", padded),
	)
}

func layExpandLastHTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingLastUnpaddedHBox{},
		layTile(layColA, "min"), layTile(layColB, "min"), layTile(layColC, "last expands"))
	return container.NewGridWithColumns(1,
		layBox("ExpandingLastUnpaddedHBox", unpadded),
	)
}

func layExpandFirstVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingFirstUnpaddedVBox{},
		layTile(layColA, "first expands"), layTile(layColB, "min"), layTile(layColC, "min"))
	padded := container.New(&wesktop.ExpandingFirstPaddedVBox{},
		layTile(layColA, "first expands"), layTile(layColB, "min"), layTile(layColC, "min"))
	return container.NewGridWithColumns(2,
		layBox("ExpandingFirstUnpaddedVBox", unpadded),
		layBox("ExpandingFirstPaddedVBox", padded),
	)
}

func layExpandLastVTab() fyne.CanvasObject {
	unpadded := container.New(&wesktop.ExpandingLastUnpaddedVBox{},
		layTile(layColA, "min"), layTile(layColB, "min"), layTile(layColC, "last expands"))
	padded := container.New(&wesktop.ExpandingLastPaddedVBox{},
		layTile(layColA, "min"), layTile(layColB, "min"), layTile(layColC, "last expands"))
	helper := wesktop.NewExpandingLastVBox(
		layTile(layColA, "min"), layTile(layColB, "min"), layTile(layColC, "last expands"))
	return container.NewGridWithColumns(3,
		layBox("ExpandingLastUnpaddedVBox", unpadded),
		layBox("ExpandingLastPaddedVBox", padded),
		layBox("NewExpandingLastVBox helper", helper),
	)
}

func layProportionalTab() fyne.CanvasObject {
	proportional := container.New(&wesktop.ExpandingAllProportionallyPaddedHBox{},
		layTile(layColA, "grows 30"), layTile(layColB, "grows 40"), layTile(layColC, "grows 50"))
	return container.NewGridWithColumns(1,
		layBox("ExpandingAllProportionallyPaddedHBox — extra width split proportionally to MinSize", proportional),
	)
}

func layGiveUpHTab() fyne.CanvasObject {
	demo := container.New(&wesktop.GiveUpLastExpandingUnpaddedHBox{},
		layTile(layColA, "Expands"), layTile(layColB, "Secondary"))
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

func layGiveUpVTab() fyne.CanvasObject {
	demo := container.New(&wesktop.GiveUpLastExpandingUnpaddedVBox{},
		layTile(layColA, "Expands"), layTile(layColB, "Footer"))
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

func layStackTab() fyne.CanvasObject {
	wide := func() fyne.CanvasObject {
		l := widget.NewLabel("WIDE CHILD — long min width")
		return container.NewStack(canvas.NewRectangle(layColA), container.NewCenter(l))
	}
	narrow := func() fyne.CanvasObject {
		l := widget.NewLabel("t\na\nl\nl")
		return container.NewStack(canvas.NewRectangle(layColB), container.NewCenter(l))
	}
	unpadded := container.New(&wesktop.StackFixedRatioUnpadded{}, wide(), narrow())
	padded := container.New(&wesktop.StackFixedRatioPadded{}, wide(), narrow())
	spadded := container.New(&wesktop.StackPadded{},
		layTile(layColA, "fills"), layTile(layColB, "fills too, padded"))
	return container.NewGridWithColumns(3,
		layBox("StackFixedRatioUnpadded — each child keeps its MinSize ratio", unpadded),
		layBox("StackFixedRatioPadded", padded),
		layBox("StackPadded", spadded),
	)
}

func layGridColsTab() fyne.CanvasObject {
	grid := container.New(&wesktop.GridWithSizedColumns{
		Cols:          3,
		RelativeSizes: []float32{1, 2, 1},
	}, layTile(layColA, "1×"), layTile(layColB, "2× weight"), layTile(layColC, "1×"))
	return container.NewGridWithColumns(1,
		layBox("GridWithSizedColumns: weights 1:2:1, single row", grid),
	)
}

// buildLayoutsTab assembles the example_layouts sub-tabs.
func buildLayoutsTab(w fyne.Window) fyne.CanvasObject {
	tabs := container.NewAppTabs(
		container.NewTabItem("Boxed", layBoxedTab()),
		container.NewTabItem("Shadowed", layShadowedTab()),
		container.NewTabItem("Equally H", layEquallyHTab()),
		container.NewTabItem("Equally V", layEquallyVTab()),
		container.NewTabItem("Expand 1st H", layExpandFirstHTab()),
		container.NewTabItem("Expand last H", layExpandLastHTab()),
		container.NewTabItem("Expand 1st V", layExpandFirstVTab()),
		container.NewTabItem("Expand last V", layExpandLastVTab()),
		container.NewTabItem("Proportional H", layProportionalTab()),
		container.NewTabItem("Give-up H", layGiveUpHTab()),
		container.NewTabItem("Give-up V", layGiveUpVTab()),
		container.NewTabItem("Stack", layStackTab()),
		container.NewTabItem("Grid cols", layGridColsTab()),
	)
	tabs.SetTabLocation(container.TabLocationLeading)
	return tabs
}
