package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type NavBar struct {
	*tview.Grid
	cloudWatch *tview.Button
	s3         *tview.Button
	ec2        *tview.Button
	profile    *tview.TextView
}

func NewNavBar() *NavBar {

	nv := &NavBar{
		Grid:       tview.NewGrid().SetRows(0).SetColumns(20, 20, 20, 0, 20).SetBorders(false),
		cloudWatch: tview.NewButton("(1) CloudWatch").SetStyle(tcell.StyleDefault.Background(tcell.ColorDarkGreen).Foreground(tcell.ColorRed)),
		ec2:        tview.NewButton("(2) EC2").SetStyle(tcell.StyleDefault.Background(tcell.ColorDarkGreen).Foreground(tcell.ColorRed)),
		s3:         tview.NewButton("(3) S3").SetStyle(tcell.StyleDefault.Background(tcell.ColorDarkGreen).Foreground(tcell.ColorRed)),
		profile:    tview.NewTextView(),
	}

	nv.Grid.AddItem(nv.cloudWatch, 0, 0, 1, 1, 0, 0, false)
	nv.Grid.AddItem(nv.ec2, 0, 1, 1, 1, 0, 0, false)
	nv.Grid.AddItem(nv.s3, 0, 2, 1, 1, 0, 0, false)
	nv.Grid.AddItem(nv.profile, 0, 4, 1, 1, 0, 0, false)

	nv.Grid.SetBorder(false)
	nv.cloudWatch.SetBorder(false)
	nv.s3.SetBorder(false)
	nv.ec2.SetBorder(false)

	return nv

}
