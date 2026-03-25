package main

import (
	"log/slog"

	"github.com/julibnk/aws-tui/logger"
	"github.com/julibnk/aws-tui/ui"
	"github.com/rivo/tview"
)

func main() {

	//Override double box borders on focus
	tview.Borders.HorizontalFocus = tview.BoxDrawingsLightHorizontal
	tview.Borders.VerticalFocus = tview.BoxDrawingsLightVertical
	tview.Borders.TopLeftFocus = tview.BoxDrawingsLightDownAndRight
	tview.Borders.TopRightFocus = tview.BoxDrawingsLightDownAndLeft
	tview.Borders.BottomLeftFocus = tview.BoxDrawingsLightUpAndRight
	tview.Borders.BottomRightFocus = tview.BoxDrawingsLightUpAndLeft

	if err := logger.Init("./tmp/log.log", slog.LevelDebug); err != nil {
		panic(err)
	}

	app := ui.NewApp()
	app.ProfileModal.Show()

	if err := app.Application.SetRoot(app.Grid, true).EnableMouse(true).SetFocus(app.Grid).Run(); err != nil {
		panic(err)
	}
}
