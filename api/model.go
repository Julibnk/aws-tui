package api

func NewModel() *Model {
	return &Model{
		Profile:      "",
		Profiles:     []Profile{},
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
	LogGroupName  string `json:"logGroupName"`
	CreationTime  int64  `json:"creationTime"`
	LogGroupClass string `json:"LogGroupClass"`
	Arn           string `json:"logGroupArn"`
	expanded      bool
	LogStreams    []LogStream
}

type LogStream struct {
	LogStreamName       string `json:"logStreamName"`
	CreationTime        int64  `json:"creationTime"`
	FirstEventTimestamp int64  `json:"firstEventTimestamp"`
	FastEventTimestamp  int64  `json:"lastEventTimestamp"`
}

type Profile struct {
	Name       string
	HasSession bool
}

type Model struct {
	Profile      string
	Region       string
	Profiles     []Profile
	LogGroups    []LogGroup
	LogStreams   map[string][]LogStream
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
