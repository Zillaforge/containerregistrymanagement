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
GetProjecct return project info from iam server

errors:
- 17000000(internal server error)
*/
func (h *Provider) GetProject(ctx context.Context, input *authComm.GetProjectInput) (output *authComm.GetProjectOutput, err error) {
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

	getProjectInput := &protos.ProjectID{
		ID: input.ProjectID,
	}
	getProjectOutput, err := h.poolHandler.GetProject(getProjectInput, ctx)
	if err != nil {
		if tkerr, ok := tkErr.IsError(err); ok {
			switch tkerr.Code() {
			case iamCnt.GRPCProjectDoesNotExistErrCode:
				// 若 h.poolHandler.GetProject 回傳的錯誤為 iamCnt.GRPCProjectDoesNotExistErrCode
				// 表示指定專案不存在
				return nil, tkErr.New(cnt.AuthProjectNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "h.poolHandler.GetProject(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getProjectInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authComm.GetProjectOutput{
		Project: getProjectOutput,
	}
	return
}
