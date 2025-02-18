package tag

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/grpc"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/containerregistrymanagementclient/constants"
	crmCnt "pegasus-cloud.com/aes/containerregistrymanagementclient/constants"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (m *Method) DeleteTag(ctx context.Context, input *pb.DeleteTagInput) (output *emptypb.Empty, err error) {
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
	output = grpc.EmptyPb

	if input.Digest == "" {
		listArtifactsInput := &common.ListArtifactsInput{
			RegistryName:   input.RegistryName,
			RepositoryName: input.RepositoryName,
			Pagination: common.Pagination{
				Limit:  1,
				Offset: 0,
			},
			Q: fmt.Sprintf("tags=%s", input.Name),
		}
		listArtifactsOutput, listArtifactsErr := registry.Use().ListArtifacts(ctx, listArtifactsInput)
		if listArtifactsErr != nil {
			if e, ok := tkErr.IsError(listArtifactsErr); ok {
				switch e.Code() {
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "registry.Use().ListArtifacts(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", listArtifactsInput),
			).Error(listArtifactsErr.Error())
			err = tkErr.New(cCnt.GRPCInternalServerErr)
			return nil, err
		}
		if listArtifactsOutput.TotalCount != 0 {
			input.Digest = listArtifactsOutput.Artifacts[0].Digest
		}
	}

	deleteInput := &common.DeleteTagInput{
		RegistryName:   input.RegistryName,
		RepositoryName: input.RepositoryName,
		Reference:      input.Digest,
		Name:           input.Name,
	}
	if _, err = registry.Use().DeleteTag(ctx, deleteInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().DeleteTag(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}

	listInput := &common.ListArtifactsInput{
		RegistryName:   input.RegistryName,
		RepositoryName: input.RepositoryName,
	}
	// check the artifact tags is empty and delete the artifact
	listOutput, err := registry.Use().ListArtifacts(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().ListArtifacts(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	for _, artifact := range listOutput.Artifacts {
		if len(artifact.Tags) == 0 {
			deleteInput := &common.DeleteArtifactInput{
				RegistryName:   input.RegistryName,
				RepositoryName: input.RepositoryName,
				Reference:      artifact.Digest,
			}
			if _, warnErr := registry.Use().DeleteArtifact(ctx, deleteInput); warnErr != nil {
				zap.L().With(
					zap.String(cnt.GRPC, "registry.Use().DeleteArtifact(...)"),
					zap.Any(cnt.RequestID, requestID),
					zap.Any("input", deleteInput),
				).Warn(warnErr.Error())
			}
		}
	}
	return
}
