package tag

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"strings"

	crmCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"

	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) ListTags(ctx context.Context, input *pb.ListTagsInput) (output *pb.ListTagsOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	zap.L().With(
		zap.String(cnt.GRPC, funcName),
		zap.String(cnt.RequestID, requestID),
	).Debug(cnt.GRPCWork)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	var limit int32 = 100
	if input.ListInput == nil {
		input.ListInput = &pb.ListInput{
			Limit:  limit,
			Offset: 0,
		}
	}
	if input.ListInput.Limit != 0 {
		limit = input.ListInput.Limit
	}

	listArtifactsInput := &common.ListArtifactsInput{
		Pagination: common.Pagination{
			Limit:  limit,
			Offset: input.ListInput.Offset,
		},
		Q: func() (output string) {
			if len(input.ListInput.Where) != 0 {
				return strings.Join(input.ListInput.Where, ",")
			}
			return ""
		}(),
		RegistryName:   input.RegistryName,
		RepositoryName: input.RepositoryName,
	}

	listArtifactsOutput, err := registry.Use().ListArtifacts(ctx, listArtifactsInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.ModuleNonSuccessStatusErrCode:
				return nil, tkErr.New(crmCnt.GRPCStatusCodeIsNotSuccessfulErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().ListArtifacts(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", listArtifactsInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	tags := []common.ArtifactTagInfo{}
	for _, artifact := range listArtifactsOutput.Artifacts {
		for _, tag := range artifact.Tags {
			tags = append(tags, common.ArtifactTagInfo{
				Digest:            artifact.Digest,
				ExtraAttrs:        artifact.ExtraAttrs,
				ManifestMediaType: artifact.ManifestMediaType,
				MediaType:         artifact.MediaType,
				Size:              artifact.Size,
				Type:              artifact.Type,
				Name:              tag.Name,
				PullTime:          tag.PullTime,
				PushTime:          tag.PushTime,
				Uri:               fmt.Sprintf("crm://%s/%s:%s", input.RegistryName, input.RepositoryName, tag.Name),
			})
		}
	}
	output = &pb.ListTagsOutput{
		TotalCount: int32(len(tags)),
		Data:       make([]*pb.TagInfo, 0),
	}

	if input.ListInput.Offset > int32(len(tags)) {
		return
	}
	endIndex := limit + input.ListInput.Offset
	if limit == -1 || endIndex > int32(len(tags)) {
		endIndex = int32(len(tags))
	}
	for _, t := range tags[input.ListInput.Offset:endIndex] {
		output.Data = append(output.Data, m.module2pb(&t))
	}

	return
}
