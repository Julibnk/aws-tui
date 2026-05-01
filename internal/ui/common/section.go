package common

type PageState uint

const (
	EmptyPage PageState = iota
	CloudwatchPage
	EC2Page
	S3Page
	RdsPage
)
