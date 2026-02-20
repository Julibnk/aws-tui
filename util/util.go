package util

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Apply j and k movements to a list
func WithListInputCapture(list *tview.List) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'j' {
			c := list.GetItemCount()
			i := list.GetCurrentItem()
			if c == i+1 {
				list.SetCurrentItem(0)
			} else {
				list.SetCurrentItem(i + 1)
			}
			return nil
		}

		if event.Rune() == 'k' {
			i := list.GetCurrentItem()
			list.SetCurrentItem(i - 1)
			return nil
		}
		return event

	}
}
