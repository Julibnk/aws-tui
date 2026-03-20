package ui

import (
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/ui/components"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type ProfileList struct {
	model     *api.Model
	pages     *tview.Pages
	container tview.Primitive
	*tview.List
}

func NewProfileList(m *api.Model, p *tview.Pages, handler func(i int, s1, s2 string, r rune)) *ProfileList {

	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true)
	list.SetTitle(string(kindProfiles))
	list.SetInputCapture(util.WithListInputCapture(list))
	list.SetSelectedFunc(handler)

	pl := &ProfileList{
		model: m,
		List:  list,
		pages: p,
	}
	pl.container = components.NewModal(pl.List, 50, 20, pl.close)
	return pl
}

func (pm *ProfileList) close() {
	pm.pages.RemovePage(string(kindProfiles))
}

func (pm *ProfileList) Show() {

	pm.pages.AddPage(string(kindProfiles), pm.container, true, true)
	pm.List.Clear()

	for i := 0; i < len(pm.model.Profiles); i++ {
		t := ""
		if pm.model.Profiles[i] == pm.model.Profile {
			t = "[green]" + pm.model.Profiles[i]
		} else {
			t = pm.model.Profiles[i]
		}
		pm.List.AddItem(t, "", rune(0), nil)
	}

}
