// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/acs48/wesktop"
)

// demoManager implements Actionable (original interface) and demonstrates the original ribbon with ActionItem
type demoManager struct {
	mWindow     fyne.Window
	mRootAction *wesktop.ActionItem
	homeRibbon  *wesktop.Ribbon
}

func (dm *demoManager) GetActions() *wesktop.ActionItem {
	return dm.mRootAction
}

func (dm *demoManager) GetCanvas() fyne.Canvas {
	return dm.mWindow.Canvas()
}

// Create a nested action structure for demonstration (same as ribbon2 example)
func NewDemoAction(window fyne.Window) *demoManager {
	dm := &demoManager{
		mWindow: window,
	}
	checkItem := wesktop.NewActionItem("check me", "check", true, false, []fyne.Resource{theme.CheckButtonFillIcon(), theme.CheckButtonCheckedIcon()}, false, false, false, 0, func(i int) {}, nil)
	checkItem.SetTriggered(func(state int) {
		if state == 0 { // unchecked
			checkItem.SetState(1)
		} else {
			checkItem.SetState(0)
		}
	})
	dm.mRootAction = wesktop.NewActionItem("FILE ribbon", "FILE", false, false, []fyne.Resource{}, false, false, false, 0, nil, []*wesktop.ActionItem{
		wesktop.NewActionItem("FILE miniw", "FILE", false, false, []fyne.Resource{}, false, false, false, 0, nil, []*wesktop.ActionItem{
			wesktop.NewActionItem("New", "New", true, false, []fyne.Resource{theme.DocumentIcon()}, false, false, false, 0, func(i int) {}, nil),
			wesktop.NewActionItem("open", "open", false, false, []fyne.Resource{theme.FolderOpenIcon()}, false, false, false, 0, func(i int) {}, nil),
			wesktop.NewActionItem("save", "save", false, false, []fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
				checkItem,
				wesktop.NewActionItem("save as", "save as", true, false, []fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, nil, []*wesktop.ActionItem{
					wesktop.NewActionItem("save1", "save", false, false, []fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, func(i int) {
						checkItem.Hide(true)
					}, nil),
					wesktop.NewActionItem("save2", "save", false, false, []fyne.Resource{theme.DocumentSaveIcon()}, false, false, false, 0, func(i int) {
						checkItem.Hide(false)
					}, nil),
				}),
			}),
		}),
		wesktop.NewActionItem("EDIT", "EDIT", false, false, []fyne.Resource{}, false, false, false, 0, nil, []*wesktop.ActionItem{}),
		wesktop.NewActionItem("view", "view", false, false, []fyne.Resource{}, false, false, false, 0, nil, []*wesktop.ActionItem{}),
	})

	return dm
}

func main() {
	// Create Fyne app
	myApp := app.New()
	myWindow := myApp.NewWindow("Original MainRibbon Demo")
	myWindow.Resize(fyne.NewSize(900, 600))

	// Create demo manager
	dm := NewDemoAction(myWindow)

	// Create the ribbon (using original BuildTabItemRibbon)
	ribbon := wesktop.NewRibbonFromActionItem(dm.GetActions(), 60., 20., 2, 2, nil, myWindow)

	// Set content with ribbon at top
	myWindow.SetContent(container.NewBorder(
		ribbon,                  // Top: ribbon content
		nil,                     // Bottom: main content
		nil,                     // Left: sidebar
		nil,                     // Right: nothing
		widget.NewLabel("AAA"))) // Center: nothing (border handles layout)

	myWindow.ShowAndRun()
}
