package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
	"github.com/sirupsen/logrus"
)

const folderIcon = "\uf07b"
const fileIcon = "\uf15b"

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
	ui.NavBar = NewNavBar()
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

type S3Page struct {
	*tview.Grid
	parentList   *tview.List
	list         *tview.List
	previewList  *tview.List
	pathText     *tview.TextView
	selectedNode *api.S3Node
	model        *api.Model
	pages        *tview.Pages
}

func (p *S3Page) Show() {
	p.pages.SwitchToPage(string(kindS3))
	p.model.UpdateBuckets()
	p.pathText.SetText("Select a bucket:")

	for i := 0; i < len(p.model.RootNode.Children); i++ {
		p.list.AddItem(p.model.RootNode.Children[i].Name, "", rune(0), nil)
	}

	p.list.SetSelectedFunc(func(i int, main string, _ string, r rune) {

		if p.model.BucketNode == nil {
			p.model.Bucket = p.model.RootNode.Children[i].Name
			p.model.LsBucket()
			p.selectedNode = p.model.BucketNode
		} else {
			p.selectedNode = p.selectedNode.Children[i]
		}

		p.refresh()

	})

	p.list.SetChangedFunc(func(i int, main string, _ string, r rune) {
		if p.model.BucketNode != nil {
			p.selectedNode.SelectedIdx = i
			// p.refresh()
			p.previewList.Clear()
			for _, b := range p.selectedNode.Children[i].Children {
				p.previewList.AddItem(b.Name, "", rune(0), nil)
			}
		}
	})

	p.Grid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {

		if event.Rune() == 'l' {
			p.selectedNode = p.selectedNode.Children[p.list.GetCurrentItem()]
			p.refresh()
		}

		if event.Rune() == 'h' {
			p.selectedNode = p.selectedNode.Parent
			p.refresh()
		}

		return event
	})

}

func getFileText(n *api.S3Node) string {
	var text string
	if n.IsFile {
		text = fileIcon + n.Name
	} else {
		text = folderIcon + n.Name
	}
	return text
}

func (p *S3Page) refresh() {
	logrus.Warn("              ")
	logrus.Warn("Start refresh")
	logrus.Warn("selectedNode: ", p.selectedNode)
	logrus.Warn("parent: ", p.selectedNode.Parent)
	logrus.Warn("Children: ", p.selectedNode.Children[p.selectedNode.SelectedIdx])

	p.pathText.SetText(p.selectedNode.Path + p.selectedNode.Name)

	p.parentList.Clear()
	if p.selectedNode.Parent != nil {
		for _, c := range p.selectedNode.Parent.Children {
			p.parentList.AddItem(getFileText(c), "", rune(0), nil)
		}
		p.parentList.SetCurrentItem(p.selectedNode.Parent.SelectedIdx)
		logrus.Warn("parent list indx: ", p.selectedNode.Parent.SelectedIdx)
	}

	p.list.Clear()
	for _, c := range p.selectedNode.Children {
		p.list.AddItem(getFileText(c), "", rune(0), nil)
	}

	logrus.Warn("sel node indx: ", p.selectedNode.SelectedIdx)
	p.list.SetCurrentItem(p.selectedNode.SelectedIdx)

	p.previewList.Clear()
	for _, c := range p.selectedNode.Children[p.selectedNode.SelectedIdx].Children {
		p.previewList.AddItem(getFileText(c), "", rune(0), nil)
	}
	logrus.Warn("preview lsit indx: ", p.selectedNode.Children[p.selectedNode.SelectedIdx].SelectedIdx)
	p.previewList.SetCurrentItem(p.selectedNode.Children[p.selectedNode.SelectedIdx].SelectedIdx)

}

func NewS3Page(m *api.Model, p *tview.Pages, n *NavBar) *S3Page {
	parentList := tview.NewList().ShowSecondaryText(false)
	parentList.SetInputCapture(util.WithListInputCapture(parentList)).SetBorder(true)
	list := tview.NewList().ShowSecondaryText(false)
	list.SetInputCapture(util.WithListInputCapture(list)).SetBorder(true)
	previewList := tview.NewList().ShowSecondaryText(false)
	previewList.SetInputCapture(util.WithListInputCapture(previewList)).SetBorder(true)
	pathText := tview.NewTextView().SetText("sfadfas")

	return &S3Page{
		model:       m,
		pages:       p,
		parentList:  parentList,
		list:        list,
		previewList: previewList,
		pathText:    pathText,
		Grid: tview.NewGrid().SetRows(1, 1, 0).SetColumns(-1, -3, -2).SetBorders(false).
			AddItem(n, 0, 0, 1, 3, 0, 0, false).
			AddItem(pathText, 1, 0, 1, 3, 0, 0, false).
			AddItem(parentList, 2, 0, 1, 1, 0, 0, false).
			AddItem(list, 2, 1, 1, 1, 0, 0, true).
			AddItem(previewList, 2, 2, 1, 1, 0, 0, false),
	}
}

type EC2Page struct {
	*tview.Grid
	list      *tview.List
	model     *api.Model
	pages     *tview.Pages
	table     *tview.Table
	instances []string
}

func (p *EC2Page) Show() {
	p.pages.SwitchToPage(string(kindEC2))
	p.ShowInstances()
}

func NewEc2Page(m *api.Model, p *tview.Pages, n *NavBar) *EC2Page {
	t := tview.NewTable()

	return &EC2Page{
		model: m,
		pages: p,
		table: t,
		Grid: tview.NewGrid().SetRows(1, 0).SetColumns(0).SetBorders(false).
			AddItem(n, 0, 0, 1, 1, 0, 0, true).
			AddItem(t, 1, 1, 1, 1, 0, 0, true),
	}
}

func (p *EC2Page) ShowInstances() {
	p.model.SearchInstanceList()
	row, col := len(p.model.Ec2Instances), 1
	//header
	for r := 0; r > row; r++ {

		ec2 := p.model.Ec2Instances[r]
		p.table.SetCellSimple(r, col, ec2.Name)
	}

}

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
