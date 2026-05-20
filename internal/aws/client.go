package aws

import (
	"bytes"
	"encoding/json"
	"os/exec"

	tea "charm.land/bubbletea/v2"
)

// The aws client is coupled with tea Msgs and Cmds in purpouse right now,
// if needed in the future could be splited as an api with custom structs

// Change param to ctx
func DescribeLogGroups(profile string) tea.Cmd {

	return func() tea.Msg {

		var lg LogGroupMsg
		var stdout []byte
		var err error

		cmd := exec.Command(
			"aws",
			"logs",
			"describe-log-groups",
			"--query", "logGroups[*]",
			"--profile", profile,
		)
		// var outbuf, errbuf strings.Builder // or bytes.Buffer
		// cmd.Stdout = &outbuf
		// cmd.Stderr = &errbuf
		if stdout, err = cmd.CombinedOutput(); err != nil {
			return NewAwsError("Cloudwatch", "DescribeLogGroups", err)
		}

		if err = json.Unmarshal(stdout, &lg); err != nil {
			return NewAwsError("Cloudwatch", "Unmarshal:DescribeLogGroups", err)
		}

		return lg
	}
}

func Ec2DescribeInstances(profile string) tea.Cmd {

	return func() tea.Msg {
		//TODO: Add query
		aws := exec.Command(
			"aws",
			"ec2",
			"describe-instances",
			"--profile", profile,
		)
		jq := exec.Command("jq", "-r", ".Reservations | [.[] | .Instances[]]")

		var out bytes.Buffer
		pipe, _ := aws.StdoutPipe()
		jq.Stdin = pipe
		jq.Stdout = &out

		// Start both
		var err error
		if err = jq.Start(); err != nil {
			return NewAwsError("EC2", "Start:DescribeInstances", err)
		}

		if err = aws.Run(); err != nil {
			return NewAwsError("EC2", "Run:DescribeInstances", err)
		}

		if err = jq.Wait(); err != nil {
			return NewAwsError("EC2", "Wait:DescribeInstances", err)
		}

		var data []EC2
		if err = json.Unmarshal(out.Bytes(), &data); err != nil {
			return NewAwsError("EC2", "Unmarshal:DescribeInstances", err)
		}

		return data
	}
}

// AwsSso veryfies if there is a valid sso session, if not it will try to
// create it
func Sso(profile string) tea.Cmd {

	return func() tea.Msg {
		var err error

		// First we check if there is a valid token
		if _, err = exec.Command(
			"aws",
			"sts",
			"get-caller-identity",
			"--profile", profile,
		).CombinedOutput(); err == nil {
			//Already logged in
			return nil
		}

		cmd := exec.Command(
			"aws",
			"sso",
			"login",
			"--profile", profile,
		)

		if err = cmd.Start(); err != nil {
			return NewAwsError("SSO", "Start:sso", err)
		}

		if err := cmd.Wait(); err != nil {
			return NewAwsError("SSO", "Wait:sso", err)
		}

		return nil
	}
}

func DescribeLogStreams(profile string, logGroup string) tea.Cmd {
	return func() tea.Msg {

		var logStreams []LogStream
		var stdout []byte
		var err error

		cmd := exec.Command(
			"aws",
			"logs",
			"describe-log-streams",
			"--log-group-name", logGroup,
			"--profile", profile,
			"--query", "logStreams[*]",
			"--order-by", "LastEventTime",
			"--max-items", "20",
			"--descending",
		)

		if stdout, err = cmd.CombinedOutput(); err != nil {
			return NewAwsError("Cloudwatch", "DescribeLogStreams:Command", err)
		}

		if err = json.Unmarshal(stdout, &logStreams); err != nil {
			return NewAwsError("Cloudwatch", "DescribeLogStreams:Unmarshal", err)
		}
		return logStreams

	}
}

//Deprecated
// func  GetProfiles() (*[]Profile, error) {
//
// 	var stdout []byte
// 	var err error
//
// 	cmd := exec.Command(
// 		"aws",
// 		"configure",
// 		"list-profiles",
// 	)
// 	if stdout, err = cmd.CombinedOutput(); err != nil {
// 		slog.Error(err.Error())
// 		return nil, errors.New("Couldn't retrieve aws profiles")
// 	}
//
// 	for _, name := range strings.Split(string(stdout), "\n") {
// 		if name == "" {
// 			continue
// 		}
// 		prof := Profile{
// 			Name: name,
// 		}
// 		c.model.Profiles = append(c.model.Profiles, prof)
// 	}
//
// 	return &c.model.Profiles, nil
// }

type EC2 struct {
	Name       string `json:"Name"`
	InstanceId string `json:"InstanceId"`
	State      struct {
		Code int    `json:"Code"`
		Name string `json:"Name"`
	} `json:"State"`
	Tags []struct {
		Key   string `json:"Key"`
		Value string `json:"Value"`
	} `json:"Tags"`
	InstanceType string `json:"InstanceType"`
	PublicIp     string `json:"PublicIp"`
}

type LogGroup struct {
	LogGroupName  string `json:"logGroupName"`
	CreationTime  int64  `json:"creationTime"`
	LogGroupClass string `json:"LogGroupClass"`
	Arn           string `json:"logGroupArn"`
	LogStreams    []LogStream
}

func (lg LogGroup) FilterValue() string { return string(lg.LogGroupName) }

type LogGroupMsg []LogGroup

type LogStream struct {
	LogStreamName       string `json:"logStreamName"`
	CreationTime        int64  `json:"creationTime"`
	FirstEventTimestamp int64  `json:"firstEventTimestamp"`
	FastEventTimestamp  int64  `json:"lastEventTimestamp"`
}
