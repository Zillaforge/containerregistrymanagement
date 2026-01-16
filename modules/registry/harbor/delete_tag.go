package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"net/url"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *HarborProvider) DeleteTag(ctx context.Context, input *hComm.DeleteTagInput) (output *hComm.DeleteTagOutput, err error) {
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
		SetPathParam("repository_name", url.PathEscape(input.RepositoryName)).
		SetPathParam("reference", input.Reference).
		SetPathParam("tag_name", input.Name).
		Delete(h.url("/projects/{project_name}/repositories/{repository_name}/artifacts/{reference}/tags/{tag_name}"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.DeleteTagOutput{}
	return
}
