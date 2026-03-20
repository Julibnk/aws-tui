package ui

import ()

type App struct {
	//App data model

	//Ui
	*Ui

	//Color
}

func NewApp() *App {

	app := &App{}
	app.InitUi()

	return app
}
