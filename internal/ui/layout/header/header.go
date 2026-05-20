package header

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/context"
)

type Model struct {
	ctx    *context.Context
	styles styles
}

type styles struct {
	main lipgloss.Style
}

func New(ctx *context.Context) Model {

	return Model{
		ctx: ctx,
		styles: styles{
			main: lipgloss.NewStyle().Background(ctx.Colors.Background2).Width(ctx.ScreenWidth),
		},
	}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	return m, nil
}
func (m Model) View() string {
	return m.styles.main.Width(m.ctx.ScreenWidth).Bold(true).Render("[ -TAWS]")
}
