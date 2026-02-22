package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type LogGroupPage struct {
	*tview.Grid
	search struct {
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
	lg.search.List = tview.NewList().ShowSecondaryText(false)

	// lg.list.SetBorder(false)
	lg.search.List.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		listHandler := util.WithListInputCapture(lg.search.List)
		listHandler(event)

		if event.Rune() == 'f' {
			lg.app.Ui.Application.SetFocus(lg.search.InputField)
		}

		return event
	},
	)

	lg.search.List.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			app.LogGroup = s1
			app.Model.TailLog()
			lg.content.SetText(app.Model.Tail)
			// model.SelectProfile(s1)
			// model.SearchLogGroups()
			// pages.HidePage(string(PageProfiles))

		})

	lg.search.InputField = tview.NewInputField()
	sf := lg.search.InputField

	sf.SetPlaceholder(" Search (f)")
	sf.SetPlaceholderStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color4).Background(app.Color.Selection_background))
	sf.SetLabelStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color4))
	sf.SetFieldStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Selection_foreground).Background(app.Color.Selection_background))

	// Handle Input changes for autocomplete
	sf.SetChangedFunc(func(t string) {
		lg.Fill(t)
	})

	// Handle key events
	sf.SetInputCapture(lg.handleInputKeyEvents)

	lg.search.Flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(sf, 2, 1, false).
		AddItem(lg.search.List, 0, 2, true)

	lg.Grid = tview.NewGrid().SetRows(0).SetColumns(40, 0).SetBorders(true).
		AddItem(lg.search.Flex, 0, 0, 1, 1, 0, 0, true).
		AddItem(lg.content, 0, 1, 1, 1, 0, 0, false)

	return lg
}

func (lg *LogGroupPage) handleInputKeyEvents(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape:
		lg.app.Ui.Application.SetFocus(lg.app.Ui.LogGroupPage.search.List)
		return nil

	}

	return event
}

func (lg *LogGroupPage) UpdateList() {
	for i := 0; i < len(lg.app.Model.LogGroups); i++ {
		lg.search.List.AddItem(lg.app.Model.LogGroups[i], "", rune(0), nil)
	}
}

func (lg *LogGroupPage) Fill(t string) {

	lg.search.List.Clear()
	for i := 0; i < len(lg.app.Model.LogGroups); i++ {
		s := lg.app.Model.LogGroups[i]
		if len(s) == 0 || strings.Contains(s, t) {
			lg.search.List.AddItem(s, "", rune(0), nil)
		}
	}
}
