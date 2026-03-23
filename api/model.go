package api

import (
	"os/exec"
	"slices"
	"strings"
)

func NewModel() *Model {
	return &Model{
		Profile:      "",
		Profiles:     []string{},
		LogGroups:    []LogGroup{},
		Tail:         "",
		Ec2Instances: []EC2{},
		Bucket:       "",
		// Buckets      []string
		RootNode:   nil,
		BucketNode: nil,
	}
}

type LogGroup struct {
	Name       string
	LogStreams []string
}

type Model struct {
	Profile      string
	Profiles     []string
	LogGroups    []LogGroup
	Tail         string
	Ec2Instances []EC2
	Bucket       string
	// Buckets      []string
	RootNode   *S3Node
	BucketNode *S3Node
}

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

type S3Node struct {
	Name        string
	Path        string
	IsFile      bool
	Parent      *S3Node
	SelectedIdx int
	Children    []*S3Node
}

// TODO: Delete this methods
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

// func (m *Model) SearchLogGroups() {
//
//	// aws logs tail $(aws logs describe-log-groups --profile=$AWS_PROFILE | jq -r '.[] | map(.logGroupName) | .[]' | fzf --height=10) --profile=$AWS_PROFILE --follow
//	awsCmd := exec.Command(
//		"aws",
//		"logs",
//		"describe-log-groups",
//		"--profile", m.Profile,
//	)
//	jqCmd := exec.Command("jq", "-r", ".[] | map(.logGroupName) | .[]")
//
//	var out bytes.Buffer
//	pipe, _ := awsCmd.StdoutPipe()
//	jqCmd.Stdin = pipe
//	jqCmd.Stdout = &out
//
//	// Start both
//	_ = jqCmd.Start()
//	_ = awsCmd.Run()
//	_ = jqCmd.Wait()
//
//	//TODO: Handle error
//	// fmt.Println(out.String()) // → hello
//
//	logGroups := strings.Split(out.String(), "\n")
//	for _, logGroup := range logGroups {
//
//		item := LogGroup{Name: logGroup, LogStreams: []string{}}
//		for range 4 {
//			item.LogStreams = append(item.LogStreams, "subitem ")
//
//		}
//		m.LogGroups = append(m.LogGroups, item)
//	}
//	// for i := 0; i < len(m.logGroups); i++ {
//	// 	pg.AddItem(pg.logGroups[i], "", rune(0), nil)
//	// }
//
// }
//
// func (m *Model) TailLog(log string) {
//
//		// TODO: implementar --follow
//		//Hay que leer del cmd StdoutPipe y de alguna manera (go routine + channel?)
//		//ir pipeando el stdout al AnsiWriter de tview conectado al
//		//componente del log
//		cmd := exec.Command(
//			"aws",
//			"logs",
//			"tail",
//			log,
//			"--color",
//			"on",
//			"--format",
//			"short",
//			// "--follow",
//			"--profile",
//			m.Profile)
//
//		pipe, err := cmd.Output()
//		if err != nil {
//			logger.Error(err.Error(), nil)
//		} else {
//			m.Tail = string(pipe)
//		}
//	}
//
// func (m *Model) SearchInstanceList() {
//
//		cmd := exec.Command(
//			"aws",
//			"ec2",
//			"describe-instances",
//			"--profile", m.Profile,
//		)
//		jqCmd := exec.Command("jq", "-r", ".Reservations | [.[] | .Instances[]]")
//
//		var out bytes.Buffer
//		pipe, _ := cmd.StdoutPipe()
//		jqCmd.Stdin = pipe
//		jqCmd.Stdout = &out
//
//		// Start both
//		_ = jqCmd.Start()
//		_ = cmd.Run()
//		_ = jqCmd.Wait()
//
//		json.Unmarshal(out.Bytes(), &m.Ec2Instances)
//	}
//
// func (m *Model) UpdateBuckets() {
//
//	cmd, err := exec.Command(
//		"aws",
//		"s3",
//		"ls",
//		"--profile",
//		m.Profile,
//	).CombinedOutput()
//
//	if err != nil {
//		panic(err)
//	}
//	s := strings.Split(string(cmd), "\n")
//	s = s[:len(s)-1]
//
//	m.RootNode = &S3Node{
//		Name:        "s3://",
//		Path:        "",
//		Children:    []*S3Node{},
//		SelectedIdx: 0,
//	}
//
//	for _, b := range s {
//		a := strings.Split(b, " ")
//		m.RootNode.Children = append(m.RootNode.Children, &S3Node{
//			Name:        a[2],
//			Path:        "s3://",
//			Children:    []*S3Node{},
//			Parent:      m.RootNode,
//			SelectedIdx: 0,
//		})
//	}
//
// }
//
// func (m *Model) LsBucket() {
//
//		//TODO: buscar primer nivel y hacer recursve en una goroutine
//		uri := m.RootNode.Name + m.Bucket + "/"
//
//		cmd, err := exec.Command(
//			"aws",
//			"s3",
//			"ls",
//			"--profile", m.Profile,
//			uri,
//		).CombinedOutput()
//
//		if err != nil {
//			panic(err)
//		}
//
//		for _, bucketNode := range m.RootNode.Children {
//			if m.Bucket == bucketNode.Name {
//				m.BucketNode = bucketNode
//			}
//		}
//
//		if m.BucketNode == nil {
//			panic("inconsistent bucket error")
//		}
//
//		lines := strings.Split(string(cmd), "\n")
//		lines = lines[:len(lines)-1]
//
//		content := make(chan S3Node, len(lines))
//		for _, line := range lines {
//
//			cols := strings.Split(line, " ")
//			folder := cols[len(cols)-1]
//
//			go search(m.Profile, m.Bucket, folder, content, m.BucketNode)
//
//			// recursiveLog(&node)
//
//		}
//		for node := range content {
//			m.BucketNode.Children = append(m.BucketNode.Children, &node)
//			if len(m.BucketNode.Children) == len(lines) {
//				close(content)
//			}
//		}
//		// node := <-content
//	}
//
// func search(
//
//	profile string,
//	bucket string,
//	path string,
//	content chan S3Node,
//	rootNode *S3Node) {
//
//	path = strings.Replace(path, "/", "", 1)
//	parentNode := &S3Node{
//		Name:        path,
//		Path:        "s3://" + bucket + "/",
//		Children:    []*S3Node{},
//		Parent:      rootNode,
//		SelectedIdx: 0,
//	}
//
//	cmd, err2 := exec.Command(
//		"aws",
//		"s3",
//		"ls",
//		"--profile", profile,
//		"--recursive", bucket+"/"+path,
//	).CombinedOutput()
//
//	if err2 != nil {
//		panic(err2)
//	}
//
//	cmdParsed := strings.Split(string(cmd), "\n")
//	cmdParsed = cmdParsed[:len(cmdParsed)-1]
//	files := []string{}
//
//	for _, item := range cmdParsed {
//		splited := strings.Split(item, " ")
//		file := splited[len(splited)-1]
//		files = append(files, rootNode.Path+rootNode.Name+"/"+file)
//	}
//
//	// for _, v := range files {
//	// 	logrus.Warn(v)
//	//
//	// }
//
//	recursive(parentNode, files, 0)
//
//	content <- *parentNode
//
// }
//
// func recursive(parentNode *S3Node, files []string, level int) {
//
//	fullPath := parentNode.Path + parentNode.Name
//
//	//Distinct children
//	childs := make(map[string]bool)
//	for _, file := range files {
//
//		if file == fullPath || !strings.Contains(file, fullPath) {
//			break
//		}
//
//		relativePath := strings.Replace(file, fullPath, "", 1)
//		splitedPath := strings.Split(relativePath, "/")
//		child := splitedPath[1]
//
//		if _, ok := childs[child]; !ok {
//			if len(splitedPath) > 2 {
//				childs[child] = false
//			} else {
//				childs[child] = true
//			}
//		}
//	}
//
//	for child, isFile := range childs {
//
//		if isFile {
//			//Is a file
//			parentNode.Children = append(
//				parentNode.Children,
//				&S3Node{
//					Name:     child,
//					Path:     fullPath,
//					IsFile:   true,
//					Children: nil,
//					Parent:   parentNode,
//				},
//			)
//		} else {
//			//Is a folder
//			var childNode *S3Node
//			for _, children := range parentNode.Children {
//				//If the folder node exists already should use that
//				if children.Name == child {
//					childNode = children
//					break
//				}
//			}
//
//			if childNode == nil {
//				childNode = &S3Node{
//					Name:        child,
//					Path:        fullPath + "/",
//					IsFile:      false,
//					Children:    nil,
//					Parent:      parentNode,
//					SelectedIdx: 0,
//				}
//
//				parentNode.Children = append(parentNode.Children, childNode)
//			}
//
//			childFiles := []string{}
//			for _, f := range files {
//				if strings.Contains(f, fullPath+"/"+child) {
//					childFiles = append(childFiles, f)
//				}
//			}
//
//			recursive(childNode, childFiles, level+1)
//		}
//	}
//
// }
func recursiveLog(node *S3Node) {

	for _, children := range node.Children {

		if len(children.Children) > 0 {

			recursiveLog(children)
		}
	}

}
