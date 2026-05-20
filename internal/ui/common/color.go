package common

import (
	"charm.land/lipgloss/v2"
	c "image/color"
)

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

type Color struct {
	White       c.Color
	Background  c.Color
	Foreground  c.Color
	Background2 c.Color
	Foreground2 c.Color

	Color0 c.Color //Main
	Color1 c.Color //Secondary
	Color2 c.Color //Terciary
	Color3 c.Color //Focus
	Color4 c.Color //Accent 1
	Color5 c.Color //Accent 2
	Color6 c.Color //Accent 3
	Color7 c.Color //Accent 4

	Succ  c.Color
	Info  c.Color
	Warn  c.Color
	Error c.Color
}

type Theme struct {
	PrimaryTextColor   lipgloss.Style
	SecondaryTextColor lipgloss.Style
	TertiaryTextColor  lipgloss.Style

	BorderColor lipgloss.Style
	TitleColor  lipgloss.Style

	ContrastColor lipgloss.Style
	// moreContrastBackgroundColor lipgloss.Style
	//
	// inverseTextColor           lipgloss.Style
	// contrastSecondaryTextColor lipgloss.Style
}

func NewColors() Color {

	return Color{
		White: lipgloss.Color("#f9f9f9"),

		Background: lipgloss.Color("#090E13"),
		Foreground: lipgloss.Color("#C5C9C7"),

		Background2: lipgloss.Color("#22262D"),
		Foreground2: lipgloss.Color("#A4A7A4"),

		Color0: lipgloss.Color("#8ea4a2"), //main
		Color1: lipgloss.Color("#8992a7"), //Secondary
		Color2: lipgloss.Color("#8ba4b0"), //Tertary
		Color3: lipgloss.Color("#8a9a7b"), //Focus (border)

		Color4: lipgloss.Color("#a292a3"), //Accent 1
		Color5: lipgloss.Color("#c4746e"), //Accent 2
		Color6: lipgloss.Color("#b6927b"), //Accent 3
		Color7: lipgloss.Color("#c4b28a"), //Accent 4

		Succ:  lipgloss.Color("#7F9F6E"),
		Info:  lipgloss.Color("#658594"),
		Warn:  lipgloss.Color("#DCA561"),
		Error: lipgloss.Color("#C34043"),
	}
}

func NewTheme() Theme {
	colors := NewColors()
	return Theme{
		PrimaryTextColor:   lipgloss.NewStyle().Foreground(colors.Foreground),
		SecondaryTextColor: lipgloss.NewStyle().Foreground(colors.Color2),
		ContrastColor:      lipgloss.NewStyle().Background(colors.Color0).Background(colors.Background2),
		BorderColor:        lipgloss.NewStyle().Foreground(colors.Color1),
		TertiaryTextColor:  lipgloss.NewStyle().Foreground(colors.Error),

		// Button Text when activated, bg its primary text color
		// c.InverseTextColor = c.Background2           // Text on primary-colored backgrounds.
		// c.ContrastSecondaryTextColor = c.Background2 // Secondary text on ContrastBackgroundColor-colored backgrounds.
	}

}
