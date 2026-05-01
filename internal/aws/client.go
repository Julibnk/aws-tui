package aws

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os/exec"

	tea "charm.land/bubbletea/v2"
)

type LogGroup struct {
	LogGroupName  string `json:"logGroupName"`
	CreationTime  int64  `json:"creationTime"`
	LogGroupClass string `json:"LogGroupClass"`
	Arn           string `json:"logGroupArn"`
	expanded      bool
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

type ErrorMsg struct {
	Error   error
	Context map[string]any
}

// func DescribeLogGroups(profile string) ([]LogGroup, error) {
func DescribeLogGroups(profile string) tea.Cmd {

	return func() tea.Msg {
		slog.Debug("DescribeLogGroups")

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
			slog.Error("raw error", "raw", err)
			slog.Error("DescribeLogGroups ", "stderr", err.Error())
			errors.Is
			//TODO: improve msg errors
			return ErrorMsg{
				Error: err,
			}
		}

		if err = json.Unmarshal(stdout, &lg); err != nil {
			slog.Error(err.Error())

			return ErrorMsg{
				Error: err,
			}
		}

		return lg
	}

}

// func DescribeLogGroupsCmd() tea.Msg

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
			slog.Error(err.Error())
			return nil, err
		}
		if err = aws.Run(); err != nil {
			slog.Error(err.Error())
			return nil, err
		}
		if err = jq.Wait(); err != nil {
			slog.Error(err.Error())
			return nil, err
		}

		json.Unmarshal(out.Bytes(), &c.model.Ec2Instances)
		return &c.model.Ec2Instances, nil
	}

}
