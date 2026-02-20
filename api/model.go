package api

import (
	"bytes"
	"os/exec"
	"slices"
	"strings"

	"github.com/sirupsen/logrus"
)

type Model struct {
	Profile      string
	Profiles     []string
	LogGroups    []string
	LogGroup     string
	Tail         string
	Ec2Instances []EC2
	Bucket       string
	// Buckets      []string
	RootNode   *S3Node
	BucketNode *S3Node
}

type EC2 struct {
	Name         string
	InstanceId   string
	State        string
	InstanceType string
	PublicIp     string
}

type S3Node struct {
	Name        string
	Path        string
	IsFile      bool
	Parent      *S3Node
	SelectedIdx int
	Children    []*S3Node
}

func (m *Model) SelectProfile(i int) {
	m.Profile = m.Profiles[i]
}

func (m *Model) UpdateProfiles() {

	output, err := exec.Command(
		"aws",
		"configure",
		"list-profiles",
	).CombinedOutput()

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

	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	awsCmd := exec.Command(
		"aws",
		"logs",
		"describe-log-groups",
		"--profile", m.Profile,
	)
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

func (m *Model) TailLog() {

	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	awsCmd := exec.Command(
		"aws",
		"logs",
		"tail",
		m.LogGroup,
		"--profile",
		m.Profile)

	pipe, _ := awsCmd.Output()

	m.Tail = string(pipe)
}

func (m *Model) SearchInstanceList() {

	// reservations.instances.state.code
	// reservations.instances.state.instanceId
	// reservations.instances.state.instanceId

	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
	logrus.Debug("search instance")

	awsCmd := exec.Command(
		"aws",
		"ec2",
		"describe-instances",
		"--profile", m.Profile,
	)
	// jqCmd := exec.Command("jq", "-r", ".[] | map(.Reservations) | .[]")o

	jqCmd := exec.Command("jq", "-r", ".Reservations | [.[] | .Instances[]]")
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

	// m.LogGroups = strings.Split(out.String(), "\n")
	// for i := 0; i < len(m.logGroups); i++ {
	// 	pg.AddItem(pg.logGroups[i], "", rune(0), nil)
	// }

}

func (m *Model) UpdateBuckets() {

	cmd, err := exec.Command(
		"aws",
		"s3",
		"ls",
		"--profile",
		m.Profile,
	).CombinedOutput()

	if err != nil {
		panic(err)
	}
	s := strings.Split(string(cmd), "\n")
	s = s[:len(s)-1]

	m.RootNode = &S3Node{
		Name:        "s3://",
		Path:        "",
		Children:    []*S3Node{},
		SelectedIdx: 0,
	}

	for _, b := range s {
		a := strings.Split(b, " ")
		m.RootNode.Children = append(m.RootNode.Children, &S3Node{
			Name:        a[2],
			Path:        "s3://",
			Children:    []*S3Node{},
			Parent:      m.RootNode,
			SelectedIdx: 0,
		})
	}

}

func (m *Model) LsBucket() {

	//TODO: buscar primer nivel y hacer recursve en una goroutine
	uri := m.RootNode.Name + m.Bucket + "/"

	cmd, err := exec.Command(
		"aws",
		"s3",
		"ls",
		"--profile", m.Profile,
		uri,
	).CombinedOutput()

	if err != nil {
		panic(err)
	}

	for _, bucketNode := range m.RootNode.Children {
		if m.Bucket == bucketNode.Name {
			m.BucketNode = bucketNode
		}
	}

	if m.BucketNode == nil {
		panic("inconsistent bucket error")
	}

	lines := strings.Split(string(cmd), "\n")
	lines = lines[:len(lines)-1]

	content := make(chan S3Node, len(lines))
	for _, line := range lines {

		cols := strings.Split(line, " ")
		folder := cols[len(cols)-1]

		logrus.Warn("begin search: ", folder)
		go search(m.Profile, m.Bucket, folder, content, m.BucketNode)

		// recursiveLog(&node)

	}
	for node := range content {
		logrus.Warn("end search: ", node.Name)
		m.BucketNode.Children = append(m.BucketNode.Children, &node)
		if len(m.BucketNode.Children) == len(lines) {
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

func recursiveLog(node *S3Node) {

	logrus.Warn("                     ")
	logrus.Warn("Node: ", node)
	logrus.Warn("Children len: ", len(node.Children))

	for _, children := range node.Children {

		logrus.Warn("children : ", children)

		if len(children.Children) > 0 {

			recursiveLog(children)
		}
	}
	logrus.Warn("End node: ", node.Path)
	logrus.Warn("                     ")

}
