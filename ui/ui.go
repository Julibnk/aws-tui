package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type Icon int

const (
	FOLDER Icon = iota
	FILE
	S3_BUCKET
	CHEVRON_DOWN
	CHEVRON_LEFT
	CHEVRON_RIGHT
	CHEVRON_UP
)

var icons = map[Icon]string{
	FOLDER:        "\uf07b",
	FILE:          "\uf15b",
	S3_BUCKET:     "\U000f0e0f",
	CHEVRON_DOWN:  "\U000f0140",
	CHEVRON_LEFT:  "\U000f0141",
	CHEVRON_RIGHT: "\U000f0142",
	CHEVRON_UP:    "\U000f0143",
}

type Ui struct {
	*tview.Application
	*tview.Grid
	*tview.Pages
	*api.Model

	NavBar       *NavBar
	Footer       *Footer
	ProfileModal *ProfileList

	//Pages
	LogGroupPage *CloudWatchPage
	S3Page       *S3Page
	EC2Page      *EC2Page
	DebugPage    *DebugPage
}

func (ui *Ui) SelectProfile(i int, s1, s2 string, r rune) {
	ui.Model.SelectProfile(i)
	ui.Model.SearchLogGroups()

	ui.ProfileModal.List.SetItemText(i, "[green]"+s1, "")

	ui.LogGroupPage.UpdateList()
	// ticker.Stop()

	// ui.NavBar.profile.SetLabel("(p) " + ui.Model.Profile)
	ui.ProfileModal.close()
	ui.Application.SetFocus(ui.LogGroupPage)
}

func (app *App) InitUi() {

	c := util.NewColors()
	theme := tview.Theme{
		PrimitiveBackgroundColor:    c.Background,
		ContrastBackgroundColor:     c.Foreground,
		MoreContrastBackgroundColor: tcell.ColorGreen,
		BorderColor:                 tcell.ColorWhite,
		TitleColor:                  tcell.ColorWhite,
		GraphicsColor:               tcell.ColorGray,
		PrimaryTextColor:            c.Foreground,
		SecondaryTextColor:          tcell.ColorYellow,
		TertiaryTextColor:           tcell.ColorGreen,
		InverseTextColor:            tcell.ColorWhite,
		ContrastSecondaryTextColor:  tcell.ColorBlack,
	}
	tview.Styles = theme

	pages := tview.NewPages()

	navBar := NewNavBar(app)
	footer := NewFooter(app)

	ui := Ui{
		Grid: tview.NewGrid().SetColumns(0).SetRows(1, 0, 1).SetBorders(false).
			AddItem(navBar, 0, 0, 1, 1, 0, 0, false).
			AddItem(pages, 1, 0, 1, 1, 0, 0, true).
			AddItem(footer, 2, 0, 1, 1, 0, 0, true),
		Model:       &api.Model{},
		Application: tview.NewApplication(),
		Pages:       pages,
		Footer:      footer,
		NavBar:      navBar,
	}
	//TODO: Fix struct chaining
	ui.Model.UpdateProfiles()

	ui.ProfileModal = NewProfileList(ui.Model, ui.Pages, ui.SelectProfile)

	// Init pages
	ui.LogGroupPage = NewCloudWatchPage(app)
	ui.EC2Page = NewEc2Page(ui.Model, ui.Pages)
	ui.S3Page = NewS3Page(ui.Model, ui.Pages)
	ui.DebugPage = NewDebugPage(ui.Pages)

	ui.Footer.Update([]string{"Search: / ", "Clear: x "}, true)

	ui.Pages.
		AddPage(string(kindCloudwatch), ui.LogGroupPage, true, true).
		AddPage(string(kindEC2), ui.EC2Page, true, false).
		AddPage(string(kindS3), ui.S3Page, true, false).
		AddPage(string(kindProfiles), ui.ProfileModal.container, true, true).
		AddPage(string(kindDebug), ui.DebugPage, true, false)

		//CloudWatch
	ui.NavBar.items[0].SetSelectedFunc(func() {
		ui.Pages.SwitchToPage(string(kindCloudwatch))
	})
	//ec2
	ui.NavBar.items[1].SetSelectedFunc(func() {
		ui.EC2Page.Show()
	})
	//s3
	ui.NavBar.items[2].SetSelectedFunc(func() {
		ui.S3Page.Show()
	})

	ui.Application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'p' {
			if n, _ := ui.Pages.GetFrontPage(); n == string(kindProfiles) {
				ui.Pages.HidePage(string(kindProfiles))
			} else {
				ui.Pages.ShowPage(string(kindProfiles))
				ui.ProfileModal.Show()
			}
		}

		if event.Rune() == 'D' {
			ui.Pages.ShowPage(string(kindDebug))
		}

		if ui.Model.Profile == "" {
			return event
		}

		if event.Rune() == '1' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindCloudwatch) {
				ui.NavBar.SelectPage(0)
				ui.Pages.SwitchToPage(string(kindCloudwatch))
			}
		}
		if event.Rune() == '2' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindEC2) {
				ui.NavBar.SelectPage(1)
				ui.EC2Page.Show()
			}
		}
		if event.Rune() == '3' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindS3) {
				ui.NavBar.SelectPage(2)
				ui.S3Page.Show()
			}
		}
		return event
	})
	app.Ui = &ui
}

type Pages string

const (
	kindCloudwatch Pages = "CloudWatch"
	kindEC2        Pages = "EC2"
	kindS3         Pages = "S3"
	kindDebug      Pages = "Debug"
	kindProfiles   Pages = "Profiles"
)
