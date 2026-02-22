package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type LogGroupPage struct {
	*tview.Grid
	searchList struct {
		*tview.Flex
		*tview.List
		*tview.InputField
	}
	content *tview.TextView
	app     *App
}

func NewLogGroupList(app *App) *LogGroupPage {

	lg := &LogGroupPage{
		app: app,
	}
	lg.content = tview.NewTextView().SetText(string(kindCloudwatch))
	lg.searchList.List = tview.NewList().ShowSecondaryText(false)

	// lg.list.SetBorder(false)

	lg.searchList.List.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			app.LogGroup = s1
			app.Model.TailLog()
			lg.content.SetText(app.Model.Tail)
			// model.SelectProfile(s1)
			// model.SearchLogGroups()
			// pages.HidePage(string(PageProfiles))

		})

	lg.searchList.InputField = tview.NewInputField()
	sf := lg.searchList.InputField

	sf.SetPlaceholder("Search ")
	sf.SetPlaceholderStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Selection_foreground).Background(app.Color.Selection_background))
	sf.SetLabelStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color4))
	sf.SetFieldStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color0).Background(app.Color.Color5))

	// Handle Input changes for autocomplete
	sf.SetChangedFunc(lg.Fill)

	// Handle key events
	// sf.SetInputCapture(lg.handleInputKeyEvents)

	lg.searchList.Flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(sf, 2, 1, false).
		AddItem(lg.searchList.List, 0, 2, true)

	lg.searchList.Flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		listHandler := util.WithListInputCapture(lg.searchList.List)
		listHandler(event)

		if event.Rune() == '/' {
			lg.app.Ui.Application.SetFocus(lg.searchList.InputField)
			return nil
		}

		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			lg.app.Ui.Application.SetFocus(lg.searchList.List)
		}

		return event
	},
	)
	lg.Grid = tview.NewGrid().SetRows(0).SetColumns(40, 0).SetBorders(true).
		AddItem(lg.searchList.Flex, 0, 0, 1, 1, 0, 0, true).
		AddItem(lg.content, 0, 1, 1, 1, 0, 0, false)

	return lg
}

// func (lg *LogGroupPage) handleInputKeyEvents(event *tcell.EventKey) *tcell.EventKey {
// 	switch event.Key() {
// 	case tcell.KeyEscape | tcell.KeyEnter:
// 		lg.app.Ui.Application.SetFocus(lg.app.Ui.LogGroupPage.searchList.List)
// 		return nil
//
// 	}
//
// 	return event
// }

func (lg *LogGroupPage) UpdateList() {
	for i := 0; i < len(lg.app.Model.LogGroups); i++ {
		lg.searchList.List.AddItem(lg.app.Model.LogGroups[i], "", rune(0), nil)
	}
}

func (lg *LogGroupPage) Fill(t string) {

	lg.searchList.List.Clear()
	for i := 0; i < len(lg.app.Model.LogGroups); i++ {
		s := lg.app.Model.LogGroups[i]
		if len(s) == 0 || strings.Contains(s, t) {
			lg.searchList.List.AddItem(s, "", rune(0), nil)
		}
	}
}
