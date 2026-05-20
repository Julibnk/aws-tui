package servicelist

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/context"
	"github.com/julibnk/aws-tui/internal/ui/common"
)

type Model struct {
	ctx     *context.Context
	visible bool
	list    list.Model
	filter  filter
	styles  styles
	keymaps keymaps
}

type switchState int

const (
	filterAll switchState = iota
	filterFav
)

type filter struct {
	state  switchState
	search string
}

type ChangePageMsg struct {
	PageId *common.ServicePage
}

const listWidth = 45

func New(ctx *context.Context) Model {
	items := []list.Item{
		newItem(common.CloudwatchPage),
		newItem(common.S3Page),
		newItem(common.EC2Page),
		newItem(common.RdsPage),
	}
	l := list.New(items, itemDelegate{}, listWidth, 20)

	l.SetShowStatusBar(false)
	l.SetShowFilter(false)
	l.SetShowHelp(false)
	l.SetShowTitle(false)
	l.SetFilteringEnabled(false)
	styles := newStyles()
	keymaps := newKeyMap()
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			keymaps.setFav,
		}
	}

	l.SetDelegate(itemDelegate{styles: &styles})

	return Model{
		ctx:     ctx,
		visible: false,
		list:    l,
		styles:  styles,
		keymaps: keymaps,
		filter: filter{
			state:  filterAll,
			search: "",
		},
	}

}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {

	var cmds []tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, m.keymaps.setFav) {
			if itm, ok := m.list.SelectedItem().(item); ok {
				itm.SetToggleFav()
				m.list.SetItem(m.list.Index(), itm)
			}
		}

		if key.Matches(msg, m.keymaps.selectItem) {
			m.SetVisible(false)
			cmd = func() tea.Msg {
				if itm, ok := m.list.SelectedItem().(item); ok {
					return ChangePageMsg{
						PageId: itm.service,
					}

				} else {
					return errors.New("Invalid page in service list")
				}

				// itm := a.(item)

			}
			cmds = append(cmds, cmd)
		}

		if key.Matches(msg, m.keymaps.toggleFilter) {
			m.ToggleFilterState()
		}

	}

	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {

	art := ` ████████╗ █████╗ ██╗    ██╗███████╗
╚══██╔══╝██╔══██╗██║    ██║██╔════╝
   ██║   ███████║██║ █╗ ██║███████╗
   ██║   ██╔══██║██║███╗██║╚════██║
   ██║   ██║  ██║╚███╔███╔╝███████║
   ╚═╝   ╚═╝  ╚═╝ ╚══╝╚══╝ ╚══════╝
   `

	str := lipgloss.JoinVertical(lipgloss.Center, art, m.renderFilter(), m.list.View(), "footer")
	str = lipgloss.Place(lipgloss.Width(str), lipgloss.Height(str), 0, 0, str)
	str = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Render(str)

	return str
}

func (m Model) renderFilter() string {
	s := strings.Builder{}

	sAll := fmt.Sprintf(" All %d ", len(m.list.Items()))
	sFav := "   Favs "

	if m.filter.state == filterAll {
		s.WriteString(m.styles.switchUnsel.Render(sFav))
		s.WriteString(m.styles.switchSel.Render(sAll))
	} else {
		s.WriteString(m.styles.switchSel.Render(sFav))
		s.WriteString(m.styles.switchUnsel.Render(sAll))
	}

	s.WriteString("   Search AWS services")
	s.WriteString("\n")
	return s.String()

}

type keymaps struct {
	setFav       key.Binding
	selectItem   key.Binding
	toggleFilter key.Binding
}

func newKeyMap() keymaps {
	return keymaps{
		setFav: key.NewBinding(
			key.WithKeys("F"),
			key.WithHelp("F", "toggle fav"),
		),
		selectItem: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select item"),
		),
		toggleFilter: key.NewBinding(
			key.WithKeys("T"),
			key.WithHelp("T", "toggle filter"),
		),
	}
}

type styles struct {
	item         lipgloss.Style
	selectedItem lipgloss.Style
	favorite     lipgloss.Style

	//Switch styles
	switchSel   lipgloss.Style
	switchUnsel lipgloss.Style
}

func newStyles() styles {
	// l.Styles.
	theme := common.NewTheme()
	color := common.NewColors()
	return styles{
		item:         theme.PrimaryTextColor.PaddingLeft(4).Width(50),
		selectedItem: theme.SecondaryTextColor.PaddingLeft(2).Width(50),
		favorite:     lipgloss.NewStyle().Foreground(color.Error),
		switchSel:    lipgloss.NewStyle().Background(color.Color3).Foreground(color.Background),
		switchUnsel:  lipgloss.NewStyle().Background(color.Background2),
	}
}

func (m *Model) SetVisible(visible bool) {
	m.visible = visible
}

func (m Model) Visible() bool {
	return m.visible
}

func (m *Model) ToggleFilterState() {
	if m.filter.state == filterAll {
		m.filter.state = filterFav
	} else {
		m.filter.state = filterAll
	}
}
