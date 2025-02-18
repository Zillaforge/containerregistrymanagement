package iam

import (
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"context"

	"ContainerRegistryManagement/utility"

	"go.uber.org/zap"
	iamCnt "pegasus-cloud.com/aes/pegasusiamclient/constants"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetUserByAccount return user info from iam server

errors:
- 17000000(internal server error)
*/
func (h *Provider) GetUserByAccount(ctx context.Context, input *authComm.GetUserByAccountInput) (output *authComm.GetUserByAccountOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	getUserByAccountInput := &protos.UserAccount{
		Account: input.Account,
	}
	getUserByAccountOutput, err := h.poolHandler.GetUserByAccount(getUserByAccountInput, ctx)
	if err != nil {
		if err, ok := tkErr.IsError(err); ok {
			switch err.Code() {
			case iamCnt.GPRCUserDoesNotExistErrCode:
				return nil, tkErr.New(cnt.AuthUserNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "h.poolHandler.GetUserByAccount(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getUserByAccountInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authComm.GetUserByAccountOutput{
		User: getUserByAccountOutput,
	}
	return
}