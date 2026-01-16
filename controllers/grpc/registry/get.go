package registry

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

func (m *Method) GetRegistry(ctx context.Context, input *pb.GetRegistryInput) (output *pb.RegistryInfo, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	output = &pb.RegistryInfo{}
	getRegistryInput := &common.GetRegistryInput{
		Name: input.Name,
	}
	getRegistryOutput, err := registry.Use().GetRegistry(ctx, getRegistryInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.ModuleNonSuccessStatusErrCode:
				return nil, tkErr.New(crmCnt.GRPCStatusCodeIsNotSuccessfulErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "registry.Use().GetRegistry(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", getRegistryInput),
		).Error(err.Error())
		return nil, tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
	}

	output = m.registry2pb(&getRegistryOutput.RegistryInfo)
	return output, nil
}
