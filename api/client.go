package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os/exec"
	"slices"
	"strings"
)

type Client struct {
	model *Model
}

func NewApiClient(m *Model) *Client {
	return &Client{
		model: m,
	}
}

func (c *Client) GetProfiles() (*[]string, error) {

	output, err := exec.Command(
		"aws",
		"configure",
		"list-profiles",
	).CombinedOutput()

	if err != nil {
		panic(err)
		return nil, err
	}

	c.model.Profiles = strings.Split(string(output), "\n")
	c.model.Profiles = slices.Delete(c.model.Profiles, len(c.model.Profiles)-1, len(c.model.Profiles))
	return &c.model.Profiles, nil
}

func (c *Client) DescribeLogGroups(profile string) *LogGroups {

	awsCmd := exec.Command(
		"aws",
		"logs",
		"describe-log-groups",
		"--profile", profile,
	)

	jqCmd := exec.Command("jq", "-r", ".[] | map(.logGroupName) | .[]")

	var out bytes.Buffer
	pipe, _ := awsCmd.StdoutPipe()
	jqCmd.Stdin = pipe
	jqCmd.Stdout = &out

	// Start both
	_ = jqCmd.Start()
	_ = awsCmd.Run()
	_ = jqCmd.Wait()

	//TODO: Handle error
	// fmt.Println(out.String()) // → hello

	logGroups := strings.Split(out.String(), "\n")
	for _, logGroup := range logGroups {
		c.model.LogGroups[logGroup] = nil

	}
	return &c.model.LogGroups

}

func (c *Client) DescribeLogStreams(profile string, logGroup string) (*LogGroups, error) {
	var logStreams *[]LogStream

	cmd := exec.Command(
		"aws",
		"logs",
		"describe-log-streams",
		"--log-group-name", logGroup,
		"--profile", profile,
		"--order-by", "LastEventTime",
		"--descending",
	)
	stdout, err := cmd.CombinedOutput()
	if err != nil {
		slog.Error(err.Error())
		return nil, err
	} else {
		json.Unmarshal(stdout, logStreams)
	}

	c.model.LogGroups[logGroup] = logStreams
	for _, a := range *logStreams {
		slog.Debug(a.LogStreamName)
	}

	return &c.model.LogGroups, nil
}

func (c *Client) LogsTail(profile string, log string) (string, error) {

	// TODO: implementar --follow
	//Hay que leer del cmd StdoutPipe y de alguna manera (go routine + channel?)
	//ir pipeando el stdout al AnsiWriter de tview conectado al
	//componente del log
	cmd := exec.Command(
		"aws",
		"logs",
		"tail",
		log,
		"--color",
		"on",
		"--format",
		"short",
		// "--follow",
		"--profile",
		profile)

	pipe, err := cmd.Output()
	if err != nil {
		slog.Error(err.Error())
		return "", err
	} else {
		c.model.Tail = string(pipe)
	}
	return c.model.Tail, nil
}

func (c *Client) Ec2DescribeInstances(profile string) (*[]EC2, error) {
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
		slog.Error(err.Error(), nil)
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

func (c *Client) UpdateBuckets(profile string) {

	cmd, err := exec.Command(
		"aws",
		"s3",
		"ls",
		"--profile",
		profile,
	).CombinedOutput()

	if err != nil {
		panic(err)
	}
	s := strings.Split(string(cmd), "\n")
	s = s[:len(s)-1]

	c.model.RootNode = &S3Node{
		Name:        "s3://",
		Path:        "",
		Children:    []*S3Node{},
		SelectedIdx: 0,
	}

	for _, b := range s {
		a := strings.Split(b, " ")
		c.model.RootNode.Children = append(c.model.RootNode.Children, &S3Node{
			Name:        a[2],
			Path:        "s3://",
			Children:    []*S3Node{},
			Parent:      c.model.RootNode,
			SelectedIdx: 0,
		})
	}

}

func (c *Client) S3_ls(profile string) {

	//TODO: buscar primer nivel y hacer recursve en una goroutine
	uri := c.model.RootNode.Name + c.model.Bucket + "/"

	cmd, err := exec.Command(
		"aws",
		"s3",
		"ls",
		"--profile", profile,
		uri,
	).CombinedOutput()

	if err != nil {
		panic(err)
	}

	for _, bucketNode := range c.model.RootNode.Children {
		if c.model.Bucket == bucketNode.Name {
			c.model.BucketNode = bucketNode
		}
	}

	if c.model.BucketNode == nil {
		panic("inconsistent bucket error")
	}

	lines := strings.Split(string(cmd), "\n")
	lines = lines[:len(lines)-1]

	content := make(chan S3Node, len(lines))
	for _, line := range lines {

		cols := strings.Split(line, " ")
		folder := cols[len(cols)-1]

		go search(profile, c.model.Bucket, folder, content, c.model.BucketNode)

		// recursiveLog(&node)

	}

	for node := range content {
		c.model.BucketNode.Children = append(c.model.BucketNode.Children, &node)
		if len(c.model.BucketNode.Children) == len(lines) {
			close(content)
		}
	}
	// node := <-content
}

func search(
	profile string,
	bucket string,
	path string,
	content chan S3Node,
	rootNode *S3Node) {

	path = strings.Replace(path, "/", "", 1)
	parentNode := &S3Node{
		Name:        path,
		Path:        "s3://" + bucket + "/",
		Children:    []*S3Node{},
		Parent:      rootNode,
		SelectedIdx: 0,
	}

	cmd, err2 := exec.Command(
		"aws",
		"s3",
		"ls",
		"--profile", profile,
		"--recursive", bucket+"/"+path,
	).CombinedOutput()

	if err2 != nil {
		panic(err2)
	}

	cmdParsed := strings.Split(string(cmd), "\n")
	cmdParsed = cmdParsed[:len(cmdParsed)-1]
	files := []string{}

	for _, item := range cmdParsed {
		splited := strings.Split(item, " ")
		file := splited[len(splited)-1]
		files = append(files, rootNode.Path+rootNode.Name+"/"+file)
	}

	// for _, v := range files {
	// 	logrus.Warn(v)
	//
	// }

	recursive(parentNode, files, 0)

	content <- *parentNode

}

func recursive(parentNode *S3Node, files []string, level int) {

	fullPath := parentNode.Path + parentNode.Name

	//Distinct children
	childs := make(map[string]bool)
	for _, file := range files {

		if file == fullPath || !strings.Contains(file, fullPath) {
			break
		}

		relativePath := strings.Replace(file, fullPath, "", 1)
		splitedPath := strings.Split(relativePath, "/")
		child := splitedPath[1]

		if _, ok := childs[child]; !ok {
			if len(splitedPath) > 2 {
				childs[child] = false
			} else {
				childs[child] = true
			}
		}
	}

	for child, isFile := range childs {

		if isFile {
			//Is a file
			parentNode.Children = append(
				parentNode.Children,
				&S3Node{
					Name:     child,
					Path:     fullPath,
					IsFile:   true,
					Children: nil,
					Parent:   parentNode,
				},
			)
		} else {
			//Is a folder
			var childNode *S3Node
			for _, children := range parentNode.Children {
				//If the folder node exists already should use that
				if children.Name == child {
					childNode = children
					break
				}
			}

			if childNode == nil {
				childNode = &S3Node{
					Name:        child,
					Path:        fullPath + "/",
					IsFile:      false,
					Children:    nil,
					Parent:      parentNode,
					SelectedIdx: 0,
				}

				parentNode.Children = append(parentNode.Children, childNode)
			}

			childFiles := []string{}
			for _, f := range files {
				if strings.Contains(f, fullPath+"/"+child) {
					childFiles = append(childFiles, f)
				}
			}

			recursive(childNode, childFiles, level+1)
		}
	}

}
