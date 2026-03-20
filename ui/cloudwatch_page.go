package ui

import (
	// "strings"

	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/ui/components"
	// "github.com/julibnk/aws-tui/logger"
	// "github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

type CloudWatchPage struct {
	*tview.Grid
	LogGroups struct {
		*tview.Flex
		tree   *tview.TreeView
		search *tview.InputField
	}
	LogContent *tview.TextView
	app        *App
}

func NewCloudWatchPage(app *App) *CloudWatchPage {

	cloudWatchPage := &CloudWatchPage{
		app: app,
	}
	cloudWatchPage.LogContent = tview.NewTextView().
		SetDynamicColors(true).
		SetText(string(kindCloudwatch))
	cloudWatchPage.LogGroups.tree = tview.NewTreeView().SetTopLevel(1).SetPrefixes([]string{
		icons[CHEVRON_DOWN] + " ",
		" ",
	})

	cloudWatchPage.LogGroups.tree.SetSelectedFunc(
		func(node *tview.TreeNode) {
			node.GetReference()
			// func(i int, s1, s2 string, r rune) {
			// app.Footer.SetLoading()
			app.Model.TailLog(node.GetText())
			cloudWatchPage.LogContent.SetText(tview.TranslateANSI(app.Model.Tail))
		})

	cloudWatchPage.LogGroups.search = components.NewSearchInput(
		cloudWatchPage.Filter,
		nil)

	cloudWatchPage.LogGroups.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(cloudWatchPage.LogGroups.search, 2, 1, false).
		AddItem(cloudWatchPage.LogGroups.tree, 0, 2, true)

	cloudWatchPage.LogGroups.Flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// listHandler := util.WithListInputCapture(lg.LogGroups.List)
		// listHandler(event)

		if event.Rune() == '/' {
			cloudWatchPage.app.Ui.Application.SetFocus(cloudWatchPage.LogGroups.search)
			cloudWatchPage.LogGroups.tree.SetCurrentNode(nil)
			return nil
		}

		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			t := cloudWatchPage.LogGroups.tree
			cloudWatchPage.app.Ui.Application.SetFocus(t)
			t.SetCurrentNode(t.GetRoot())
		}

		return event
	},
	)

	cloudWatchPage.Grid = tview.NewGrid().SetRows(10, 0).SetColumns(0).SetBorders(true).
		AddItem(cloudWatchPage.LogGroups.Flex, 0, 0, 1, 1, 0, 0, true).
		AddItem(cloudWatchPage.LogContent, 1, 0, 1, 1, 0, 0, false)

	return cloudWatchPage
}

func (lg *CloudWatchPage) UpdateList() {
	root := tview.NewTreeNode("root")
	for _, logGroup := range lg.app.Model.LogGroups {

		parent := tview.NewTreeNode(logGroup.Name).SetSelectable(true).SetExpanded(false)
		root.AddChild(parent)
		for _, child := range logGroup.LogStreams {
			parent.AddChild(tview.NewTreeNode(child).SetSelectable(true))
		}
	}
	lg.LogGroups.tree.SetRoot(root).SetCurrentNode(root)
}

func (lg *CloudWatchPage) Filter(str string) {

	root := lg.LogGroups.tree.GetRoot()
	root.ClearChildren()

	for _, logGroup := range lg.app.Model.LogGroups {
		if len(str) != 0 &&
			!strings.Contains(strings.ToLower(logGroup.Name), strings.ToLower(str)) {
			continue
		}
		parent := tview.NewTreeNode(logGroup.Name).SetSelectable(true).SetExpanded(false)
		root.AddChild(parent)
		for _, child := range logGroup.LogStreams {
			parent.AddChild(tview.NewTreeNode(child).SetSelectable(true))
		}
	}
}
