package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func main() {
	NewUi()
}

type Ui struct {
	App          *tview.Application
	Grid         *tview.Grid
	ProfileView  *ProfileView
	LogGroupView *LogGroupView
}

type LogGroupView struct {
	*tview.List
	logGroup  string
	logGroups []string
}

type ProfileView struct {
	*tview.List
	profile       string
	profiles      []string
	SelectProfile func(profile string)
}

func NewUi() {

	ui := Ui{}
	ui.App = tview.NewApplication()

	ui.LogGroupView = NewLoggroupView()
	ui.ProfileView = NewProfileList(func(profile string) {
		ui.LogGroupView.SearchLogGroups(profile)
		ui.App.SetFocus(ui.LogGroupView)
		fmt.Println("selectedProfile", profile)
	})

	ui.ProfileView.UpdateProfiles()
	ui.ProfileView.AddItem("Quit", "Exit app", rune(0), func() { ui.App.Stop() })

	ui.Grid = tview.NewGrid().SetRows(40, 0).SetColumns(25, 0).SetBorders(true)
	ui.Grid.AddItem(ui.ProfileView, 0, 0, 1, 1, 0, 0, true)
	ui.Grid.AddItem(ui.LogGroupView, 0, 1, 1, 1, 0, 0, false)

	if err := ui.App.SetRoot(ui.Grid, true).SetFocus(ui.Grid).Run(); err != nil {
		panic(err)
	}
}

func NewProfileList(selectProfileHandler func(profile string)) *ProfileView {

	pList := ProfileView{}
	pList.List = tview.NewList().ShowSecondaryText(false)
	pList.SelectProfile = selectProfileHandler
	pList.SetBorder(false)
	pList.SetInputCapture(WithListInputCapture(pList.List))
	pList.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			pList.profile = s1

			pList.SelectProfile(s1)

		})

	return &pList
}

func WithListInputCapture(list *tview.List) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'j' {
			c := list.GetItemCount()
			i := list.GetCurrentItem()
			if c == i+1 {
				list.SetCurrentItem(0)
			} else {
				list.SetCurrentItem(i + 1)
			}
			return nil
		}

		if event.Rune() == 'k' {
			i := list.GetCurrentItem()
			list.SetCurrentItem(i - 1)
			return nil
		}
		return event

	}
}

func NewLoggroupView() *LogGroupView {
	lgView := &LogGroupView{}
	lgView.List = tview.NewList().ShowSecondaryText(false)

	lgView.SetInputCapture(WithListInputCapture(lgView.List))

	return lgView
}

func (pg *LogGroupView) SearchLogGroups(profile string) {

	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	awsCmd := exec.Command("aws", "logs", "describe-log-groups", "--profile", profile)
	jqCmd := exec.Command("jq", "-r", ".[] | map(.logGroupName) | .[]")
	// jqCmd := exec.Command("jq")

	var out bytes.Buffer
	pipe, _ := awsCmd.StdoutPipe()
	jqCmd.Stdin = pipe
	jqCmd.Stdout = &out

	// Start both
	_ = jqCmd.Start()
	_ = awsCmd.Run()
	_ = jqCmd.Wait()

	fmt.Println(out.String()) // → hello

	pg.logGroups = strings.Split(out.String(), "\n")
	for i := 0; i < len(pg.logGroups); i++ {
		pg.AddItem(pg.logGroups[i], "", rune(0), nil)
	}

}

func (l *ProfileView) UpdateProfiles() {

	output, err := exec.Command("aws", "configure", "list-profiles").CombinedOutput()
	if err != nil {
		panic(err)
	}

	l.profiles = strings.Split(string(output), "\n")
	l.profiles = slices.Delete(l.profiles, len(l.profiles)-1, len(l.profiles))

	for i := 0; i < len(l.profiles); i++ {
		l.AddItem(l.profiles[i], "", rune(0), nil)
	}
}
