package util

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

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

	PrimitiveBackgroundColor    tcell.Color
	ContrastBackgroundColor     tcell.Color
	MoreContrastBackgroundColor tcell.Color
	BorderColor                 tcell.Color
	TitleColor                  tcell.Color
	GraphicsColor               tcell.Color
	PrimaryTextColor            tcell.Color
	SecondaryTextColor          tcell.Color
	TertiaryTextColor           tcell.Color
	InverseTextColor            tcell.Color
	ContrastSecondaryTextColor  tcell.Color

	Info  tcell.Color
	Warn  tcell.Color
	Error tcell.Color
}

func NewColors() Color {
	c := Color{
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

		Info:  tcell.GetColor("#8a9a7b"),
		Warn:  tcell.GetColor("#c4b28a"),
		Error: tcell.GetColor("#c4746e"),
	}

	c.PrimitiveBackgroundColor = c.Background
	c.ContrastBackgroundColor = c.Color5
	c.MoreContrastBackgroundColor = c.Color5
	c.BorderColor = c.White
	c.TitleColor = c.White
	c.GraphicsColor = c.Color2
	c.PrimaryTextColor = c.Foreground
	c.SecondaryTextColor = c.Color2
	c.TertiaryTextColor = c.Color3
	c.InverseTextColor = c.Color0
	c.ContrastSecondaryTextColor = c.Color0

	return c

}

func InitTheme() {
	c := NewColors()
	theme := tview.Theme{
		PrimitiveBackgroundColor:    c.PrimitiveBackgroundColor,
		ContrastBackgroundColor:     c.Color6,
		MoreContrastBackgroundColor: c.MoreContrastBackgroundColor,
		BorderColor:                 c.BorderColor,
		TitleColor:                  c.TitleColor,
		GraphicsColor:               c.GraphicsColor,
		PrimaryTextColor:            c.PrimaryTextColor,
		SecondaryTextColor:          c.SecondaryTextColor,
		TertiaryTextColor:           c.TertiaryTextColor,
		InverseTextColor:            c.InverseTextColor,
		ContrastSecondaryTextColor:  c.ContrastSecondaryTextColor,
	}
	tview.Styles = theme

}
