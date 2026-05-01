package servicelist

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/context"
	"github.com/julibnk/aws-tui/internal/ui/common"
	"github.com/julibnk/aws-tui/internal/ui/constants"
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
	PageId common.PageState
}

const favIconOn = " "
const favIconOff = " "
const listWidth = 45

func New(ctx *context.Context) Model {
	items := []list.Item{
		newItem(constants.KindCloudWatch),
		newItem(constants.KindEc2),
		newItem(constants.KindS3),
		newItem(constants.KindRds),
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
				return ChangePageMsg{
					PageId: common.PageState(m.list.Index() + 1),
				}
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

type item struct {
	service constants.Service
	fav     bool
}

func newItem(s constants.Service) item {
	return item{
		service: s,
		fav:     false,
	}
}

func (i item) FilterValue() string { return string(i.service) }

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

type itemDelegate struct {
	styles *styles
}

func (d itemDelegate) Height() int  { return 1 }
func (d itemDelegate) Spacing() int { return 0 }
func (d itemDelegate) Update(msg tea.Msg, list *list.Model) tea.Cmd {
	return nil
}

// Toggle favorite in a service list item
func (itm *item) SetToggleFav() {
	if itm.fav == true {
		itm.fav = false
	} else {
		itm.fav = true
	}
}

// Item favorite getter
func (itm item) Fav() bool {
	return itm.fav
}

func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	itm, ok := listItem.(item)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, itm.service)
	margin := listWidth - lipgloss.Width(str) - 4

	if itm.Fav() {
		str = str + " " + d.styles.favorite.MarginLeft(margin).Render(favIconOn)
	} else {
		str = str + " " + d.styles.favorite.MarginLeft(margin).Render(favIconOff)
	}

	fn := func(s ...string) string {
		if index == m.Index() {
			return d.styles.selectedItem.Render("> " + strings.Join(s, " "))
		}
		return d.styles.item.Render(strings.Join(s, " "))
	}

	fmt.Fprint(w, fn(str))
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
