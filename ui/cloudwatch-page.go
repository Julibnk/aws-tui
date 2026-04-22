package ui

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/ui/components"
	"github.com/rivo/tview"
)

//TODO:
// - enter if chidren get-log-events
// - t in parent tail

type LogGroups struct {
	*tview.Flex
	tree   *tview.TreeView
	search *tview.InputField
}

type CloudWatchPage struct {
	*tview.Grid
	LogGroups    *LogGroups
	LogContent   *tview.TextView
	selectedNode *tview.TreeNode
	fullscreen   bool
	app          *App
}

func NewCloudWatchPage(app *App) *CloudWatchPage {

	model := app.model
	apiClient := app.apiClient

	page := &CloudWatchPage{
		app: app,
		LogContent: tview.NewTextView().
			SetDynamicColors(true).
			SetTextAlign(tview.AlignCenter).
			SetText(string("\n\n\n\n\n\n\n Empty log content :(")),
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

	//*******************************************
	// LOG GROUP
	//*******************************************

	LogGroups.tree.SetChangedFunc(func(node *tview.TreeNode) {
		switch node.GetReference().(type) {
		case api.LogGroup:
			app.Footer.Update(kindLogGroup)
		case api.LogStream:
			app.Footer.Update(kindLogStream)
		}
	})

	LogGroups.tree.SetFocusFunc(func() {
		if page.selectedNode != nil {
			LogGroups.tree.SetCurrentNode(page.selectedNode)
		}
	})

	LogGroups.tree.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		node := LogGroups.tree.GetCurrentNode()
		if node == nil {
			return event
		}

		switch ref := node.GetReference().(type) {
		case api.LogGroup:
			if event.Rune() == 't' {
				page.selectedNode = node
				LogGroups.tree.SetCurrentNode(nil)
				apiClient.LogsTail(model.Profile, ref.LogGroupName)
				LogContent.SetTextAlign(tview.AlignLeft).SetText(tview.TranslateANSI(model.Tail))
				app.Application.SetFocus(LogContent)
			}
		case api.LogStream:
		}

		return event
	})

	LogGroups.tree.SetSelectedFunc(
		func(node *tview.TreeNode) {
			switch ref := node.GetReference().(type) {
			case api.LogGroup:
				if node.IsExpanded() {
					node.Collapse()
				} else {
					app.Footer.SetLoading()
					app.apiClient.DescribeLogStreams(app.model.Profile, &ref)
					node.ClearChildren()
					node.SetText(ref.LogGroupName + "[" + c.Color3.CSS() + "]" + " (" + strconv.Itoa(len(ref.LogStreams)) + ")")
					for _, ls := range ref.LogStreams {
						childNode := tview.NewTreeNode(ls.LogStreamName + " [" + c.Color5.CSS() + "]" + time.UnixMilli(ls.CreationTime).Format("2006-01-02 15:04:05")).SetSelectable(true).SetExpanded(false)
						childNode.SetReference(ls)
						node.AddChild(childNode)
					}
					node.Expand()
				}
			case api.LogStream:
				slog.Debug("selected logstream", slog.Any("logstream", ref))
			}

		})

	LogGroups.search.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		//Handles focus back from search field to the tree view
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			t := page.LogGroups.tree
			page.app.Application.SetFocus(t)
			// t.SetCurrentNode(t.GetRoot())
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
			if page.fullscreen {
				page.toggleFullScreen()
			}
			page.app.Application.SetFocus(LogGroups.search)
			// LogGroups.tree.SetCurrentNode(nil)
			return nil
		}
		return event
	})

	LogGroups.Flex.SetBlurFunc(func() {
		// LogGroups.tree.SetCurrentNode(nil)
	})

	//*******************************************
	// LOG CONTENT
	//*******************************************
	LogContent.SetBorder(true).SetTitle(" Log content ").SetTitleAlign(tview.AlignLeft)
	LogContent.SetBorderStyle(tcell.Style{}.Foreground(c.Foreground2))
	LogContent.SetTitleColor(c.Foreground2)

	LogContent.SetFocusFunc(func() {
		app.Footer.Update(kindLogContent)
		if node := LogGroups.tree.GetCurrentNode(); node != nil {
			switch ref := node.GetReference().(type) {
			case api.LogGroup:
				LogContent.SetTitle(ref.LogGroupName)
			case api.LogStream:
				LogContent.SetTitle(ref.LogStreamName)
			}
		}
		LogContent.SetBorderStyle(tcell.Style{}.Foreground(c.Color3))
		LogContent.SetTitleColor(c.Color7)
	})

	LogContent.SetBlurFunc(func() {
		app.Footer.Update(kindLogContent)
		LogContent.SetBorderStyle(tcell.Style{}.Foreground(c.Foreground2))
		LogContent.SetTitleColor(c.Foreground2)
	})

	LogContent.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			t := LogGroups.tree
			page.app.Application.SetFocus(t)
			return nil
		}
		if event.Rune() == 'F' {
			page.toggleFullScreen()
		}
		return event
	})

	page.Grid = tview.NewGrid().SetRows(10, 0).SetColumns(0).SetBorders(true).
		AddItem(LogGroups, 0, 0, 1, 1, 0, 0, true).
		AddItem(LogContent, 1, 0, 1, 1, 0, 0, false)

	return page
}

func (page *CloudWatchPage) toggleFullScreen() {

	page.Grid.Clear()
	if page.fullscreen {
		page.Grid.SetRows(10, 0).SetColumns(0).SetBorders(true).
			AddItem(page.LogGroups, 0, 0, 1, 1, 0, 0, true).
			AddItem(page.LogContent, 1, 0, 1, 1, 0, 0, false)
		page.fullscreen = false

	} else {
		page.Grid.SetRows(0).SetColumns(0).SetBorders(true).
			AddItem(page.LogContent, 0, 0, 1, 1, 0, 0, true)
		page.fullscreen = true

	}
}

func (lg *CloudWatchPage) UpdateList() {
	model := lg.app.model
	root := tview.NewTreeNode("root")
	for _, group := range model.LogGroups {

		parent := tview.NewTreeNode(group.LogGroupName).SetSelectable(true).SetExpanded(false)
		parent.SetReference(group)
		root.AddChild(parent)
		if group.LogStreams != nil {
			for _, child := range group.LogStreams {
				parent.AddChild(tview.NewTreeNode(child.LogStreamName).SetSelectable(true))
			}
		}
	}
	lg.LogGroups.tree.SetRoot(root).SetCurrentNode(root)
}

// TODO: Unify filter, update and setSelectedFunc
// 1 - when creating the component init root node.
// 2 - Unify update and filter in single funcion
// 3 - Refresh with that function when setSelectedFunc
func (lg *CloudWatchPage) Filter(str string) {

	model := lg.app.model
	root := lg.LogGroups.tree.GetRoot()
	root.ClearChildren()

	for _, group := range model.LogGroups {
		if len(str) != 0 &&
			!strings.Contains(strings.ToLower(group.LogGroupName), strings.ToLower(str)) {
			continue
		}

		parent := tview.NewTreeNode(group.LogGroupName).SetSelectable(true).SetExpanded(false)
		parent.SetReference(group)
		root.AddChild(parent)
		if group.LogStreams != nil {
			for _, ls := range group.LogStreams {
				childNode := tview.NewTreeNode(ls.LogStreamName + " [red]" + time.UnixMilli(ls.CreationTime).Format("2006-01-02 15:04:05")).SetSelectable(true).SetExpanded(false)
				childNode.SetReference(ls)
				parent.AddChild(childNode)
			}
		}

		// parent.SetReference(group)
		// root.AddChild(parent)
		// for _, child := range group.LogStreams {
		// 	child :=
		// 		parent.AddChild(tview.NewTreeNode(child).SetSelectable(true))
		// }
	}
}
