package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func main() {
	app := tview.NewApplication()

	output, err := exec.Command("aws", "configure", "list-profiles").CombinedOutput()
	if err != nil {
		panic(err)
	}

	list := tview.NewList().ShowSecondaryText(false)
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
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
		// if event.Rune() == ' ' {
		// 	f := list.GetItemSelectedFunc(list.GetCurrentItem())
		// 	f()
		// 	return nil
		// }
		return event

	})

	list.SetBorder(false)

	profiles := strings.Split(string(output), "\n")
	profiles = slices.Delete(profiles, len(profiles)-1, len(profiles))

	for i := 0; i < len(profiles); i++ {
		p := profiles[i]

		list.AddItem(p, "", 'a', nil)
	}

	var e = func(i int, s1, s2 string, r rune) {
		fmt.Println("item", i)
		fmt.Println("string", s1)
	}

	list.SetSelectedFunc(e)

	// box := tview.NewBox().SetBorder(true).SetTitle("Hello, world!")
	list.AddItem("Quit", "Exit app", 'q', func() { app.Stop() })
	frame := tview.NewFrame(list)
	// frame.SetBorder(true)
	frame.SetTitle("Profiles")

	if err := app.SetRoot(frame, true).Run(); err != nil {
		panic(err)
	}
}

type ProfileList struct {
	profile  string
	profiles []string
	list     *tview.List
}
