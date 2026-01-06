package ui

import (
	"github.com/julibnk/aws-tui/util"
)

type App struct {
	//App data model

	//Ui
	*Ui

	//Color
	Color *util.Color
}

func NewApp() *App {

	app := &App{}
	app.Color = util.NewColors()
	app.InitUi()

	return app
}
