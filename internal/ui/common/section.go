package common

type ServicePage struct {
	Name string
}

var (
	CloudwatchPage = &ServicePage{Name: "cloudwatch"}
	EC2Page        = &ServicePage{Name: "ec2"}
	S3Page         = &ServicePage{Name: "s3"}
	RdsPage        = &ServicePage{Name: "rds"}
)

func GetPageByName(p string) *ServicePage {

	switch p {
	case "cloudwatch":
		return CloudwatchPage
	case "ec2":
		return EC2Page
	case "s3":
		return S3Page
	case "rds":
		return RdsPage
		// case "ecs":
		// 	return CloudwatchPage
	default:
		return nil
	}

}

// type Service string
//
// const (
// 	KindCloudWatch Service = "CloudWatch"
// 	KindS3         Service = "S3"
// 	KindEc2        Service = "Ec2"
// 	KindRds        Service = "Rds"
// )
