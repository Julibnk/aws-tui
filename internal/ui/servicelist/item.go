package servicelist

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/ui/common"
)

const favIconOn = " "
const favIconOff = " "

type item struct {
	service *common.ServicePage
	fav     bool
}

func newItem(s *common.ServicePage) item {
	return item{
		service: s,
		fav:     false,
	}
}

func (i item) FilterValue() string { return string(i.service.Name) }

type itemDelegate struct {
	styles *styles
}

func (d itemDelegate) Height() int  { return 1 }
func (d itemDelegate) Spacing() int { return 0 }
func (d itemDelegate) Update(msg tea.Msg, list *list.Model) tea.Cmd {
	return nil
}
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	itm, ok := listItem.(item)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, itm.service.Name)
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
