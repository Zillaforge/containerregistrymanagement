package common

import "github.com/Zillaforge/pegasusiamclient/pb"

type GetProjectInput struct {
	ProjectID string
	_         struct{}
}

type GetProjectOutput struct {
	Project *pb.ProjectInfo
	_        struct{}
}
