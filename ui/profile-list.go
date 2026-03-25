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
) *ProfileList {
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true)
	// list.SetFocusFunc(func() {
	// 	list.SetFocusFunc
	// })
	// list.SetBlurFunc(func() {
	// 	list.SetBorderStyle(&tcell.Style{}.Url)
	// })
	// list.SetBorderStyle()
	list.SetTitle(string(kindProfiles))
	list.SetInputCapture(util.WithListInputCapture(list))
	list.SetSelectedFunc(app.ChangeProfile)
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
		if model.Profiles[i].Name == model.Profile {
			t = "[green]" + model.Profiles[i].Name
		} else {
			t = model.Profiles[i].Name
		}
		pm.List.AddItem(t, "", rune(0), nil)
	}

}
