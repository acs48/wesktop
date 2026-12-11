// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package wesktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// SideBar is a Fyne compatible widget which acts as a container for MiniWidget components.
// It can manage basic functionalities such as adding content to the sidebar and moving child objects up and down
type SideBar struct {
	widget.BaseWidget

	mContent *fyne.Container
	mObjects []*MiniWidget

	moveWidgetDisabled bool
	fullRefresh        bool
}

func NewSideBar(widgets ...*MiniWidget) *SideBar {
	sb := &SideBar{
		mContent:    container.NewStack(),
		fullRefresh: true,
	}

	sb.ExtendBaseWidget(sb)

	sb.AddWidget(widgets...)

	return sb
}

func (sb *SideBar) EnableMoveWidget(enable bool) {
	sb.moveWidgetDisabled = !enable

	for _, o := range sb.mObjects {
		if !sb.moveWidgetDisabled {
			o.moveUpBtn.Show()
			o.moveDownBtn.Show()
		} else {
			o.moveUpBtn.Hide()
			o.moveDownBtn.Hide()
		}
	}
	sb.Refresh()
}

func (sb *SideBar) AddWidget(widgets ...*MiniWidget) {
	for _, o := range widgets {
		sb.mObjects = append(sb.mObjects, o)

		//o.minimizeBtn.Show() // let the caller decide if the block is minimizable
		origMinimizeCallback := o.OnMinimize
		o.OnMinimize = func(b bool) {
			if origMinimizeCallback != nil {
				origMinimizeCallback(b)
			}
			sb.onMinimize(b)
		}

		o.OnMoveUp = sb.moveUpChild
		o.OnMoveDown = sb.moveDownChild
		if !sb.moveWidgetDisabled {
			o.moveUpBtn.Show()
			o.moveDownBtn.Show()
		} else {
			o.moveUpBtn.Hide()
			o.moveDownBtn.Hide()
		}
	}
	sb.fullRefresh = true
	sb.Refresh() // necessary to avoid no display
}

func (sb *SideBar) moveUpChild(mw *MiniWidget) {
	itmNum := -1

	for i, o := range sb.mObjects {
		if o == mw {
			itmNum = i
			break
		}
	}

	if itmNum > 0 {
		sb.mObjects[itmNum-1], sb.mObjects[itmNum] = sb.mObjects[itmNum], sb.mObjects[itmNum-1]
	}

	sb.fullRefresh = true
	sb.Refresh()
}

func (sb *SideBar) moveDownChild(mw *MiniWidget) {
	itmNum := -1

	for i, o := range sb.mObjects {
		if o == mw {
			itmNum = i
			break
		}
	}

	if itmNum >= 0 && itmNum < len(sb.mObjects)-1 {
		sb.mObjects[itmNum+1], sb.mObjects[itmNum] = sb.mObjects[itmNum], sb.mObjects[itmNum+1]
	}
	sb.fullRefresh = true
	sb.Refresh()
}

func (sb *SideBar) onMinimize(bool) {
	sb.fullRefresh = true
	sb.Refresh()
}
func (sb *SideBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(sb.mContent)
}

func (sb *SideBar) MinSize() fyne.Size {
	return sb.mContent.MinSize()
}

func (sb *SideBar) Refresh() {
	if sb.fullRefresh {
		sb.fullRefresh = false
		sb.mContent.RemoveAll()
		visibleObj := make([]*MiniWidget, 0)
		for _, o := range sb.mObjects {
			if !o.Hidden {
				visibleObj = append(visibleObj, o)
			}
		}

		groups := make([][]*MiniWidget, 0)
		groups = append(groups, make([]*MiniWidget, 0))
		cGp := 0
		for _, o := range visibleObj {
			groups[cGp] = append(groups[cGp], o)
			if !o.minimized {
				groups = append(groups, make([]*MiniWidget, 0))
				cGp++
			}
		}

		lastGpAllMin := true
		var top fyne.CanvasObject
		var topCnt *fyne.Container
		var btm fyne.CanvasObject
		var btmCnt *fyne.Container

		if len(groups) > 0 {
			if len(groups) == 1 {
				groups = groups[:len(groups)-1]
			} else {
				for _, o := range groups[len(groups)-1] {
					if !o.minimized {
						lastGpAllMin = false
						break
					}
				}

				if lastGpAllMin {
					btmCnt = container.NewVBox()
				} else {
					btmCnt = container.New(&ExpandingLastPaddedVBox{})
				}
				for _, o := range groups[len(groups)-1] {
					btmCnt.Add(o)
				}
				btm = btmCnt
			}
		}

		if len(groups) > 1 {
			topCnt = container.New(&ExpandingLastPaddedVBox{})
			for _, o := range groups[len(groups)-2] {
				topCnt.Add(o)
			}
			top = topCnt

			if lastGpAllMin {
				btmCnt = container.New(&ExpandingFirstPaddedVBox{}, top, btm)
				btm = btmCnt
			} else {
				btm = container.NewVSplit(top, btm)
			}
		}

		if len(groups) > 2 {
			for i := len(groups) - 3; i >= 0; i-- {
				topCnt = container.New(&ExpandingLastPaddedVBox{})
				for _, o := range groups[i] {
					topCnt.Add(o)
				}
				top = topCnt
				btm = container.NewVSplit(top, btm)
			}
		}
		if btm != nil {
			sb.mContent.Add(btm)
		}
	}
}
