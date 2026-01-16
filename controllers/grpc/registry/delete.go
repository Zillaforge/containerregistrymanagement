package registry

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/grpc"
	mReg "ContainerRegistryManagement/modules/registry"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) DeleteRegistry(ctx context.Context, input *pb.DeleteRegistryInput) (output *emptypb.Empty, err error) {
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

	// 刪除 Harbor Project
	mRgRIn := &hComm.DeleteRegistryInput{
		Name: input.Name,
	}
	if _, err = mReg.Use().DeleteRegistry(ctx, mRgRIn); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "mReg.Use().DeleteRegistry(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", mRgRIn),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr)
		return
	}

	// 沒有刪除的userGroup由 Scheduler進行刪除
	if input.ProjectId != "" {
		// 刪除Harbor userGroups
		mRgGIn := &hComm.DeleteGroupInput{
			Name: input.ProjectId,
		}
		if _, err = mReg.Use().DeleteGroup(ctx, mRgGIn); err != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "mReg.Use().DeleteGroup(...)"),
				zap.Any(cnt.RequestID, requestID),
				zap.Any("input", mRgGIn),
			).Error(err.Error())
			err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
			return
		}
	}

	output = grpc.EmptyPb
	return
}
