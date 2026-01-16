package repository

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	crmCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) UpdateRepository(ctx context.Context, input *pb.UpdateRepositoryInput) (output *pb.RepositoryInfo, err error) {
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

	updateInput := &common.UpdateRepositoryInput{
		RegistryName: input.RegistryName,
		Name:         input.Name,
		UpdateData: common.UpdateRepositoryInfo{
			Description: input.Description,
		},
	}
	if _, err = registry.Use().UpdateRepository(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().UpdateRepository(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", updateInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}

	return m.GetRepository(ctx, &pb.GetRepositoryInput{RegistryName: input.RegistryName, Name: input.Name})
}
