package util

type Color struct {
	White  string
	Red    string
	Yellow string
	Green  string
	Bg     string
	Gray   string
}

func NewColors() *Color {
	//catpuccin mocha
	return &Color{
		White:  "#f5e0dc",
		Red:    "#f38ba8",
		Green:  "#40a02b",
		Yellow: "#f9e2af",
		Bg:     "#1e1e2e",
		Gray:   "#cdd6f4",
	}
}

