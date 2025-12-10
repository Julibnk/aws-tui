package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Ui struct {
	*tview.Application
	*tview.Pages

	NavBar       *NavBar
	ProfileModal *ProfileModal
	LogGroupList *LogGroupList
}

type Pages string

const (
	PageCloudwatch Pages = "CloudWatch"
	PageEC2        Pages = "EC2"
	PageS3         Pages = "S3"
	PageProfiles   Pages = "Profiles"
)

func NewUi(app *App) *Ui {

	ui := Ui{}
	ui.Application = tview.NewApplication()
	ui.ProfileModal = NewProfileModal(app)
	ui.NavBar = NewNavBar()
	ui.LogGroupList = NewLogGroupList(app)

	grid := tview.NewGrid().SetRows(1, 0).SetColumns(40, 0).SetBorders(false)
	grid.AddItem(ui.NavBar, 0, 0, 1, 2, 0, 0, true)
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetDynamicColors(true).SetText("[yellow]> "), 1, 1, false).
		AddItem(ui.LogGroupList, 0, 2, false)

	flex.SetTitle("LogGroups")
	flex.SetBorder(true)
	grid.AddItem(flex, 1, 0, 1, 1, 0, 0, true)
	// grid.AddItem(ui.LogGroupList, 1, 0, 1, 1, 0, 0, true)
	grid.AddItem(tview.NewTextView().SetText(string(PageCloudwatch)), 1, 1, 1, 1, 0, 0, true)

	grid2 := tview.NewGrid().SetRows(1, 0).SetColumns(0).SetBorders(false)
	grid2.AddItem(ui.NavBar, 0, 0, 1, 1, 0, 0, true)
	grid2.AddItem(tview.NewTextView().SetText(string(PageEC2)), 1, 1, 1, 1, 0, 0, true)

	grid3 := tview.NewGrid().SetRows(1, 0).SetColumns(0).SetBorders(false)
	grid3.AddItem(ui.NavBar, 0, 0, 1, 1, 0, 0, true)
	grid3.AddItem(tview.NewTextView().SetText(string(PageS3)), 1, 1, 1, 1, 0, 0, true)

	ui.Pages = tview.NewPages()
	ui.Pages.AddPage(string(PageCloudwatch), grid, true, true)
	ui.Pages.AddPage(string(PageEC2), grid2, true, false)
	ui.Pages.AddPage(string(PageS3), grid3, true, false)

	ui.Pages.AddPage(string(PageProfiles), ui.ProfileModal.container, true, true)

	ui.NavBar.cloudWatch.SetSelectedFunc(func() {
		ui.Pages.SwitchToPage("CloudWatch")
	})
	ui.NavBar.ec2.SetSelectedFunc(func() {
		ui.Pages.SwitchToPage("Ec2")
	})
	ui.NavBar.s3.SetSelectedFunc(func() {
		ui.Pages.SwitchToPage("S3")
	})

	ui.Application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'p' {
			if n, _ := ui.Pages.GetFrontPage(); n == string(PageProfiles) {
				ui.Pages.HidePage(string(PageProfiles))
			} else {
				ui.Pages.ShowPage(string(PageProfiles))
			}
		}

		if app.Profile == "" {
			return event
		}

		if event.Rune() == '1' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(PageCloudwatch) {
				ui.Pages.SwitchToPage(string(PageCloudwatch))
			}
		}

		if event.Rune() == '2' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(PageEC2) {
				ui.Pages.SwitchToPage(string(PageEC2))
			}
		}
		if event.Rune() == '3' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(PageS3) {
				ui.Pages.SwitchToPage(string(PageS3))
			}
		}
		return event
	})
	return &ui
}

func (ui *Ui) NewModal(p tview.Primitive, width, height int, closeFn func()) tview.Primitive {
	m := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)

	// handle ESC key close modal
	m.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyESC:
			closeFn()
		case tcell.KeyCtrlZ:
			closeFn()
		}
		return event
	})
	return m
}
