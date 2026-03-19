package ui

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/logger"
	"github.com/navidys/tvxwidgets"
	"github.com/rivo/tview"
)

type NavBar struct {
	*tview.Flex
	items  []*tview.Button
	styles struct {
		base     tcell.Style
		selected tcell.Style
	}
	// profile    *tview.TextView
}

var ITEM_LBL = []string{
	"CloudWatch (%d)",
	"EC2 (%d)",
	"S3 (%d)",
	"RDS (%d)",
	"EB (%d)",
	"ECS (%d)",
	"SQS (%d)",
}

func NewNavBar(app *App) *NavBar {
	f := tview.NewFlex()
	f.SetBackgroundColor(app.Color.Selection_background)

	nv := &NavBar{
		Flex:  f,
		items: make([]*tview.Button, len(ITEM_LBL)),
		styles: struct {
			base     tcell.Style
			selected tcell.Style
		}{
			base:     tcell.StyleDefault.Background(app.Color.Selection_background).Foreground(app.Color.Foreground),
			selected: tcell.StyleDefault.Background(app.Color.Selection_foreground).Foreground(app.Color.Color0),
		},
	}

	nv.Flex.AddItem(tview.NewTextView(), 2, 0, false)
	for i := range ITEM_LBL {
		lbl := fmt.Sprintf(ITEM_LBL[i], i+1)
		lbl_len := len(lbl)
		item := tview.NewButton(lbl).SetStyle(nv.styles.base)
		nv.items[i] = item

		nv.Flex.AddItem(item, lbl_len+2, 0, false)
		nv.Flex.AddItem(tview.NewTextView(), 1, 0, false)
		item.SetBorder(false)
	}
	nv.Flex.AddItem(tview.NewTextView(), 0, 1, false)
	nv.Flex.AddItem(tview.NewButton("profile (p)").SetStyle(nv.styles.base), 12, 0, false)
	nv.Flex.AddItem(tview.NewTextView(), 1, 0, false)
	return nv
}

func (nv *NavBar) SelectPage(page int) {
	for i := range nv.items {
		if i == page {
			nv.items[i].SetStyle(nv.styles.selected)
		} else {
			nv.items[i].SetStyle(nv.styles.base)
		}
	}
}

type Footer struct {
	app *App
	*tview.Flex
	style     tcell.Style
	spinner   *tvxwidgets.Spinner
	h_items   []string
	load_msg  string
	toast_msg string
}

func NewFooter(app *App) *Footer {
	f := tview.NewFlex()
	f.SetBackgroundColor(app.Color.Color3)
	return &Footer{
		app:       app,
		Flex:      f,
		spinner:   tvxwidgets.NewSpinner().SetStyle(3),
		h_items:   []string{},
		load_msg:  "loading",
		style:     tcell.Style{}.Background(app.Color.Color6).Foreground(app.Color.Color0),
		toast_msg: "errorrrr",
	}

}

func (f *Footer) SetLoading() {

	//Por alguna razon esto no acaba de funcionar correctamente.
	// El tick se ejecuta una vez, parece que espera 1 seg (aprox) y
	// luego empieza a hacer el bucle y pinta bien el loader, no se si es
	// por el Draw y como se gestionan los distintos componentes, igual hay
	// que debugar

	update := func() {
		tick := time.NewTicker(100 * time.Millisecond)
		for {
			select {
			case <-tick.C:
				logger.Debug("tick", nil)
				f.spinner.Pulse()
			}
			logger.Debug("ticckkkkkkkk", nil)
			f.app.Application.Draw()
		}
	}
	go update()

}

func (f *Footer) Update(lbl []string, loading bool) {

	// f.Flex.Clear()
	f.Flex.AddItem(f.spinner, 2, 0, false)
	f.Flex.AddItem(tview.NewTextView().SetText("loading"), 9, 0, false)
	for _, s := range lbl {

		lbl_len := len(s)
		f.Flex.AddItem(tview.NewTextView().SetText(s).SetTextStyle(f.style), lbl_len-1, 0, false)
		f.Flex.AddItem(tview.NewTextView().SetText(" | ").SetTextStyle(f.style), 3, 0, false)
	}

	style := tcell.Style{}.Background(f.app.Color.Color1).Foreground(f.app.Color.Color0)
	f.Flex.AddItem(tview.NewTextView().SetTextStyle(f.style), 0, 3, false)
	f.Flex.AddItem(tview.NewTextView().SetTextStyle(style).SetText("Error"), 0, 1, false)

}
