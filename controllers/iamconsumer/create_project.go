package iamconsumer

import (
	cnt "ContainerRegistryManagement/constants"
	ecComm "ContainerRegistryManagement/modules/eventconsume/common"
	util "ContainerRegistryManagement/utility"
	"context"
	"encoding/base64"
	"encoding/json"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	iamPB "pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func UnmarshalCreateProject(input *ecComm.Data) (output *iamPB.ProjectInfo) {
	output = &iamPB.ProjectInfo{}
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

/*
CreateProject 負責將指定的 Project 創建

發出事件：
 1. CreateProject
*/
func CreateProject(ctx context.Context, input *iamPB.ProjectInfo, message *ecComm.Data) {
	requestID := util.MustGetContextRequestID(ctx)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
	})

	projectID, err := util.ExtractProjectExtraKey(input.Extra)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("extra", string(input.Extra)),
		).Error(err.Error())
		return
	}

	crmCIn := &pb.CreateRegistryInput{
		Name: func(pid string) (output string) {
			if pid == "" {
				return input.ID
			}
			return pid
		}(projectID),
		ProjectId:    input.ID,
		StorageLimit: mviper.GetInt64("containerregistrymanagement.scopes.default_registry_storage_limit"),
	}

	if _, err := crm.CreateRegistry(crmCIn, ctx); err != nil {
		if e, ok := tkErr.IsError(err); ok {
			// TODO: to be defined later
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.CreateRegistry(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", crmCIn),
		).Error(err.Error())
	}
}
