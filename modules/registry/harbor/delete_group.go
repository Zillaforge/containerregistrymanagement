package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h *HarborProvider) DeleteGroup(ctx context.Context, input *hComm.DeleteGroupInput) (output *hComm.DeleteGroupOutput, err error) {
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
		Name: input.Name,
	}
	hGetOut, err := h.SearchGroup(ctx, hGetIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("hGetIn", hGetIn),
		).Error(err.Error())
		return
	}

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("group_id", fmt.Sprint(hGetOut.HarborGroupId)).
		Delete(h.url("/usergroups/{group_id}"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.DeleteGroupOutput{}
	return
}
