package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/rivo/tview"
	"github.com/sirupsen/logrus"
)

const folderIcon = "\uf07b"
const fileIcon = "\uf15b"
const s3BucketIcon = "\U000f0e0f"

type Ui struct {
	*tview.Application
	*tview.Pages

	NavBar       *NavBar
	ProfileModal *ProfileList
	LogGroupList *LogGroupList
	Log          *tview.TextView
	S3Page       *S3Page
	EC2Page      *EC2Page
	DebugPage    *tview.TextView

	*api.Model
}

func (ui *Ui) SelectProfile(i int, s1, s2 string, r rune) {
	logrus.Debug("select profileee")
	ui.Model.SelectProfile(i)
	ui.Model.SearchLogGroups()

	ui.ProfileModal.List.SetItemText(i, "[green]"+s1, "")

	ui.NavBar.profile.SetLabel("(p) " + ui.Model.Profile)
	for i := 0; i < len(ui.Model.LogGroups); i++ {
		ui.LogGroupList.AddItem(ui.Model.LogGroups[i], "", rune(0), nil)
	}
	ui.ProfileModal.close()
	ui.Application.SetFocus(ui.LogGroupList.List)
}

func (app *App) InitUi() {

	ui := Ui{
		Model:       &api.Model{},
		Application: tview.NewApplication(),
		Pages:       tview.NewPages(),
	}

	ui.Model.UpdateProfiles()

	ui.ProfileModal = NewProfileList(ui.Model, ui.Pages, ui.SelectProfile)
	ui.NavBar = NewNavBar(app)
	ui.LogGroupList = NewLogGroupList(app)
	ui.Log = tview.NewTextView().SetText(string(kindCloudwatch))

	ui.EC2Page = NewEc2Page(ui.Model, ui.Pages, ui.NavBar)
	ui.S3Page = NewS3Page(ui.Model, ui.Pages, ui.NavBar)
	ui.DebugPage = tview.NewTextView()

	grid := tview.NewGrid().SetRows(1, 0).SetColumns(40, 0).SetBorders(false).
		AddItem(ui.NavBar, 0, 0, 1, 2, 0, 0, true).
		AddItem(ui.LogGroupList.container, 1, 0, 1, 1, 0, 0, true).
		AddItem(ui.Log, 1, 1, 1, 1, 0, 0, true)

	ui.Pages.
		AddPage(string(kindCloudwatch), grid, true, true).
		AddPage(string(kindEC2), ui.EC2Page, true, false).
		AddPage(string(kindS3), ui.S3Page, true, false).
		AddPage(string(kindProfiles), ui.ProfileModal.container, true, true).
		AddPage(string(kindDebug), ui.DebugPage, true, false)

	ui.NavBar.cloudWatch.SetSelectedFunc(func() {
		ui.Pages.SwitchToPage(string(kindCloudwatch))
	})
	ui.NavBar.ec2.SetSelectedFunc(func() {
		ui.EC2Page.Show()
	})
	ui.NavBar.s3.SetSelectedFunc(func() {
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

		if ui.Model.Profile == "" {
			return event
		}

		if event.Rune() == '1' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindCloudwatch) {
				ui.Pages.SwitchToPage(string(kindCloudwatch))
			}
		}
		if event.Rune() == '2' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindEC2) {
				ui.EC2Page.Show()
			}
		}
		if event.Rune() == '3' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindS3) {
				ui.S3Page.Show()
			}
		}
		if event.Rune() == '3' {
			if n, _ := ui.Pages.GetFrontPage(); n != string(kindS3) {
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

type DebugPage struct {
	*tview.TextView
	pages *tview.Pages
}

func NewDebugPage(p *tview.Pages) *DebugPage {
	return &DebugPage{
		TextView: tview.NewTextView(),
		pages:    p,
	}
}

func (p *DebugPage) Show() {
	p.pages.SwitchToPage(string(kindDebug))
}
