package ui

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/util"
	"github.com/navidys/tvxwidgets"
	"github.com/rivo/tview"
)

type NavBar struct {
	*tview.Flex
	items []*tview.Button
}

var c = util.NewColors()
var ITEM_LBL = []string{
	"CloudWatch (%d)",
	"EC2 (%d)",
	"S3 (%d)",
	"RDS (%d)",
	"EB (%d)",
	"ECS (%d)",
	"SQS (%d)",
}

type FooterState int

const (
	kindLogGroup FooterState = iota
	kindLogStream
	kindLogContent
	kindEc2Item
)

var shortcuts = make(map[FooterState][]string)

func NewNavBar(app *App) *NavBar {
	initShortcuts()
	nv := &NavBar{
		Flex:  tview.NewFlex(),
		items: make([]*tview.Button, len(ITEM_LBL)),
	}

	nv.Flex.AddItem(tview.NewTextView(), 2, 0, false)
	for i := range ITEM_LBL {
		lbl := fmt.Sprintf(ITEM_LBL[i], i+1)
		lbl_len := len(lbl)
		item := tview.NewButton(lbl).SetLabelColor(c.Background) //.SetStyle(nv.styles.base)
		nv.items[i] = item

		nv.Flex.AddItem(item, lbl_len+2, 0, false)
		nv.Flex.AddItem(tview.NewTextView(), 1, 0, false)
		item.SetBorder(false)
	}
	nv.Flex.AddItem(tview.NewTextView(), 0, 1, false)

	// nv.Flex.AddItem(tview.NewButton("profile (p)"), 12, 0, false) //button .SetStyle(nv.styles.base)

	nv.Flex.AddItem(tview.NewTextView(), 1, 0, false)
	return nv
}

func initShortcuts() {

	shortcuts[kindLogGroup] = []string{
		"search /",
		"expand <enter>",
		"tail t",
	}
	shortcuts[kindLogStream] = []string{
		"display: <enter>",
	}
	shortcuts[kindLogContent] = []string{
		"groups: <esc>",
		"fullscreen: F",
	}
	shortcuts[kindEc2Item] = []string{}

}

func (nv *NavBar) SelectPage(page int) {
	for i := range nv.items {
		if i == page {
			// nv.items[i].SetStyle(nv.styles.selected)
		} else {
			// nv.items[i].SetStyle(nv.styles.base)
		}
	}
}

type Footer struct {
	app *App
	*tview.Flex
	// leftSection  *tview.Flex
	right *tview.TextView
	left  *tview.TextView

	spinner   *tvxwidgets.Spinner
	help_itm  []string
	load_msg  string
	toast_msg string
}

func NewFooter(app *App) *Footer {

	flex, left, right :=
		tview.NewFlex(),
		tview.NewTextView(),
		tview.NewTextView()

	spinner := tvxwidgets.NewSpinner().SetStyle(3)
	flex.AddItem(spinner, 0, 1, false).
		AddItem(left, 0, 1, false).
		AddItem(right, 30, 1, false)

	left.SetTextColor(c.Color6)
	right.SetTextColor(c.Color7)
	//TODO: change
	right.SetTextStyle(tcell.Style{}.Bold(true).Foreground(c.Color7).Underline(true))

	return &Footer{
		app:      app,
		Flex:     flex,
		left:     left,
		right:    right,
		spinner:  spinner,
		help_itm: []string{},
		load_msg: "loading",
	}

}

func (f *Footer) SetLoading() {

	// stop := make(chan struct{})
	tick := time.NewTicker(100 * time.Millisecond)
	//Por alguna razon esto no acaba de funcionar correctamente.
	// El tick se ejecuta una vez, parece que espera 1 seg (aprox) y
	// luego empieza a hacer el bucle y pinta bien el loader, no se si es
	// por el Draw y como se gestionan los distintos componentes, igual hay
	// que debugar

	update := func() {
		for {
			select {
			case <-tick.C:
				f.spinner.Pulse()
				// case <-stop:
				// 	return
			}
			f.app.Application.Draw()
		}
	}
	go update()
	// return stop

}

func (f *Footer) Update(state FooterState) {

	var txt string
	for _, s := range shortcuts[state] {
		if txt == "" {
			txt = " " + s
		} else {
			txt = txt + " - " + s
		}
	}
	f.left.SetText(txt)

	f.right.SetText("<ctrl-p> " + f.app.model.Profile)

}
