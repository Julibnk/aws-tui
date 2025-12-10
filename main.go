package main

import (
	"github.com/julibnk/aws-tui/ui"
)

func main() {
	initLogging()

	app := ui.NewApp()

	app.Model.UpdateProfiles()
	ui := ui.NewUi(app)

	if err := ui.Application.SetRoot(ui.Pages, true).EnableMouse(true).SetFocus(ui.Pages).Run(); err != nil {
		panic(err)
	}
}
