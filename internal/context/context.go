package context

import (
	"github.com/julibnk/aws-tui/internal/ui/common"
)

type Context struct {
	Profile string
	Region  string

	ScreenWidth  int
	ScreenHeight int
	Theme        common.Theme
	Colors       common.Color
}

func NewContext(profile string, region string) *Context {

	return &Context{
		Profile: profile,
		Region:  region,
		Theme:   common.NewTheme(),
		Colors:  common.NewColors(),
	}
}
