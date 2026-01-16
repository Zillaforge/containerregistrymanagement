package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"net/url"
	"strings"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *HarborProvider) GetRepository(ctx context.Context, input *hComm.GetRepositoryInput) (output *hComm.GetRepositoryOutput, err error) {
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

	repo := &hRepository{}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetSuccessResult(repo).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name", input.RegistryName).
		SetPathParam("repository_name", url.PathEscape(input.Name)). // Harbor API use twice url encoding
		Get(h.url("/projects/{project_name}/repositories/{repository_name}"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	output = &hComm.GetRepositoryOutput{
		RepositoryInfo: hComm.RepositoryInfo{
			HarborRepositoryId: repo.ID,
			Name:               strings.TrimPrefix(repo.Name, fmt.Sprintf("%s/", input.RegistryName)),
			Description:        repo.Description,
			ArtifactCount:      repo.ArtifactCount,
			PullCount:          repo.PullCount,
			HarborProjectId:    repo.ProjectId,
			UpdateTime:         repo.UpdateTime,
			CreationTime:       repo.CreationTime,
		},
	}
	return
}
