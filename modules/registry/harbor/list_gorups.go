package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h *HarborProvider) ListGroups(ctx context.Context, input *hComm.ListGroupsInput) (output *hComm.ListGroupsOutput, err error) {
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

	usergroups := &hUserGroups{}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetSuccessResult(&usergroups.UserGroups).
		Get(h.url("/usergroups"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.ListGroupsOutput{
		Groups: make([]hComm.GroupInfo, 0),
	}

	for _, g := range usergroups.UserGroups {
		output.Groups = append(output.Groups, hComm.GroupInfo{
			HarborGroupId: g.Id,
			Name:          g.GroupName,
		})
	}
	return
}
