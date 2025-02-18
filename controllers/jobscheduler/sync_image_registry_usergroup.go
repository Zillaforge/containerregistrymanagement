package jobscheduler

import (
	auth "ContainerRegistryManagement/authentication"
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	mReg "ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/modules/registry/common"
	util "ContainerRegistryManagement/utility"
	"fmt"
	"time"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func SyncImageRegistryUserGroup() {
	ctx := tracer.StartEntryContext(tracer.EmptyRequestID)
	requestID := util.MustGetContextRequestID(ctx)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"runTime": time.Now().Format(time.RFC3339),
	})

	authLIn := &authComm.ListProjectsInput{Limit: -1}
	authLOut, err := auth.Use().ListProjects(ctx, authLIn)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			// TODO: to be defined later
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "auth.Use().ListProjects(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", authLIn),
		).Error(err.Error())
		return
	}

	mIRIn := &common.ListGroupsInput{}
	mIROut, err := mReg.Use().ListGroups(ctx, mIRIn)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			// TODO: to be defined later
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "mReg.Use().ListGroups(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", mIRIn),
		).Error(err.Error())
		return
	}

	// new 需要新增的Registry
	// obsolete需要刪除的Registry
	var new, obsolete = []string{}, []string{}

	// 辨識需要被新增的
	for _, p := range authLOut.Projects {
		checked := false
		for _, g := range mIROut.Groups {
			if g.Name == p.ID {
				checked = true
				break
			}
		}
		if !checked {
			new = append(new, p.ID)
		}
	}

	// 辨識需要被刪除的
	for _, g := range mIROut.Groups {
		checked := false
		for _, p := range authLOut.Projects {
			if g.Name == p.ID {
				checked = true
				break
			}
		}
		if !checked {
			obsolete = append(obsolete, g.Name)
		}
	}

	zap.L().With(
		zap.String(cnt.RequestID, requestID),
		zap.Int("newGroupCount", len(new)),
		zap.Int("obsoleteGroupCount", len(obsolete)),
	).Info("sync image registry usergroups")

	// 執行新增Group
	for _, id := range new {
		mIRIn := &common.CreateGroupInput{
			Name:      id,
			ProjectDN: fmt.Sprintf("cn=%s,ou=projects,dc=cloud-infra,dc=asus,dc=com,dc=tw", id),
		}
		if _, err := mReg.Use().CreateGroup(ctx, mIRIn); err != nil {
			if e, ok := tkErr.IsError(err); ok {
				// TODO: to be defined later
				switch e.Code() {
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "mReg.Use().CreateGroup(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", mIRIn),
			).Error(err.Error())
			continue
		}
	}

	// 執行刪除Group
	for _, name := range obsolete {
		mIRIn := &common.DeleteGroupInput{
			Name: name,
		}
		if _, err := mReg.Use().DeleteGroup(ctx, mIRIn); err != nil {
			if e, ok := tkErr.IsError(err); ok {
				// TODO: to be defined later
				switch e.Code() {
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "mReg.Use().DeleteGroup(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", mIRIn),
			).Error(err.Error())
			continue
		}
	}

}
