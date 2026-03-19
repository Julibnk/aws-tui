package main

import (
	"log/slog"

	"github.com/julibnk/aws-tui/logger"
	"github.com/julibnk/aws-tui/ui"
)

func main() {
	logger.Init()
	logger.SetFile("./tmp/log.log")
	logger.SetLevel(slog.LevelDebug)

	app := ui.NewApp()
	app.Ui.ProfileModal.Show()

	if err := app.Ui.Application.SetRoot(app.Ui.Grid, true).EnableMouse(true).SetFocus(app.Ui.Grid).Run(); err != nil {
		panic(err)
	}
}
