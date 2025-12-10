package ui

import "github.com/julibnk/aws-tui/api"

type App struct {
	//App data model
	*api.Model

	//Ui
	*Ui
}

func NewApp() *App {

	model := &api.Model{}
	ui := &Ui{}

	return &App{
		Model: model,
		Ui:    ui,
	}
}
