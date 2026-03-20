package ui

import "github.com/rivo/tview"

type DebugPage struct {
	*tview.TextView
	pages *tview.Pages
}

func NewDebugPage(p *tview.Pages) *DebugPage {
	return &DebugPage{
		TextView: tview.NewTextView(),
		pages:    p,
	}
}

func (p *DebugPage) Show() {
	p.pages.SwitchToPage(string(kindDebug))
}
