package main

import (
	"github.com/julibnk/aws-tui/ui"
)

func main() {
	initLogging()

	app := ui.NewApp()
	app.Ui.ProfileModal.Show()

	if err := app.Ui.Application.SetRoot(app.Ui.Pages, true).EnableMouse(true).SetFocus(app.Ui.Pages).Run(); err != nil {
		panic(err)
	}
}
