package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type hUserGroups struct {
	UserGroups []hUserGroup
}

func (h *HarborProvider) SearchGroup(ctx context.Context, input *hComm.SearchGroupInput) (output *hComm.SearchGroupOutput, err error) {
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
		SetQueryParam(HarborQryGroupName, input.Name).
		SetQueryParam(HarborQryPageSize, "1").
		SetSuccessResult(&usergroups.UserGroups).
		Get(h.url("/usergroups/search"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	if count := resp.GetHeader(HarborHdrXTotalCount); count == "" || count == "0" {
		err = tkErr.New(cnt.ModuleGroupInEmptyErr, input.Name)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Int("http status code", resp.StatusCode),
			zap.String(HarborQryGroupName, input.Name),
		).Warn(err.Error())
		return
	}

	output = &hComm.SearchGroupOutput{
		GroupInfo: hComm.GroupInfo{
			HarborGroupId: usergroups.UserGroups[0].Id,
			Name:          usergroups.UserGroups[0].GroupName,
		},
	}
	return
}
