package ui

import (
	"github.com/julibnk/aws-tui/api"
	"github.com/rivo/tview"
)

type EC2Page struct {
	*tview.Grid
	list      *tview.List
	model     *api.Model
	pages     *tview.Pages
	table     *tview.Table
	instances []string
}

func (p *EC2Page) Show() {
	p.pages.SwitchToPage(string(kindEC2))
	p.ShowInstances()
}

func NewEc2Page(m *api.Model, p *tview.Pages, n *NavBar) *EC2Page {
	t := tview.NewTable()

	return &EC2Page{
		model: m,
		pages: p,
		table: t,
		Grid: tview.NewGrid().SetRows(1, 0).SetColumns(0).SetBorders(false).
			AddItem(n, 0, 0, 1, 1, 0, 0, true).
			AddItem(t, 1, 1, 1, 1, 0, 0, true),
	}
}

func (p *EC2Page) ShowInstances() {
	p.model.SearchInstanceList()
	row, col := len(p.model.Ec2Instances), 1
	for r := 0; r > row; r++ {

		ec2 := p.model.Ec2Instances[r]
		p.table.SetCellSimple(r, col, ec2.Name)
	}

}
