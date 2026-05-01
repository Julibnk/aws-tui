package ec2page

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/context"
)

type Model struct {
	ctx *context.Context
}

func New(ctx *context.Context) Model {
	return Model{
		ctx: ctx,
	}
}

func (m Model) Update(tea.Msg) (Model, tea.Cmd) {
	return m, nil

}

func (m Model) View() string {

	return lipgloss.Place(m.ctx.ScreenWidth, m.ctx.ScreenHeight-2, 0, 0, "Cloudwatch")
}
