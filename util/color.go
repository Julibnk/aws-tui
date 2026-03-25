package util

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Color struct {
	White      tcell.Color
	Background tcell.Color
	Foreground tcell.Color

	Background2 tcell.Color
	Foreground2 tcell.Color

	Color0 tcell.Color //Main
	Color1 tcell.Color //Secondary
	Color2 tcell.Color //Terciary
	Color3 tcell.Color //Focus

	Color4 tcell.Color //Accent 1
	Color5 tcell.Color //Accent 2
	Color6 tcell.Color //Accent 3
	Color7 tcell.Color //Accent 4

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

	Succ  tcell.Color
	Info  tcell.Color
	Warn  tcell.Color
	Error tcell.Color
}

//Kanso-zen colors for reference
// string = green3Saturated = "#8a9a7b",
// variable = white
// number = pinkSaturated = "#a292a3",
// constant = foreground == "saturated" and palette.orangeSaturated or palette.orange, orangeSaturated = "#b6927b",
// identifier = foreground == "saturated" and palette.violet2Saturated or palette.violet2,#8992a7
// parameter = palette.gray3, "#909398",
// fun = blue3Saturated = "#8ba4b0",
// statement = foreground == "saturated" and palette.violet2Saturated or palette.violet2,#8992a7
// keyword = foreground == "saturated" and palette.violet2Saturated or palette.violet2,#8992a7
// operator = palette.gray3,"#909398"
// preproc = palette.gray3,"#909398"
//  // type = palette.auqua #8ea4a2

// regex = foreground == "saturated" and palette.red3Saturated or palette.red3,#c4746e
// deprecated = palette.gray #717C7C
// punct = palette.gray3 #909398
// comment = palette.gray4 #75797f
// special1 = palette.yellow3Saturated #c4b28a
// special2 = palette.violet2Saturated #8992a7
// special3 = palette.violet2Saturated #8992a7

// zenBg0 = "#090E13",
// zenBg1 = "#1C1E25",
// zenBg2 = "#22262D",
// zenBg3 = "#393B44",
//
// -- Fg and Comments
// fg = "#C5C9C7",
// fg2 = "#f2f1ef",
// gray = "#717C7C",
// gray2 = "#A4A7A4",
// gray3 = "#909398",
// gray4 = "#75797f",
// gray5 = "#5C6066",

func NewColors() Color {
	c := Color{
		White: tcell.GetColor("#f9f9f9"),

		Background: tcell.GetColor("#090E13"),
		Foreground: tcell.GetColor("#C5C9C7"),

		Background2: tcell.GetColor("#22262D"),
		Foreground2: tcell.GetColor("#A4A7A4"),

		Color0: tcell.GetColor("#8ea4a2"), //main
		Color1: tcell.GetColor("#8992a7"), //Secondary
		Color2: tcell.GetColor("#8ba4b0"), //Tertary
		Color3: tcell.GetColor("#8a9a7b"), //Focus (border)

		Color4: tcell.GetColor("#a292a3"), //Accent 1
		Color5: tcell.GetColor("#c4746e"), //Accent 2
		Color6: tcell.GetColor("#b6927b"), //Accent 3
		Color7: tcell.GetColor("#c4b28a"), //Accent 4

		Succ:  tcell.GetColor("#7F9F6E"),
		Info:  tcell.GetColor("#658594"),
		Warn:  tcell.GetColor("#DCA561"),
		Error: tcell.GetColor("#C34043"),
	}

	// Tview theme
	c.PrimitiveBackgroundColor = c.Background // Main background color for primitives.
	c.ContrastBackgroundColor = c.Color0      // Background color for contrasting elements.
	c.PrimaryTextColor = c.Foreground         // Primary text.

	// Autocomplete y dropdown Background color for even more contrasting elements.
	c.MoreContrastBackgroundColor = c.Color5
	c.BorderColor = c.Color1   // Box borders.
	c.TitleColor = c.Color1    // Box titles.
	c.GraphicsColor = c.Color1 // Graphics. // Border grid

	// Secondary text (e.g. labels).
	c.SecondaryTextColor = c.Color2

	// Textarea placeholder and list subtitle
	c.TertiaryTextColor = c.Error // Tertiary text (e.g. subtitles, notes).

	// Button Text when activated, bg its primary text color
	c.InverseTextColor = c.Background2           // Text on primary-colored backgrounds.
	c.ContrastSecondaryTextColor = c.Background2 // Secondary text on ContrastBackgroundColor-colored backgrounds.

	return c

}

func InitTheme() {
	c := NewColors()
	theme := tview.Theme{
		PrimitiveBackgroundColor:    c.PrimitiveBackgroundColor,
		ContrastBackgroundColor:     c.ContrastBackgroundColor,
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
