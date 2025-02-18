package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"net/http"
	"strconv"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type hProjectReq struct {
	ProjectName  string           `json:"project_name"`
	StorageLimit int64            `json:"storage_limit"`
	Metadata     hProjectMetadata `json:"metadata"`
}
type hProjectMetadata struct {
	Public *string
}

func (h *HarborProvider) CreateRegistry(ctx context.Context, input *hComm.CreateRegistryInput) (output *hComm.CreateRegistryOutput, err error) {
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
		StorageLimit: input.StorageLimit,
	}

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetBodyJsonMarshal(hReq).
		Post(h.url("/projects"))

	if err = h.errorHandlerIdempotent(ctx, resp, err, []int{http.StatusConflict}); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	hGetIn := &hComm.GetRegistryInput{
		Name: input.Name,
	}
	hGetOut, err := h.GetRegistry(ctx, hGetIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("hGetIn", hGetIn),
		).Error(err.Error())
		return
	}

	output = &hComm.CreateRegistryOutput{
		RegistryInfo: hGetOut.RegistryInfo,
	}
	return
}
