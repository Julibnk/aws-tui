package ui

import (
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/navidys/tvxwidgets"
	"github.com/rivo/tview"
)

type NavBar struct {
	*tview.Flex
	cloudWatch *tview.Button
	s3         *tview.Button
	ec2        *tview.Button
	style      tcell.Style
	selStyle   tcell.Style
	// profile    *tview.TextView
}

func NewNavBar(app *App) *NavBar {
	f := tview.NewFlex()
	f.SetBackgroundColor(app.Color.Selection_background)

	s := tcell.StyleDefault.Background(app.Color.Selection_background).Foreground(app.Color.Foreground)
	ss := tcell.StyleDefault.Background(app.Color.Selection_foreground).Foreground(app.Color.Color0)
	nv := &NavBar{
		Flex:       f,
		cloudWatch: tview.NewButton("1:CloudWatch").SetStyle(s),
		ec2:        tview.NewButton("2:EC2").SetStyle(s),
		s3:         tview.NewButton("3:S3").SetStyle(s),
		style:      s,
		selStyle:   ss,

		// profile:    tview.NewTextView(),
	}

	a := tview.NewBox()
	a.SetBackgroundColor(app.Color.Color3)

	// f.Flex.AddItem(tview.NewTextView().SetText(s).SetTextStyle(f.style), 10, 1, false)
	nv.Flex.AddItem(nv.cloudWatch, 0, 1, false)
	nv.Flex.AddItem(nv.ec2, 0, 1, false)
	nv.Flex.AddItem(nv.s3, 0, 1, false)
	nv.Flex.AddItem(tview.NewTextView().SetTextStyle(s), 0, 1, false)

	// nv.Flex.SetBorder(true)
	nv.cloudWatch.SetBorder(false)
	nv.s3.SetBorder(false)
	nv.ec2.SetBorder(false)

	return nv
}

func (nv *NavBar) SelectPage(p Pages) {

	nv.cloudWatch.SetStyle(nv.style)
	nv.ec2.SetStyle(nv.style)
	nv.s3.SetStyle(nv.style)

	switch p {

	case kindEC2:
		nv.ec2.SetStyle(nv.selStyle)
	case kindCloudwatch:
		nv.cloudWatch.SetStyle(nv.selStyle)
	case kindS3:
		nv.s3.SetStyle(nv.selStyle)

	}

}

type Footer struct {
	app *App
	*tview.Flex
	style   tcell.Style
	spinner *tvxwidgets.Spinner
}

func NewFooter(app *App) *Footer {
	f := tview.NewFlex()
	f.SetBackgroundColor(app.Color.Color3)
	return &Footer{
		app:     app,
		Flex:    f,
		spinner: tvxwidgets.NewSpinner().SetStyle(3),
		style:   tcell.Style{}.Background(app.Color.Color6).Foreground(app.Color.Color0),
	}

}

// TODO: fix loading
func (f *Footer) SetLoading() {
	tick := time.NewTicker(100 * time.Millisecond)
	for {
		select {
		case <-tick.C:
			f.spinner.Pulse()
		}
		f.app.Application.Draw()
	}

}

func (f *Footer) Write(lbl []string) {
	f.Flex.Clear()
	f.Flex.AddItem(f.spinner, 10, 1, false)
	for _, s := range lbl {
		f.Flex.AddItem(tview.NewTextView().SetText(s).SetTextStyle(f.style), 10, 1, false)
	}

	f.Flex.AddItem(tview.NewTextView().SetTextStyle(f.style), 0, 1, false)

}
