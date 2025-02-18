package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h *HarborProvider) UpdateRegistry(ctx context.Context, input *hComm.UpdateRegistryInput) (output *hComm.UpdateRegistryOutput, err error) {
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

	hReq := &hProjectReq{
		ProjectName: input.Name,
		Metadata: hProjectMetadata{
			Public: func(input *bool) *string {
				if input != nil {
					str := strconv.FormatBool(*input)
					return &str
				}
				return nil
			}(input.IsPublic),
		},
		StorageLimit: input.UpdateData.StorageLimit,
	}

	resp, inErr := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name_or_id", input.Name).
		SetBodyJsonMarshal(hReq).
		Put(h.url("/projects/{project_name_or_id}"))

	if err = h.errorHandler(ctx, resp, inErr); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	project := &hProject{}
	{
		resp, inErr := h.Req().
			SetHeader(HarborHdrXRequestId, requestID).
			SetSuccessResult(project).
			SetBasicAuth(h.UserName, h.Password).
			SetPathParam("project_name_or_id", input.Name).
			Get(h.url("/projects/{project_name_or_id}"))
		if err = h.errorHandler(ctx, resp, inErr); err != nil {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
			).Error(err.Error())
			return
		}
	}

	quotas := []hQuota{}
	{
		resp, inErr := h.Req().
			SetHeader(HarborHdrXRequestId, requestID).
			SetSuccessResult(&quotas).
			SetBasicAuth(h.UserName, h.Password).
			SetQueryParam("reference_id", fmt.Sprint(project.HarborProjectId)).
			Get(h.url("/quotas"))

		if err = h.errorHandler(ctx, resp, inErr); err != nil {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
			).Error(err.Error())
			return
		}
	}

	{
		resp, inErr := h.Req().
			SetHeader(HarborHdrXRequestId, requestID).
			SetBasicAuth(h.UserName, h.Password).
			SetPathParam("id", fmt.Sprint(quotas[0].HarborQuotaID)).
			SetBodyJsonMarshal(hQuota{
				Hard: hResourceList{
					Storage: input.UpdateData.StorageLimit,
				},
			}).
			Put(h.url("/quotas/{id}"))

		if err = h.errorHandler(ctx, resp, inErr); err != nil {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
			).Error(err.Error())
			return
		}
	}

	output = &hComm.UpdateRegistryOutput{}

	return
}
