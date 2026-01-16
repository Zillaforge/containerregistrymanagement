package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/registry/common"
	"net/url"

	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *HarborProvider) DeleteRepository(ctx context.Context, input *common.DeleteRepositoryInput) (output *common.DeleteRepositoryOutput, err error) {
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

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name", input.RegistryName).
		SetPathParam("repository_name", url.PathEscape(input.Name)). // Harbor API use twice url encoding
		Delete(h.url("/projects/{project_name}/repositories/{repository_name}"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &common.DeleteRepositoryOutput{}

	return
}
