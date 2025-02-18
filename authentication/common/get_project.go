package common

import "pegasus-cloud.com/aes/pegasusiamclient/pb"

type GetProjectInput struct {
	ProjectID string
	_         struct{}
}

type GetProjectOutput struct {
	Project *pb.ProjectInfo
	_        struct{}
}
