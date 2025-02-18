package user

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// GetRegistryInput ...
	GetRegistryInput struct {
		ProjectID string
		_         struct{}
	}
	// GetRegistryOutput ...
	GetRegistryOutput struct {
		Name         string `json:"name"`
		RepoCount    int64  `json:"repoCount"`
		StorageLimit int64  `json:"storageLimit"`
		StorageUsed  int64  `json:"storageUsed"`
		_            struct{}
	}
)

func GetRegistry(c *gin.Context) {
	var (
		input      = &GetRegistryInput{}
		output     = &GetRegistryOutput{}
		err        error
		requestID      = util.MustGetContextRequestID(c)
		funcName       = tkUtils.NameOfFunction().Name()
		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	projectID, err := api.RetrieveProject(c, c.Param(cnt.ParamProjectID))
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}

	getRegistryInput := &pb.GetRegistryInput{
		Name:      projectID,
		ProjectId: input.ProjectID,
	}
	getRegistryOutput, getRegistryErr := crm.GetRegistry(getRegistryInput, c)
	if getRegistryErr != nil {
		if e, ok := tkErr.IsError(getRegistryErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.GetRegistry(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getRegistryInput),
		).Error(getRegistryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.Name = getRegistryOutput.Name
	output.RepoCount = getRegistryOutput.RepoCount
	output.StorageLimit = getRegistryOutput.StorageLimit
	output.StorageUsed = getRegistryOutput.StorageUsed
	util.ResponseWithType(c, statusCode, output)
}
