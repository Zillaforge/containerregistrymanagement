package repository

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/grpc"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	crmCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) DeleteRepository(ctx context.Context, input *pb.DeleteRepositoryInput) (output *emptypb.Empty, err error) {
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

	deleteInput := &common.DeleteRepositoryInput{
		RegistryName: input.RegistryName,
		Name:         input.Name,
	}
	if _, err = registry.Use().DeleteRepository(ctx, deleteInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().DeleteRepository(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	return
}
