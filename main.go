package main

import (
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
	app    *tview.Application
	pView  *ProfilesView
	lgView *LogGroupsView
}

func NewUi() {

	ui := Ui{}
	ui.app = tview.NewApplication()

	ui.pView = NewProfileList(func(profile string) { fmt.Println("selectedProfile", profile) })
	ui.pView.UpdateProfiles()

	// box := tview.NewBox().SetBorder(true).SetTitle("Hello, world!")
	// list := pList.GetList()
	ui.pView.AddItem("Quit", "Exit app", 'q', func() { ui.app.Stop() })
	frame := tview.NewFrame(ui.pView)
	// frame.SetBorder(true)
	frame.SetTitle("Profiles")

	if err := ui.app.SetRoot(frame, true).Run(); err != nil {
		panic(err)
	}
}

type LogGroupsView struct {
	*tview.List
	logGroup  string
	logGroups []string
}

type ProfilesView struct {
	*tview.List
	profile       string
	profiles      []string
	SelectProfile func(profile string)
}

func NewProfileList(selectProfileHandler func(profile string)) *ProfilesView {

	pList := ProfilesView{}
	pList.List = tview.NewList().ShowSecondaryText(false)
	pList.SelectProfile = selectProfileHandler
	pList.SetBorder(false)
	pList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'j' {
			c := pList.GetItemCount()
			i := pList.GetCurrentItem()
			if c == i+1 {
				pList.SetCurrentItem(0)
			} else {
				pList.SetCurrentItem(i + 1)
			}
			return nil
		}

		if event.Rune() == 'k' {
			i := pList.GetCurrentItem()
			pList.SetCurrentItem(i - 1)
			return nil
		}
		return event

	})

	pList.SetSelectedFunc(
		func(i int, s1, s2 string, r rune) {
			pList.profile = s1
			fmt.Println("string", s1)

			pList.SelectProfile(s1)

			// // aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
			// awsCmd := exec.Command("aws", "logs", "describe-log-groups", "--profile", pList.profile)
			// jqCmd := exec.Command("jq", "-r", ".[] | map(.logGroupName) | .[]")
			// // jqCmd := exec.Command("jq")
			//
			// var out bytes.Buffer
			// pipe, _ := awsCmd.StdoutPipe()
			// jqCmd.Stdin = pipe
			// jqCmd.Stdout = &out
			//
			// // Start both
			// _ = jqCmd.Start()
			// _ = awsCmd.Run()
			// _ = jqCmd.Wait()
			//
			// fmt.Println(out.String()) // → hello
			//
			// pList.logGroups = strings.Split(out.String(), "\n")
			// for i := 0; i < len(pList.logGroups); i++ {
			// 	fmt.Println(pList.logGroups[i])
			// }
		})

	return &pList
}

func (l *ProfilesView) UpdateProfiles() {

	output, err := exec.Command("aws", "configure", "list-profiles").CombinedOutput()
	if err != nil {
		panic(err)
	}

	l.profiles = strings.Split(string(output), "\n")
	l.profiles = slices.Delete(l.profiles, len(l.profiles)-1, len(l.profiles))

	for i := 0; i < len(l.profiles); i++ {
		p := l.profiles[i]
		// r := rune('a' + i)
		l.AddItem(p, "", rune(0), nil)
	}
}
