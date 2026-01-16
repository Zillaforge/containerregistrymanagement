package registry

import (
	cnt "ContainerRegistryManagement/constants"
	mReg "ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) ListRegistries(ctx context.Context, input *pb.ListInput) (output *pb.ListRegistriesOutput, err error) {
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
	mRgLIn := &common.ListRegistriesInput{
		Pagination: common.Pagination{
			Where:  input.Where,
			Limit:  input.Limit,
			Offset: input.Offset,
		},
	}
	mRgLOut, err := mReg.Use().ListRegistries(ctx, mRgLIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "mReg.Use().ListRegistries(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", mRgLIn),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	output = &pb.ListRegistriesOutput{
		Count: mRgLOut.TotalCount,
		Data:  make([]*pb.RegistryInfo, 0),
	}
	for _, r := range mRgLOut.Registries {
		output.Data = append(output.Data, m.registry2pb(&r))
	}
	return output, nil
}
