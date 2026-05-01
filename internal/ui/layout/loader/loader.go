package loader

import (
	"charm.land/bubbles/v2/spinner"
	"github.com/julibnk/aws-tui/internal/context"
)

type Model struct {
	ctx *context.Context

	spinner spinner.Model
	loading bool
}

func New(ctx *context.Context) Model {

	return Model{
		ctx:     ctx,
		spinner: spinner.New(),
		loading: false,
	}
}

func (m *Model) SetLoading(l bool) {
	m.loading = l
}

func (m Model) Loading() bool {
	return m.loading
}
