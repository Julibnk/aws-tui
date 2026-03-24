package main

import (
	"log/slog"

	"github.com/julibnk/aws-tui/logger"
	"github.com/julibnk/aws-tui/ui"
)

func main() {
	if err := logger.Init("./tmp/log.log", slog.LevelDebug); err != nil {
		panic(err)
	}

	app := ui.NewApp()
	app.ProfileModal.Show()

	if err := app.Application.SetRoot(app.Grid, true).EnableMouse(true).SetFocus(app.Grid).Run(); err != nil {
		panic(err)
	}
}
