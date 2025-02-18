package common

import "pegasus-cloud.com/aes/pegasusiamclient/pb"

type GetUserByAccountInput struct {
	Account string
	_       struct{}
}

type GetUserByAccountOutput struct {
	User *pb.UserInfo
	_    struct{}
}
