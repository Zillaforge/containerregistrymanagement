package iamconsumer

import (
	cnt "ContainerRegistryManagement/constants"
	ecComm "ContainerRegistryManagement/modules/eventconsume/common"
	util "ContainerRegistryManagement/utility"
	"context"
	"encoding/base64"
	"encoding/json"

	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	iamPB "github.com/Zillaforge/pegasusiamclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func UnmarshalSyncProjects(input *ecComm.Data) (output *iamPB.ListProjectOutput) {
	output = &iamPB.ListProjectOutput{}
	if input.Request != nil {
		switch v := input.Request.(type) {
		case string:
			// 暫時只支援 gRPC EventPublish 記錄 EventLog
			decodedData, _ := base64.StdEncoding.DecodeString(v)
			json.Unmarshal(decodedData, output)
			// logger.Use().Info(fmt.Sprintf("%s | %s | %s | %s",
			// 	input.Metadata[tracer.RequestID],
			// 	"FromIAM",
			// 	input.Action,
			// 	decodedData,
			// ))
		}
	}
	return output
}

func SyncProjects(ctx context.Context, input *iamPB.ListProjectOutput, message *ecComm.Data) {
	requestID := util.MustGetContextRequestID(ctx)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
	})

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
	}
	// new 需要新增的Registry
	// obsolete需要刪除的Registry
	var new, obsolete = []*iamPB.ProjectInfo{}, []*pb.RegistryInfo{}
	// 辨識需要被刪除的
	for _, registry := range crmLOut.Data {
		checked := false
		for _, project := range input.Data {
			var registryName string
			projectID, err := util.ExtractProjectExtraKey(project.Extra)
			if err != nil {
				zap.L().With(
					zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("extra", string(project.Extra)),
				).Error(err.Error())
				break
			}
			registryName = func(pid string) (output string) {
				if pid == "" {
					return project.ID
				}
				return pid
			}(projectID)
			if registry.Name == registryName {
				checked = true
				break
			}
		}
		if !checked {
			obsolete = append(obsolete, registry)
		}
	}
	// 辨識需要被新增的
	for _, project := range input.Data {
		checked := false
		projectID, err := util.ExtractProjectExtraKey(project.Extra)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("extra", string(project.Extra)),
			).Error(err.Error())
			break
		}
		projectID = func(pid string) (output string) {
			if pid == "" {
				return project.ID
			}
			return pid
		}(projectID)
		for _, registry := range crmLOut.Data {
			if projectID == registry.Name {
				project.ID = projectID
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
			Name:         nRegistry.ID,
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
		}
	}
	// 執行刪除Registry
	for _, oRegistry := range obsolete {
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
	}
}
