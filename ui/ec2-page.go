package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/api"
	"github.com/julibnk/aws-tui/util"

	// "github.com/julibnk/aws-tui/logger"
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

func NewEc2Page(model *api.Model, pages *tview.Pages) *EC2Page {
	table := tview.NewTable().SetFixed(1, 1)

	return &EC2Page{
		model: model,
		pages: pages,
		table: table,
		Grid: tview.NewGrid().SetRows(0, 3).SetColumns(0).SetBorders(true).
			AddItem(table, 0, 0, 1, 3, 0, 0, false).
			AddItem(tview.NewTextView().SetText("testt"), 1, 0, 1, 3, 0, 0, false),
	}
}

func (p *EC2Page) Show() {
	p.pages.SwitchToPage(string(kindEC2))
	p.ShowInstances()
}

func (p *EC2Page) ShowInstances() {
	HEADERS := []string{
		"InstanceId",
		"Name",
		"InstanceType",
		"State",
	}
	p.model.SearchInstanceList()
	// row, col := len(p.model.Ec2Instances), 1

	// a := map[string]any{
	// 	"yeee": p.model.Ec2Instances,
	// }
	// logger.Debug("instances", a)

	c := util.NewColors()
	thStyle := tcell.Style{}.Foreground(c.Color5)
	statStyle := tcell.Style{}.Foreground(c.Color2)

	for i, ec2 := range p.model.Ec2Instances {
		if i == 0 {
			for headerIdx, HEADER := range HEADERS {
				p.table.SetCell(0, headerIdx,
					&tview.TableCell{
						Text:  HEADER,
						Style: thStyle})
			}
			// p.table.SetCell(0, 1, &tview.TableCell{
			// 	Text: "InstanceId", Style: thStyle})
			// p.table.SetCell(0, 0, &tview.TableCell{
			// 	Text: "InstanceId", Style: thStyle})
			// p.table.SetCell(0, 0, &tview.TableCell{
			// 	Text: "InstanceId", Style: thStyle})
			// p.table.SetCell(0, 0, &tview.TableCell{
			// 	Text: "InstanceId", Style: thStyle})
		}

		row := i + 1

		//Instance id
		p.table.SetCell(row, 0,
			&tview.TableCell{
				Text: ec2.InstanceId,
			})

		//Instance type
		p.table.SetCell(row, 2,
			&tview.TableCell{
				Text: ec2.InstanceType,
			})

		//State
		p.table.SetCell(row, 4,
			&tview.TableCell{
				Text:  ec2.State.Name,
				Style: statStyle,
			})

		for _, tag := range ec2.Tags {
			switch tag.Key {

			case "Name":

				//Instance type
				p.table.SetCell(row, 1,
					&tview.TableCell{
						Text: tag.Value,
					})
			}

		}

	}
}
