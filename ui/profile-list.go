package ui

import (
	"github.com/julibnk/aws-tui/ui/components"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type ProfileList struct {
	app       *App
	container tview.Primitive
	*tview.List
}

func NewProfileList(
	app *App,
	// m *api.Model, p *tview.Pages,
) *ProfileList {
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true)
	list.SetTitle(string(kindProfiles))
	list.SetInputCapture(util.WithListInputCapture(list))

	//TODO: check SelectProfile
	list.SetSelectedFunc(app.SelectProfile)

	pl := &ProfileList{
		app:  app,
		List: list,
	}
	pl.container = components.NewModal(pl.List, 50, 20, pl.close)
	return pl
}

func (pm *ProfileList) close() {
	pm.app.Pages.RemovePage(string(kindProfiles))
}

func (pm *ProfileList) Show() {
	model := pm.app.model
	pm.app.Pages.AddPage(string(kindProfiles), pm.container, true, true)
	pm.List.Clear()

	for i := 0; i < len(model.Profiles); i++ {
		t := ""
		if model.Profiles[i] == model.Profile {
			t = "[green]" + model.Profiles[i]
		} else {
			t = model.Profiles[i]
		}
		pm.List.AddItem(t, "", rune(0), nil)
	}

}
