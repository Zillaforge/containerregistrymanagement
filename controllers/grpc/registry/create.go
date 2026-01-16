package registry

import (
	cnt "ContainerRegistryManagement/constants"
	mReg "ContainerRegistryManagement/modules/registry"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) CreateRegistry(ctx context.Context, input *pb.CreateRegistryInput) (output *pb.RegistryInfo, err error) {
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

	setFalse := false
	// 創建Harbor專案
	mRgCIn := &hComm.CreateRegistryInput{
		Name:         input.Name,
		IsPublic:     &setFalse,
		StorageLimit: input.StorageLimit,
	}
	mRgOut, err := mReg.Use().CreateRegistry(ctx, mRgCIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "mReg.Use().CreateRegistry(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", mRgCIn),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr)
		return
	}

	// 創建Harbor userGroup
	mRgGIn := &hComm.CreateGroupInput{
		Name:      input.ProjectId,
		ProjectDN: fmt.Sprintf("cn=%s,ou=projects,dc=cloud-infra,dc=asus,dc=com,dc=tw", input.ProjectId),
	}
	_, err = mReg.Use().CreateGroup(ctx, mRgGIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "mReg.Use().CreateGroup(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", mRgGIn),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	// 把userGroup加入到專案
	mRgMIn := &hComm.CreateMemberInput{
		RegistryName: input.Name,
		GroupName:    input.ProjectId,
	}
	_, err = mReg.Use().CreateMember(ctx, mRgMIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "mReg.Use().CreateMember(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", mRgCIn),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	output = m.registry2pb(&mRgOut.RegistryInfo)
	return
}
