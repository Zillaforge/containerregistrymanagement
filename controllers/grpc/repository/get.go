package repository

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	crmCnt "pegasus-cloud.com/aes/containerregistrymanagementclient/constants"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (m *Method) GetRepository(ctx context.Context, input *pb.GetRepositoryInput) (output *pb.RepositoryInfo, err error) {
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

	output = &pb.RepositoryInfo{}
	getInput := &common.GetRepositoryInput{
		RegistryName: input.RegistryName,
		Name:         input.Name,
	}
	repository, err := registry.Use().GetRepository(ctx, getInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().GetRepository(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(err.Error())
		err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
		return
	}

	output = m.module2pb(&repository.RepositoryInfo)

	return
}
