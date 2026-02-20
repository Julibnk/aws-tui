package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type LogGroupList struct {
	app       *App
	container *tview.Flex
	*tview.List
	*tview.InputField
}

func NewLogGroupList(app *App) *LogGroupList {

	lg := &LogGroupList{
		app: app,
	}
	lg.List = tview.NewList().ShowSecondaryText(false)
	lg.List.SetBorder(false)
	lg.List.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		listHandler := util.WithListInputCapture(lg.List)
		listHandler(event)

		if event.Rune() == 'f' {
			lg.app.Ui.Application.SetFocus(lg.InputField)
		}

		return event
	},
	)

	lg.List.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			app.LogGroup = s1
			app.Model.TailLog()
			app.Ui.Log.SetText(app.Model.Tail)
			// model.SelectProfile(s1)
			// model.SearchLogGroups()
			// pages.HidePage(string(PageProfiles))

		})

	lg.InputField = tview.NewInputField()
	lg.InputField.SetPlaceholder(" Search (f)")
	lg.InputField.SetPlaceholderStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color4).Background(app.Color.Selection_background))
	// lg.InputField.SetPlaceholderStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Selection_foreground).Background(app.Color.Selection_background))
	// lg.InputField.SetLabel("Search: ")
	lg.InputField.SetLabelStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Color4))
	lg.InputField.SetFieldStyle(tcell.Style{}.Bold(true).Foreground(app.Color.Selection_foreground).Background(app.Color.Selection_background))

	// lg.InputField.SetFieldTextColor(app.Color.Color0)
	// lg.InputField.SetBackgroundColor(app.Color.Background)
	// lg.InputField.SetFieldBackgroundColor(app.Color.Color1)

	// Handle Input changes for autocomplete
	lg.InputField.SetChangedFunc(func(t string) {

		lg.Fill(t)

	})

	// Handle key events
	lg.InputField.SetInputCapture(lg.handleInputKeyEvents)

	// Handle completion
	// lg.InputField.SetDoneFunc(lg.handleInputDone)

	lg.container = tview.NewFlex().SetDirection(tview.FlexRow).
		// AddItem(tview.NewTextView().SetDynamicColors(true).SetText("[yellow]> "), 1, 1, false).
		AddItem(lg.InputField, 2, 1, false).
		AddItem(lg.List, 0, 2, true)

	lg.container.SetTitle("LogGroups")
	lg.container.SetBorder(true)
	lg.container.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return event
	})
	return lg
}

func (lg *LogGroupList) handleInputKeyEvents(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape:
		lg.app.Ui.Application.SetFocus(lg.app.Ui.LogGroupList.List)
		return nil

	}

	return event
}

func (lg *LogGroupList) Fill(t string) {

	lg.List.Clear()
	for i := 0; i < len(lg.app.Model.LogGroups); i++ {
		s := lg.app.Model.LogGroups[i]
		if len(s) == 0 || strings.Contains(s, t) {
			lg.AddItem(s, "", rune(0), nil)
		}
	}
}
