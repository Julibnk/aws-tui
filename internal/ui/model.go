package ui

import (
	"log/slog"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/julibnk/aws-tui/internal/aws"
	"github.com/julibnk/aws-tui/internal/context"
	"github.com/julibnk/aws-tui/internal/ui/cloudwatchpage"
	"github.com/julibnk/aws-tui/internal/ui/common"
	"github.com/julibnk/aws-tui/internal/ui/ec2page"
	"github.com/julibnk/aws-tui/internal/ui/layout/footer"
	"github.com/julibnk/aws-tui/internal/ui/layout/header"
	"github.com/julibnk/aws-tui/internal/ui/layout/loader"
	"github.com/julibnk/aws-tui/internal/ui/rdspage"
	"github.com/julibnk/aws-tui/internal/ui/s3page"
	"github.com/julibnk/aws-tui/internal/ui/servicelist"
)

type Model struct {
	ctx *context.Context

	profile string

	//Layout
	loader      loader.Model
	header      header.Model
	footer      footer.Model
	serviceList servicelist.Model

	//Pages
	visiblePage    *common.ServicePage
	cloudwatchpage cloudwatchpage.Model
	s3page         s3page.Model
	rdspage        rdspage.Model
	ec2page        ec2page.Model

	error error
	quit  bool
}

func NewModel(profile string, region string) Model {
	ctx := context.NewContext(profile, region)
	return Model{
		ctx:            ctx,
		error:          nil,
		quit:           false,
		serviceList:    servicelist.New(ctx),
		loader:         loader.New(ctx),
		header:         header.New(ctx),
		footer:         footer.New(ctx),
		cloudwatchpage: cloudwatchpage.New(ctx),
		s3page:         s3page.New(ctx),
		rdspage:        rdspage.New(ctx),
		ec2page:        ec2page.New(ctx),
		visiblePage:    nil,

		profile: profile,
	}
}

func (m Model) Init() tea.Cmd {

	// slog.Debug("Init")
	// return m.loader.spinner.Tick
	return aws.Sso(m.profile)

}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmds []tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.KeyPressMsg:

		//Default behaviour with any key pressed
		m.error = nil
		m.footer.SetError(nil)

		switch msg.String() {

		case "ctrl+c":
			return m, tea.Quit
		case "ctrl+f":
			m.serviceList.SetVisible(!m.serviceList.Visible())
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.onWindowSizeChanged(msg)

	case aws.AwsError:
		//TODO: error is duplicated in footer and model
		slog.Error(msg.Error())
		m.footer.SetError(msg)
		m.error = msg.Unwrap()

	case error:
		m.error = msg

	case servicelist.ChangePageMsg:
		m.visiblePage = msg.PageId

	default:

	}

	if m.serviceList.Visible() {
		m.serviceList, cmd = m.serviceList.Update(msg)
		cmds = append(cmds, cmd)
	}

	m, cmd = updatePages(m, msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)

}

func (m Model) View() tea.View {

	s := strings.Builder{}
	var v tea.View

	v.AltScreen = true
	v.ReportFocus = true

	s.WriteString(m.header.View())
	s.WriteString("\n")

	s.WriteString(renderPages(m))
	s.WriteString("\n")
	s.WriteString(m.footer.View())

	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(s.String()),
	}

	if m.serviceList.Visible() {
		str := m.serviceList.View()
		y := m.ctx.ScreenHeight/2 - lipgloss.Height(str)/2
		x := m.ctx.ScreenWidth/2 - lipgloss.Width(str)/2
		layers = append(layers, lipgloss.NewLayer(str).X(x).Y(y))
	}

	// y := m.ctx.ScreenHeight - common.FooterHeight - m.issueSidebar.InputBoxLineFromButton() - common.InputBoxHeight - 4

	comp := lipgloss.NewCompositor(layers...)
	v.SetContent(comp.Render())
	// s.WriteString()
	// s.WriteString("\n")
	// v.SetContent(s.String())
	// if m.error != nil {
	// 	content = append(content, fmt.Sprintf("Error %e", m.error))
	// }

	// m.loader.Vie
	// if m.loader.Loading() {
	// content = append(content, fmt.Sprintf("%s loading", m.loader.View()))
	// }

	// content = append(content, m.list.View())

	// v.Content = lipgloss.JoinHorizontal(lipgloss.Top, content...)

	return v

}

func updatePages(m Model, msg tea.Msg) (Model, tea.Cmd) {

	var cmd tea.Cmd

	switch m.visiblePage {
	case common.CloudwatchPage:
		m.cloudwatchpage, cmd = m.cloudwatchpage.Update(msg)
		return m, cmd

	case common.S3Page:
		m.s3page, cmd = m.s3page.Update(msg)
		return m, cmd

	default:
		return m, nil
	}

}

func renderPages(m Model) string {

	switch m.visiblePage {
	case nil:
		return lipgloss.Place(m.ctx.ScreenWidth,
			m.ctx.ScreenHeight-2,
			lipgloss.Center,
			lipgloss.Center,
			"No service selected <ctrl-f> for search")
	case common.CloudwatchPage:
		return m.cloudwatchpage.View()
	case common.S3Page:
		return m.s3page.View()
	case common.EC2Page:
		return m.ec2page.View()
	case common.RdsPage:
		return m.rdspage.View()
	default:
		return ""
	}
}

// Sets visible page from OUTSIDE bubbleta. From inside must be done with a Cmd
func (m *Model) SetVisiblePage(vp *common.ServicePage) {
	m.visiblePage = vp
}

func (m *Model) SetShowServiceList(visible bool) {
	m.serviceList.SetVisible(visible)
}

func (m *Model) onWindowSizeChanged(msg tea.WindowSizeMsg) {
	m.ctx.ScreenHeight = msg.Height
	m.ctx.ScreenWidth = msg.Width

}
