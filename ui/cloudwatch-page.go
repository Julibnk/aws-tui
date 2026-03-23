package ui

import (
	// "strings"

	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/ui/components"
	"github.com/rivo/tview"
)

//TODO
// - add reference con node type
// - enter if parent collapse
//     - change icon
// - enter if chidren get-log-events
// - t in parent tail

type LogGroups struct {
	*tview.Flex
	tree   *tview.TreeView
	search *tview.InputField
}

type CloudWatchPage struct {
	*tview.Grid
	LogGroups  *LogGroups
	LogContent *tview.TextView
	app        *App
}

func NewCloudWatchPage(app *App) *CloudWatchPage {

	model := app.model
	apiClient := app.apiClient

	page := &CloudWatchPage{
		app: app,
		LogContent: tview.NewTextView().
			SetDynamicColors(true).
			SetTextAlign(tview.AlignCenter).
			SetText(string("\n\n\n\n\n Empty log content :(")),
		LogGroups: &LogGroups{
			tree: tview.NewTreeView().SetTopLevel(1).SetPrefixes([]string{
				icons[CHEVRON_DOWN] + " ",
				" ",
			}),
			search: components.NewSearchInput(nil, nil),
		},
	}

	LogContent := page.LogContent
	LogGroups := page.LogGroups

	//Set up Log group list
	LogGroups.tree.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		node := LogGroups.tree.GetCurrentNode()
		if node.GetLevel() == 1 && event.Rune() == 't' {
			apiClient.TailLog(model.Profile, node.GetText())
			LogContent.SetTextAlign(tview.AlignLeft).SetText(tview.TranslateANSI(model.Tail))
			app.Application.SetFocus(LogContent)
			LogGroups.tree.SetCurrentNode(nil)
			LogContent.SetBorder(true).SetTitle(" tailing ").SetTitleAlign(tview.AlignLeft)
		}
		return event
	})

	LogGroups.tree.SetSelectedFunc(
		func(node *tview.TreeNode) {
			node.GetReference()
			if node.IsExpanded() {
				node.Collapse()
			} else {
				node.Expand()
			}
		})

	LogGroups.search.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		//Handles focus back from search field to the tree view
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			t := page.LogGroups.tree
			page.app.Application.SetFocus(t)
			t.SetCurrentNode(t.GetRoot())
		}
		return event
	})

	LogGroups.search.SetChangedFunc(page.Filter)

	LogGroups.Flex = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(page.LogGroups.search, 1, 1, false).
		AddItem(page.LogGroups.tree, 0, 2, true)

	LogGroups.Flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == '/' {
			page.app.Application.SetFocus(LogGroups.search)
			LogGroups.tree.SetCurrentNode(nil)
			return nil
		}

		return event
	},
	)

	LogContent.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			t := LogGroups.tree
			page.app.Application.SetFocus(t)
			t.SetCurrentNode(t.GetRoot())
			return nil
		}
		if event.Rune() == 'F' {
			page.Grid = tview.NewGrid().SetRows(1, 0).SetColumns(0).SetBorders(true)
			// 	page.app.Application.Draw()
		}
		return event

	})

	page.Grid = tview.NewGrid().SetRows(10, 0).SetColumns(0).SetBorders(true).
		AddItem(LogGroups.Flex, 0, 0, 1, 1, 0, 0, true).
		AddItem(LogContent, 1, 0, 1, 1, 0, 0, false)

	return page
}

func (lg *CloudWatchPage) UpdateList() {
	model := lg.app.model
	root := tview.NewTreeNode("root")
	for _, logGroup := range model.LogGroups {

		parent := tview.NewTreeNode(logGroup.Name).SetSelectable(true).SetExpanded(false)
		root.AddChild(parent)
		for _, child := range logGroup.LogStreams {
			parent.AddChild(tview.NewTreeNode(child).SetSelectable(true))
		}
	}
	lg.LogGroups.tree.SetRoot(root).SetCurrentNode(root)
}

func (lg *CloudWatchPage) Filter(str string) {

	model := lg.app.model
	root := lg.LogGroups.tree.GetRoot()
	root.ClearChildren()

	for _, logGroup := range model.LogGroups {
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
