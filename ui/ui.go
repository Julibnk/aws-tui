package ui

import (
	"log/slog"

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

type App struct {
	*tview.Application
	*tview.Grid
	*tview.Pages
	// *api.Model

	model     *api.Model
	apiClient *api.Client

	NavBar       *NavBar
	Footer       *Footer
	ProfileModal *ProfileList

	//Pages
	LogGroupPage *CloudWatchPage
	S3Page       *S3Page
	EC2Page      *EC2Page
	MsgModal     *MsgModal
}

type MsgModal struct {
	*tview.Modal
}

func NewMsgModal(app *App) *MsgModal {
	var m MsgModal
	m.Modal = tview.NewModal().
		SetBackgroundColor(c.Background)
	m.Modal.SetBorderStyle(tcell.Style{}.Background(c.Background))
	m.Modal.SetTitle("Info")
	m.Modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		app.Pages.HidePage(string(kindLogModal))
		return event
	})
	m.Modal.SetBorder(true)
	return &m
}

func (app *App) ChangeProfile(i int, s1, s2 string, r rune) {
	app.model.Profile = app.model.Profiles[i].Name

	if err := app.apiClient.AwsSso(app.model.Profile); err != nil {
		app.ShowErr(err.Error())
		return
	}

	if _, err := app.apiClient.DescribeLogGroups(app.model.Profile); err != nil {
		app.ShowErr(err.Error())
		return
	}
	app.ProfileModal.List.SetItemText(i, "[green]"+s1, "")
	app.LogGroupPage.UpdateList()
	// ticker.Stop()

	// app.NavBar.profile.SetLabel("(p) " + app.Model.Profile)
	app.ProfileModal.close()
	app.Application.SetFocus(app.LogGroupPage)
}

func NewApp() *App {

	model := api.NewModel()
	client := api.NewApiClient(model)
	app := &App{}
	util.InitTheme()

	app.Pages = tview.NewPages()

	app.model = model
	app.apiClient = client
	app.NavBar = NewNavBar(app)
	app.Footer = NewFooter(app)
	app.Grid = tview.NewGrid().SetColumns(0).SetRows(1, 0, 1).SetBorders(false).
		AddItem(app.NavBar, 0, 0, 1, 1, 0, 0, false).
		AddItem(app.Pages, 1, 0, 1, 1, 0, 0, true).
		AddItem(app.Footer, 2, 0, 1, 1, 0, 0, true)
		// Model:       &api.Model{},
	app.Application = tview.NewApplication()
	if _, err := app.apiClient.GetProfiles(); err != nil {
		app.ShowErr(err.Error())
	}

	// Init pages
	app.ProfileModal = NewProfileList(app)
	app.LogGroupPage = NewCloudWatchPage(app)
	app.EC2Page = NewEc2Page(app)
	app.S3Page = NewS3Page(app)

	app.MsgModal = NewMsgModal(app)
	app.Footer.Update([]string{"Search: / ", "Clear: x "}, true)

	app.Pages.
		AddPage(string(kindCloudwatch), app.LogGroupPage, true, true).
		AddPage(string(kindEC2), app.EC2Page, true, false).
		AddPage(string(kindS3), app.S3Page, true, false).
		AddPage(string(kindProfiles), app.ProfileModal.container, true, true).
		AddPage(string(kindLogModal), app.MsgModal, true, false)

	//CloudWatch
	app.NavBar.items[0].SetSelectedFunc(func() {
		app.Pages.SwitchToPage(string(kindCloudwatch))
	})
	//ec2
	app.NavBar.items[1].SetSelectedFunc(func() {
		app.EC2Page.Show()
	})
	//s3
	app.NavBar.items[2].SetSelectedFunc(func() {
		app.S3Page.Show()
	})

	app.Application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// if event.Rune() == 'p' {
		// 	if n, _ := app.Pages.GetFrontPage(); n == string(kindProfiles) {
		// 		app.Pages.HidePage(string(kindProfiles))
		// 	} else {
		// 		app.Pages.ShowPage(string(kindProfiles))
		// 		app.ProfileModal.Show()
		// 	}
		// }

		if app.model.Profile == "" {
			return event
		}

		if event.Rune() == '1' {
			if n, _ := app.Pages.GetFrontPage(); n != string(kindCloudwatch) {
				app.NavBar.SelectPage(0)
				app.Pages.SwitchToPage(string(kindCloudwatch))
			}
		}
		if event.Rune() == '2' {
			if n, _ := app.Pages.GetFrontPage(); n != string(kindEC2) {
				app.NavBar.SelectPage(1)
				app.EC2Page.Show()
			}
		}
		if event.Rune() == '3' {
			if n, _ := app.Pages.GetFrontPage(); n != string(kindS3) {
				app.NavBar.SelectPage(2)
				app.S3Page.Show()
			}
		}
		return event
	})
	return app
}

func (app *App) ShowErr(msg string) {
	app.ShowMsg(msg, slog.LevelError)
}

func (app *App) ShowInfo(msg string) {
	app.ShowMsg(msg, slog.LevelInfo)
}

func (app *App) ShowWarn(msg string) {
	app.ShowMsg(msg, slog.LevelWarn)
}

func (app *App) ShowMsg(msg string, lvl slog.Level) {
	c := util.NewColors()
	var msgType string
	switch lvl {
	case slog.LevelInfo:
		msgType = "[" + c.Info.CSS() + "] info: "
	case slog.LevelWarn:
		msgType = "[" + c.Warn.CSS() + "] warn: "
	case slog.LevelError:
		msgType = "[" + c.Error.CSS() + "] error: "
	}

	app.MsgModal.SetText(msgType + msg)
	app.Pages.ShowPage(string(kindLogModal))
	app.Pages.SendToFront(string(kindLogModal))
	app.Application.SetFocus(app.MsgModal)
}

type Pages string

const (
	kindCloudwatch Pages = "CloudWatch"
	kindEC2        Pages = "EC2"
	kindS3         Pages = "S3"
	kindProfiles   Pages = "Profiles"
	kindLogModal   Pages = "LogModal"
)
