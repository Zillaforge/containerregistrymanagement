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
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func UnmarshalDeleteProject(input *ecComm.Data) (output *iamPB.ProjectID) {
	output = &iamPB.ProjectID{}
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
DeleteProject 負責將指定的 Project 移除

發出事件：
 1. DeleteProject
*/
func DeleteProject(ctx context.Context, input *iamPB.ProjectID, message *ecComm.Data) {
	//TODO Delete trust cloud registry
	requestID := util.MustGetContextRequestID(ctx)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
	})

	metadata := message.Metadata["EPMetaDeleteProject"]

	decodData, err := base64.RawStdEncoding.DecodeString(metadata)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "base64.StdEncoding.DecodeString(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("data", message.Metadata["EPMetaDeleteProject"]),
		).Error(err.Error())
		return
	}
	var projectMeta iamPB.DeleteProjectMeta

	err = json.Unmarshal(decodData, &projectMeta)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("data", message.Metadata["EPMetaDeleteProject"]),
		).Error(err.Error())
		return
	}

	projectID, err := util.ExtractProjectExtraKey(projectMeta.ProjectInfo.Extra)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("extra", string(projectMeta.ProjectInfo.Extra)),
		).Error(err.Error())
		return
	}

	crmDIn := &pb.DeleteRegistryInput{
		Name: func(pid string) (output string) {
			if pid == "" {
				return input.ID
			}
			return pid
		}(projectID),
		ProjectId: input.ID,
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
