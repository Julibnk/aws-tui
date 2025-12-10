package api

import (
	"bytes"
	"os/exec"
	"slices"
	"strings"

	"github.com/sirupsen/logrus"
)

type Model struct {
	Profile   string
	Profiles  []string
	LogGroups []string
	LogGroup  string
	Ec2       []EC2
}

type EC2 struct {
	name         string
	instanceId   string
	state        string
	instanceType string
	publicIp     string
}

func (m *Model) SelectProfile(i int) {
	m.Profile = m.Profiles[i]
}

func (m *Model) UpdateProfiles() {

	output, err := exec.Command("aws", "configure", "list-profiles").CombinedOutput()
	if err != nil {
		panic(err)
	}

	m.Profiles = strings.Split(string(output), "\n")
	m.Profiles = slices.Delete(m.Profiles, len(m.Profiles)-1, len(m.Profiles))

	// for i := 0; i < len(l.profiles); i++ {
	// 	l.AddItem(l.profiles[i], "", rune(0), nil)
	// }
}

func (m *Model) SearchLogGroups() {

	logrus.Debug("Profile ", m.Profile)
	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	awsCmd := exec.Command("aws", "logs", "describe-log-groups", "--profile", m.Profile)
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

	//TODO: Handle error
	logrus.Debug(out.String())
	// fmt.Println(out.String()) // → hello

	m.LogGroups = strings.Split(out.String(), "\n")
	// for i := 0; i < len(m.logGroups); i++ {
	// 	pg.AddItem(pg.logGroups[i], "", rune(0), nil)
	// }

}

func (m *Model) SearchInstanceList() {

	// reservations.instances.state.code
	// reservations.instances.state.instanceId
	// reservations.instances.state.instanceId

	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	awsCmd := exec.Command("aws", "ec2", "describe-instances", "--profile", m.Profile)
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

	// fmt.Println(out.String()) // → hello

	m.LogGroups = strings.Split(out.String(), "\n")
	// for i := 0; i < len(m.logGroups); i++ {
	// 	pg.AddItem(pg.logGroups[i], "", rune(0), nil)
	// }

}
