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

	page := &CloudWatchPage{
		app: app,
	}
	page.LogContent = tview.NewTextView().
		SetDynamicColors(true).
		SetText(string(kindCloudwatch))
	page.LogGroups.tree = tview.NewTreeView().SetTopLevel(1).SetPrefixes([]string{
		icons[CHEVRON_DOWN] + " ",
		" ",
	})

	page.LogGroups.tree.SetSelectedFunc(
		func(node *tview.TreeNode) {
			node.GetReference()
			app.Model.TailLog(node.GetText())
			page.LogContent.SetText(tview.TranslateANSI(app.Model.Tail))
		})

	page.LogGroups.search = components.NewSearchInput(
		page.Filter,
		func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
				t := page.LogGroups.tree
				page.app.Ui.Application.SetFocus(t)
				t.SetCurrentNode(t.GetRoot())
			}
			return event
		})

	page.LogGroups.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(page.LogGroups.search, 1, 1, false).
		AddItem(page.LogGroups.tree, 0, 2, true)

	page.LogGroups.Flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == '/' {
			page.app.Ui.Application.SetFocus(page.LogGroups.search)
			page.LogGroups.tree.SetCurrentNode(nil)
			return nil
		}
		return event
	},
	)

	page.Grid = tview.NewGrid().SetRows(10, 0).SetColumns(0).SetBorders(true).
		AddItem(page.LogGroups.Flex, 0, 0, 1, 1, 0, 0, true).
		AddItem(page.LogContent, 1, 0, 1, 1, 0, 0, false)
	return page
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
