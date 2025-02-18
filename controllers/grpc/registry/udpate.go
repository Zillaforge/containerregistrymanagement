package registry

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

func (m *Method) UpdateRegistry(ctx context.Context, input *pb.UpdateRegistryInput) (output *pb.RegistryInfo, err error) {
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

	if input.StorageLimit == -1 || input.StorageLimit > 0 {
		uRegistryIn := &common.UpdateRegistryInput{
			Name:     input.Name,
			IsPublic: input.IsPublic,
			UpdateData: common.UpdateQuotaInfo{
				StorageLimit: input.StorageLimit,
			},
		}
		_, uRegistryErr := registry.Use().UpdateRegistry(ctx, uRegistryIn)
		if e, ok := tkErr.IsError(uRegistryErr); ok {
			switch e.Code() {
			case cnt.ModuleNonSuccessStatusErrCode:
				err = tkErr.New(crmCnt.GRPCStatusCodeIsNotSuccessfulErr)
				return nil, err
			}
			zap.L().With(
				zap.String(cnt.GRPC, "registry.Use().UpdateRegistry(...)"),
				zap.Any(cnt.RequestID, requestID),
				zap.Any("input", uRegistryIn),
			).Error(uRegistryErr.Error())
			err = tkErr.New(crmCnt.GRPCInternalServerErr).WithInner(err)
			return
		}
	}
	output, err = m.GetRegistry(ctx, &pb.GetRegistryInput{Name: input.Name})
	return
}
