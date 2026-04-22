package components

import (
	"github.com/gdamore/tcell/v2"
	"github.com/julibnk/aws-tui/util"
	"github.com/rivo/tview"
)

func NewModal(p tview.Primitive, width, height int, closeFn func()) tview.Primitive {
	m := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)

	// handle ESC key close modal
	m.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyESC:
			closeFn()
		case tcell.KeyCtrlZ:
			closeFn()
		}
		return event
	})
	return m
}

func NewSearchInput(onChange func(str string), onInputCapture func(event *tcell.EventKey) *tcell.EventKey) *tview.InputField {

	c := util.NewColors()

	input := tview.NewInputField().
		SetLabel("Search ").
		SetFieldTextColor(c.Background).
		SetChangedFunc(onChange).SetFieldWidth(30)

	if onInputCapture != nil {
		input.SetInputCapture(onInputCapture)
	}
	return input
}
