package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type hRepositories struct {
	Repositories []hRepository
	TotalCount   int64
}

func (h *HarborProvider) ListRepositories(ctx context.Context, input *hComm.ListRepositoriesInput) (output *hComm.ListRepositoriesOutput, err error) {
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

	output = &hComm.ListRepositoriesOutput{
		Repositories: make([]hComm.RepositoryInfo, 0),
	}

	repos := &hRepositories{}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetQueryParams(h.pagination(input.Pagination).ToMap()).
		SetSuccessResult(&repos.Repositories).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name", input.RegistryName).
		Get(h.url("/projects/{project_name}/repositories"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	if val := resp.Header.Get(HarborHdrXTotalCount); val != "" {
		repos.TotalCount, _ = strconv.ParseInt(val, 10, 64)
	}

	for _, r := range repos.Repositories {
		artifactCount := r.ArtifactCount
		listArtifactsOut, err := h.ListArtifacts(ctx, &hComm.ListArtifactsInput{
			RegistryName:   input.RegistryName,
			RepositoryName: strings.TrimPrefix(r.Name, fmt.Sprintf("%s/", input.RegistryName))})
		if err == nil {
			count := 0
			for _, art := range listArtifactsOut.Artifacts {
				count += len(art.Tags)
			}
			artifactCount = int32(count)
		}
		output.Repositories = append(output.Repositories, hComm.RepositoryInfo{
			HarborRepositoryId: r.ID,
			Name:               strings.TrimPrefix(r.Name, fmt.Sprintf("%s/", input.RegistryName)),
			Description:        r.Description,
			ArtifactCount:      artifactCount,
			PullCount:          r.PullCount,
			HarborProjectId:    r.ProjectId,
			UpdateTime:         r.UpdateTime,
			CreationTime:       r.CreationTime,
		})
	}
	output.TotalCount = repos.TotalCount
	return
}
