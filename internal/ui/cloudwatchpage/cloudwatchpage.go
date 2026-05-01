package cloudwatchpage

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/aws"
	"github.com/julibnk/aws-tui/internal/context"
	"github.com/julibnk/aws-tui/internal/ui/common"
)

type Model struct {
	ctx          *context.Context
	logGroupList list.Model
	firstRender  bool
}

func New(ctx *context.Context) Model {

	l := list.New([]list.Item{}, itemDelegate{}, ctx.ScreenWidth, ctx.ScreenHeight-2)
	styles := newStyles()
	l.SetDelegate(itemDelegate{
		styles: &styles,
	})

	return Model{
		ctx:          ctx,
		logGroupList: l,
		firstRender:  true,
	}

}

type itemDelegate struct {
	styles *styles
}

type styles struct {
	item         lipgloss.Style
	selectedItem lipgloss.Style
}

func newStyles() styles {
	theme := common.NewTheme()
	return styles{
		item:         theme.PrimaryTextColor.PaddingLeft(4),
		selectedItem: theme.SecondaryTextColor.PaddingLeft(2),
	}
}

func (d itemDelegate) Height() int  { return 1 }
func (d itemDelegate) Spacing() int { return 0 }
func (d itemDelegate) Update(msg tea.Msg, list *list.Model) tea.Cmd {
	return nil
}
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	// list.DefaultDelegate
	itm, ok := listItem.(aws.LogGroup)
	if !ok {
		return
	}

	str := itm.LogGroupName
	//
	fn := func(s ...string) string {
		if index == m.Index() {
			return d.styles.selectedItem.Render(">   " + strings.Join(s, " "))
		}
		return d.styles.item.Render(" " + strings.Join(s, " "))
	}
	//
	fmt.Fprint(w, fn(str))
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	//NOTE: I need to look for another "reactive" way of react to height in
	//subpages. Or check if there is a way of setting view.AltBuffer before
	//running the main tea.Program loop
	m.logGroupList.SetHeight(m.ctx.ScreenHeight - 2)

	if m.firstRender {
		m.firstRender = false
		return m, aws.DescribeLogGroups(m.ctx.Profile)
	}

	m.logGroupList, cmd = m.logGroupList.Update(msg)
	cmds = append(cmds, cmd)

	switch msg := msg.(type) {
	case aws.LogGroupMsg:

		var itms []list.Item

		// m.logGroupList.SetItems(msg)
		for _, itm := range msg {
			itms = append(itms, itm)
		}
		m.logGroupList.SetItems(itms)

	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return lipgloss.Place(m.ctx.ScreenWidth, m.ctx.ScreenHeight-2, 0, 0, m.logGroupList.View())
}
