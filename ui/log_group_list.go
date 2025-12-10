package ui

import (
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type LogGroupList struct {
	app *App
	*tview.List
}

func NewLogGroupList(app *App) *LogGroupList {

	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(false)
	// ui.LogGroupList.SetTitle("LogGroups")
	list.SetInputCapture(util.WithListInputCapture(list))
	list.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			app.LogGroup = s1
			// model.SelectProfile(s1)
			// model.SearchLogGroups()
			// pages.HidePage(string(PageProfiles))

		})
	return &LogGroupList{
		app:  app,
		List: list,
	}
}

