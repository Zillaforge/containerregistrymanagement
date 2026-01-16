package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type hProjectSummary struct {
	Quota hProjectSummaryQuota `json:"quota"`
}

type hProjectSummaryQuota struct {
	Hard hResourceList `json:"hard"`
	Used hResourceList `json:"used"`
}

func (h *HarborProvider) GetRegistry(ctx context.Context, input *hComm.GetRegistryInput) (output *hComm.GetRegistryOutput, err error) {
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

	project := &hProject{}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetSuccessResult(project).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name_or_id", input.Name).
		Get(h.url("/projects/{project_name_or_id}"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	summary := &hProjectSummary{}
	resp2, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetSuccessResult(summary).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name_or_id", input.Name).
		Get(h.url("/projects/{project_name_or_id}/summary"))

	if err != nil {
		err = tkErr.New(cnt.ModuleInternalServerErrorErr).WithInner(err)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("auth UserName", h.UserName),
			zap.String("auth Password", h.Password),
		).Error(err.Error())
		return
	}

	// HTTP status not into code >= 200 and <= 299
	if !resp2.IsSuccessState() {
		err = tkErr.New(cnt.ModuleNonSuccessStatusErr, resp2.StatusCode).
			WithInner(fmt.Errorf(resp2.String()))

		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Int("http status code", resp2.StatusCode),
			zap.String("body", resp2.String()),
		).Error("HTTP status not into code >= 200 and <= 299")
		return
	}

	output = &hComm.GetRegistryOutput{}

	output.HarborProjectId = project.HarborProjectId
	output.Name = project.Name
	output.RepoCount = project.RepoCount
	output.StorageLimit = summary.Quota.Hard.Storage
	output.StorageUsed = summary.Quota.Used.Storage
	output.Public = func(input *string) bool {
		if input != nil {
			b, _ := strconv.ParseBool(*input)
			return b
		}
		return false
	}(project.Metadata.Public)

	return
}
