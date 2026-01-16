package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"net/http"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *HarborProvider) DeleteRegistry(ctx context.Context, input *hComm.DeleteRegistryInput) (output *hComm.DeleteRegistryOutput, err error) {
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
		SetPathParam("project_name_or_id", input.Name).
		Delete(h.url("/projects/{project_name_or_id}"))

	if err = h.errorHandlerIdempotent(ctx, resp, err, []int{http.StatusPreconditionFailed}); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.DeleteRegistryOutput{}
	return
}
