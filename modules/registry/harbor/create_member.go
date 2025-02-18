package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"net/http"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type hProjectMember struct {
	RoleId      int        `json:"role_id"`
	MemberGroup hUserGroup `json:"member_group"`
}

func (h *HarborProvider) CreateMember(ctx context.Context, input *hComm.CreateMemberInput) (output *hComm.CreateMemberOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})

	hGetIn := &hComm.SearchGroupInput{
		Name: input.GroupName,
	}
	hGetOut, err := h.SearchGroup(ctx, hGetIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("hGetIn", hGetIn),
		).Error(err.Error())
		return
	}

	hReq := &hProjectMember{
		RoleId:      4,
		MemberGroup: hUserGroup{Id: hGetOut.HarborGroupId},
	}

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetBodyJsonMarshal(hReq).
		SetPathParam("project_name_or_id", input.RegistryName).
		Post(h.url("/projects/{project_name_or_id}/members"))

	if err = h.errorHandlerIdempotent(ctx, resp, err, []int{http.StatusConflict}); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.CreateMemberOutput{}
	return
}
