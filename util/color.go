package util

import "github.com/gdamore/tcell/v2"

type Color struct {
	White      tcell.Color
	Background tcell.Color
	Foreground tcell.Color

	Selection_background tcell.Color //Dark gray
	Selection_foreground tcell.Color //Gray

	Color0 tcell.Color //black
	Color1 tcell.Color //red
	Color2 tcell.Color //green
	Color3 tcell.Color //yellow
	Color4 tcell.Color //blue
	Color5 tcell.Color //purple
	Color6 tcell.Color //blue-green
	Color7 tcell.Color //yellow 2
}

func NewColors() *Color {
	return &Color{
		White:                tcell.GetColor("#f9f9f9"),
		Background:           tcell.GetColor("#090E13"),
		Foreground:           tcell.GetColor("#C5C9C7"),
		Selection_background: tcell.GetColor("#393B44"),
		Selection_foreground: tcell.GetColor("#C5C9C7"),
		Color0:               tcell.GetColor("#0d0c0c"),
		Color1:               tcell.GetColor("#c4746e"),
		Color2:               tcell.GetColor("#8a9a7b"),
		Color3:               tcell.GetColor("#c4b28a"),
		Color4:               tcell.GetColor("#8ba4b0"),
		Color5:               tcell.GetColor("#a292a3"),
		Color6:               tcell.GetColor("#8ea4a2"),
		Color7:               tcell.GetColor("#C8C093"),
	}
}
