package jobscheduler

import (
	auth "ContainerRegistryManagement/authentication"
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	util "ContainerRegistryManagement/utility"
	"context"
	"slices"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	iamPB "pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func SyncProjects() {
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

	crmLIn := &pb.ListInput{Limit: -1}
	crmLOut, err := crm.ListRegistries(crmLIn, ctx)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			// TODO: to be defined later
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.ListRegistries(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", crmLIn),
		).Error(err.Error())
		return
	}
	// new 需要新增的Registry
	// obsolete需要刪除的Registry
	var new, obsolete = []*iamPB.ProjectInfo{}, []*pb.RegistryInfo{}
	// 辨識需要被新增的
	for _, registry := range crmLOut.Data {
		checked := false
		for _, project := range authLOut.Projects {
			if registry.Name == extractProject(ctx, project.ID, project.Extra) {
				checked = true
				break
			}
		}
		if !checked {
			obsolete = append(obsolete, registry)
		}
	}
	// 辨識需要被刪除的
	for _, project := range authLOut.Projects {
		checked := false
		for _, registry := range crmLOut.Data {
			if extractProject(ctx, project.ID, project.Extra) == registry.Name {
				checked = true
				break
			}
		}
		if !checked {
			new = append(new, project)
		}
	}

	zap.L().With(
		zap.String(cnt.RequestID, requestID),
		zap.Int("newRegistryCount", len(new)),
		zap.Int("obsoleteRegistryCount", len(obsolete)),
	).Info("received IAM event SyncProjects")

	// 執行新增Registry
	for _, nRegistry := range new {
		crmCIn := &pb.CreateRegistryInput{
			Name:         extractProject(ctx, nRegistry.ID, nRegistry.Extra),
			ProjectId:    nRegistry.ID,
			StorageLimit: mviper.GetInt64("containerregistrymanagement.scopes.default_registry_storage_limit"),
		}
		if _, err := crm.CreateRegistry(crmCIn, ctx); err != nil {
			if e, ok := tkErr.IsError(err); ok {
				// TODO: to be defined later
				switch e.Code() {
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "crm.DeleteRegistry(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", crmCIn),
			).Error(err.Error())
			continue
		}
	}
	// 執行刪除Registry
	for _, oRegistry := range obsolete {

		if slices.Contains(mviper.GetStringSlice("image_registry.static_registries"), oRegistry.Name) {
			continue
		}
		crmDIn := &pb.DeleteRegistryInput{
			Name: oRegistry.Name,
			// ProjectId: , 沒有ProjectId資料，故由Scheduler來刪除
		}
		if err := crm.DeleteRegistry(crmDIn, ctx); err != nil {
			if e, ok := tkErr.IsError(err); ok {
				// TODO: to be defined later
				switch e.Code() {
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "crm.DeleteRegistry(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", crmDIn),
			).Error(err.Error())
		}
		continue
	}
}

func extractProject(ctx context.Context, projectId string, extra []byte) string {
	requestID := util.MustGetContextRequestID(ctx)
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"runTime": time.Now().Format(time.RFC3339),
	})
	projectID, err := util.ExtractProjectExtraKey(extra)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("extra", string(extra)),
		).Error(err.Error())
		return projectId
	}
	if projectID == "" {
		return projectId
	}
	return projectID
}
