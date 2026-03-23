# TODO

- change to aws sdk
- improve logs
  - not json use Texthandler like in go by example
- footer
  - implement loader
  - implement messages
- Reducir dependencias
  - ver el treeview de presentation y la fucion next slide. Variable en paquete
  -

### EC2

- show table
- configure fields
- actions
  - stop
  - start
- ssh

### Cloudwatch

- FullScreen content
-

- Logs
  - show last logs
  - tree for log groups y logs
  - tail - check demos
  - search logs
  - dump to file

# MISC

## Refereces

> - ./references/tview/demos
> - ./references/lazysql/

## Roadmap

-config file
-theming
-graphics

- [ ] Logs
  - [ ] tail
  - [ ] search logs
  - [ ] color
- [ ] https://github.com/rivo/tview/issues/662

- theme

```go

type Theme struct {
	PrimitiveBackgroundColor    tcell.Color // Main background color for primitives.
	ContrastBackgroundColor     tcell.Color // Background color for contrasting elements.
	MoreContrastBackgroundColor tcell.Color // Background color for even more contrasting elements.
	BorderColor                 tcell.Color // Box borders.
	TitleColor                  tcell.Color // Box titles.
	GraphicsColor               tcell.Color // Graphics.
	PrimaryTextColor            tcell.Color // Primary text.
	SecondaryTextColor          tcell.Color // Secondary text (e.g. labels).
	TertiaryTextColor           tcell.Color // Tertiary text (e.g. subtitles, notes).
	InverseTextColor            tcell.Color // Text on primary-colored backgrounds.
	ContrastSecondaryTextColor  tcell.Color // Secondary text on ContrastBackgroundColor-colored backgrounds.
}

```

```go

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
```
