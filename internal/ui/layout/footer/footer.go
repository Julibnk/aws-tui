package footer

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/context"
)

const height = 1

type Model struct {
	ctx    *context.Context
	height int
	error  error
	styles styles
}

type styles struct {
	main    lipgloss.Style
	account lipgloss.Style
	error   lipgloss.Style
}

func New(ctx *context.Context) Model {

	return Model{
		ctx:    ctx,
		height: height,
		styles: styles{
			main:    lipgloss.NewStyle().Background(ctx.Colors.Background2).Foreground(ctx.Colors.Error),
			account: lipgloss.NewStyle().Background(ctx.Colors.Foreground).Foreground(ctx.Colors.Background),
			error:   lipgloss.NewStyle().Background(ctx.Colors.Background2).Foreground(ctx.Colors.Error), //Not used by now
		},
	}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	return m, nil
}
func (m Model) View() string {
	rightSection := m.ctx.Profile + ":" + m.ctx.Region

	var leftSection string

	if m.error != nil {
		leftSection = "Error: " + m.error.Error()
	}
	w := lipgloss.Width(rightSection)
	s := m.styles.main.Width(m.ctx.ScreenWidth-w).Render(leftSection) +
		m.styles.account.Width(w).Align(lipgloss.Right).Render(rightSection)

	return s
}

func (m *Model) SetHeight(h int) {
	m.height = h
}

func (m *Model) Height() int {
	return m.height
}

func (m *Model) SetError(err error) {
	m.error = err
}
