package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type hArtifacts struct {
	Artifacts  []hArtifact
	TotalCount int64
}

func (h *HarborProvider) ListArtifacts(ctx context.Context, input *hComm.ListArtifactsInput) (output *hComm.ListArtifactsOutput, err error) {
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

	output = &hComm.ListArtifactsOutput{
		Artifacts: make([]hComm.ArtifactInfo, 0),
	}

	arts := &hArtifacts{}
	q := hQueryParams{Q: input.Q, PageSize: -1}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetQueryParams(q.ToMap()).
		SetSuccessResult(&arts).
		SetBasicAuth(h.UserName, h.Password).
		SetPathParam("project_name", input.RegistryName).
		SetPathParam("repository_name", url.PathEscape(input.RepositoryName)).
		SetSuccessResult(&arts.Artifacts).
		SetBasicAuth(h.UserName, h.Password).
		Get(h.url("/projects/{project_name}/repositories/{repository_name}/artifacts"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	if val := resp.Header.Get(HarborHdrXTotalCount); val != "" {
		arts.TotalCount, _ = strconv.ParseInt(val, 10, 64)
	}

	for _, a := range arts.Artifacts {
		tags := make([]hComm.TagInfo, 0, len(a.Tags))
		for _, t := range a.Tags {
			tags = append(tags, hComm.TagInfo{
				Name:     t.Name,
				PullTime: t.PullTime,
				PushTime: t.PushTime,
			})
		}
		extraAttr, _ := json.Marshal(a.ExtraAttrs)
		output.Artifacts = append(output.Artifacts, hComm.ArtifactInfo{
			Digest:            a.Digest,
			ExtraAttrs:        extraAttr,
			ManifestMediaType: a.ManifestMediaType,
			MediaType:         a.MediaType,
			Size:              a.Size,
			Tags:              tags,
			Type:              a.Type,
		})
	}
	output.TotalCount = arts.TotalCount
	return
}
