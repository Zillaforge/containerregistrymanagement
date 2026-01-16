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

func (m *Method) ListRepositories(ctx context.Context, input *pb.ListRepositoriesInput) (output *pb.ListRepositoriesOutput, err error) {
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

	if input.ListInput == nil {
		input.ListInput = &pb.ListInput{
			Limit:  10,
			Offset: 0,
		}
	}
	var limit int32 = 100
	if input.ListInput.Limit != 0 {
		limit = input.ListInput.Limit
	}
	output = &pb.ListRepositoriesOutput{}
	listInput := &common.ListRepositoriesInput{
		Pagination: common.Pagination{
			Limit:  limit,
			Offset: input.ListInput.Offset,
		},
		RegistryName: input.RegistryName,
	}
	listOutput, err := registry.Use().ListRepositories(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().ListRepositories(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	for _, repo := range listOutput.Repositories {
		output.Data = append(output.Data, m.module2pb(&repo))
	}

	output.TotalCount = int32(listOutput.TotalCount)

	return
}
