package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/rivo/tview"
)

const folderIcon = "\uf07b"
const fileIcon = "\uf15b"
const s3BucketIcon = "\U000f0e0f"

type Ui struct {
	*tview.Application
	*tview.Grid
	*tview.Pages
	*api.Model

	NavBar       *NavBar
	Footer       *Footer
	ProfileModal *ProfileList

	//Pages
	LogGroupPage *LogGroupPage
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

	theme := tview.Theme{
		PrimitiveBackgroundColor:    app.Color.Background,
		ContrastBackgroundColor:     app.Color.Foreground,
		MoreContrastBackgroundColor: tcell.ColorGreen,
		BorderColor:                 tcell.ColorWhite,
		TitleColor:                  tcell.ColorWhite,
		GraphicsColor:               tcell.ColorGray,
		PrimaryTextColor:            app.Color.Foreground,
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
	ui.LogGroupPage = NewLogGroupList(app)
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

func NewModal(p tview.Primitive, width, height int, closeFn func()) tview.Primitive {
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

type Pages string

const (
	kindCloudwatch Pages = "CloudWatch"
	kindEC2        Pages = "EC2"
	kindS3         Pages = "S3"
	kindDebug      Pages = "Debug"
	kindProfiles   Pages = "Profiles"
)
