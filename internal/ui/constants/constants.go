package constants

type Service string

const (
	KindCloudWatch Service = "CloudWatch"
	KindS3         Service = "S3"
	KindEc2        Service = "Ec2"
	KindRds        Service = "Rds"
)
