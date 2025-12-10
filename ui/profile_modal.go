package ui

import (
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
	"github.com/sirupsen/logrus"
)

type ProfileModal struct {
	app       *App
	container tview.Primitive
	*tview.List
}

func NewProfileModal(app *App) *ProfileModal {

	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true)
	list.SetTitle(string(PageProfiles))
	list.SetInputCapture(util.WithListInputCapture(list))
	list.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			logrus.Debug("llegooooo")
			app.Model.SelectProfile(i)
			app.Model.SearchLogGroups()

			list.SetItemText(i, "[green]"+s1, "")
			app.Ui.NavBar.profile.SetLabel("(p) " + app.Model.Profile)

			for i := 0; i < len(app.Model.LogGroups); i++ {
				app.Ui.LogGroupList.AddItem(app.Model.LogGroups[i], "", rune(0), nil)
			}
			app.Ui.Pages.HidePage(string(PageProfiles))
			app.Ui.Application.SetFocus(app.Ui.LogGroupList)

		})
	for i := 0; i < len(app.Model.Profiles); i++ {
		list.AddItem(app.Model.Profiles[i], "", rune(0), nil)
	}

	container := app.Ui.NewModal(list, 50, 20, func() {})

	return &ProfileModal{
		app:       app,
		List:      list,
		container: container,
	}
}
