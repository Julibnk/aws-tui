package main

import (
	"log/slog"

	"github.com/julibnk/aws-tui/logger"
	"github.com/julibnk/aws-tui/ui"
)

func main() {
	logger.Init("./tmp/log.log", slog.LevelDebug)

	app := ui.NewApp()
	app.ProfileModal.Show()

	if err := app.Application.SetRoot(app.Grid, true).EnableMouse(true).SetFocus(app.Grid).Run(); err != nil {
		panic(err)
	}
}
