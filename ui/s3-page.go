package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

func NewS3Page(app *App) *S3Page {

	parentList := tview.NewList().ShowSecondaryText(false)
	parentList.SetInputCapture(util.WithListInputCapture(parentList)).SetBorder(true)
	list := tview.NewList().ShowSecondaryText(false)

	list.SetInputCapture(util.WithListInputCapture(list)).SetBorder(true)
	previewList := tview.NewList().ShowSecondaryText(false)
	previewList.SetInputCapture(util.WithListInputCapture(previewList)).SetBorder(true)
	pathText := tview.NewTextView()

	return &S3Page{
		app:         app,
		parentList:  parentList,
		list:        list,
		previewList: previewList,
		pathText:    pathText,
		Grid: tview.NewGrid().SetRows(1, 0).SetColumns(-1, -3, -2).SetBorders(false).
			AddItem(pathText, 0, 0, 1, 3, 0, 0, false).
			AddItem(parentList, 1, 0, 1, 1, 0, 0, false).
			AddItem(list, 1, 1, 1, 1, 0, 0, true).
			AddItem(previewList, 1, 2, 1, 1, 0, 0, false),
	}
}

type S3Page struct {
	*tview.Grid
	app          *App
	parentList   *tview.List
	list         *tview.List
	previewList  *tview.List
	pathText     *tview.TextView
	selectedNode *api.S3Node
}

func (p *S3Page) Show() {
	model := p.app.model
	apiClient := p.app.apiClient
	p.app.Pages.SwitchToPage(string(kindS3))
	apiClient.UpdateBuckets(model.Profile)
	p.pathText.SetText("Select a bucket:")

	for _, c := range model.RootNode.Children {
		p.list.AddItem(getFileText(c), "", rune(0), nil)
	}

	p.list.SetSelectedFunc(func(i int, main string, _ string, r rune) {
		if model.BucketNode == nil {
			model.Bucket = model.RootNode.Children[i].Name
			apiClient.LsBucket(model.Profile)
			p.selectedNode = model.BucketNode
			p.refresh()
		} else {
			p.selectedNode = p.selectedNode.Children[i]
			p.refresh()
		}

	})

	p.list.SetChangedFunc(func(i int, main string, _ string, r rune) {
		if model.BucketNode != nil {
			p.selectedNode.SelectedIdx = i
			// p.refresh()
			p.previewList.Clear()
			for _, c := range p.selectedNode.Children[i].Children {
				p.previewList.AddItem(getFileText(c), "", rune(0), nil)
			}
		}
	})

	p.Grid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {

		if event.Rune() == 'l' {
			if p.selectedNode == nil {
				return event
			}

			if p.selectedNode.Children[p.list.GetCurrentItem()].Path == "s3://" {
				model.Bucket = p.selectedNode.Children[p.list.GetCurrentItem()].Name
				apiClient.LsBucket(model.Profile)
			}
			p.selectedNode = p.selectedNode.Children[p.list.GetCurrentItem()]
			p.refresh()
		}

		if event.Rune() == 'h' {
			if p.selectedNode == nil || p.selectedNode.Parent == nil {
				return event
			}
			p.selectedNode = p.selectedNode.Parent
			p.refresh()
		}

		return event
	})
}

func getFileText(n *api.S3Node) string {
	if n.Path == "s3://" {
		return icons[S3_BUCKET] + " " + n.Name
	}
	if n.IsFile {
		return icons[FILE] + " " + n.Name
	}
	return icons[FOLDER] + " " + n.Name
}

func (p *S3Page) refresh() {
	p.pathText.SetText(p.selectedNode.Path + p.selectedNode.Name)

	p.parentList.Clear()
	if p.selectedNode.Parent != nil {
		for _, c := range p.selectedNode.Parent.Children {
			p.parentList.AddItem(getFileText(c), "", rune(0), nil)
		}
		p.parentList.SetCurrentItem(p.selectedNode.Parent.SelectedIdx)
	}

	p.list.Clear()
	for _, c := range p.selectedNode.Children {
		p.list.AddItem(getFileText(c), "", rune(0), nil)
	}

	p.list.SetCurrentItem(p.selectedNode.SelectedIdx)

	p.previewList.Clear()
	for _, c := range p.selectedNode.Children[p.selectedNode.SelectedIdx].Children {
		p.previewList.AddItem(getFileText(c), "", rune(0), nil)
	}
	p.previewList.SetCurrentItem(p.selectedNode.Children[p.selectedNode.SelectedIdx].SelectedIdx)

}
