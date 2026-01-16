package common

import "github.com/Zillaforge/pegasusiamclient/pb"

type GetUserByAccountInput struct {
	Account string
	_       struct{}
}

type GetUserByAccountOutput struct {
	User *pb.UserInfo
	_    struct{}
}
