package iam

import (
	authCom "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	iamCnt "pegasus-cloud.com/aes/pegasusiamclient/constants"
	"pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetMembership get membership information from iam server

errors:
- 17000000(internal server error)
- 17000005(not found membership)
*/
func (h *Provider) GetMembership(ctx context.Context, input *authCom.GetMembershipInput) (output *authCom.GetMembershipOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  input,
		"output": output,
		"err":    &err,
	})
	getMembershipInput := &pb.MemUserProjectInput{
		UserID:    input.UserId,
		ProjectID: input.ProjectId,
	}
	getMembershipOutput, getMembershipErr := h.poolHandler.GetMembership(getMembershipInput, ctx)
	if getMembershipErr != nil {
		if e, ok := tkErr.IsError(getMembershipErr); ok {
			switch e.Code() {
			case iamCnt.GRPCMembershipDoesNotExistErrCode:
				// 找不到成員關係
				return nil, tkErr.New(cnt.AuthMembershipNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "h.poolHandler.GetMembership(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getMembershipInput),
		).Error(getMembershipErr.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr).WithInner(err)
	}
	output = &authCom.GetMembershipOutput{
		TenantRole: getMembershipOutput.TenantRole,
		Frozen:     getMembershipOutput.Frozen,
		Extra:      utility.Bytes2Extra(getMembershipOutput.Extra),
	}
	return
}
