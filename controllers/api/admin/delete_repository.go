package admin

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// DeleteRepositoryInput ...
	DeleteRepositoryInput struct {
		ProjectID string
		Name      string
		_         struct{}
	}
)

func DeleteRepository(c *gin.Context) {
	var (
		input      = &DeleteRepositoryInput{}
		err        error
		requestID      = util.MustGetContextRequestID(c)
		funcName       = tkUtils.NameOfFunction().Name()
		statusCode int = http.StatusNoContent
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	projectID, err := api.RetrieveProject(c, c.Param(cnt.ParamProjectID))
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}

	input.Name, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))
	deleteRepositoryInput := &pb.DeleteRepositoryInput{
		RegistryName: projectID,
		Name:         input.Name,
	}
	if deleteRepositoryErr := crm.DeleteRepository(deleteRepositoryInput, c); deleteRepositoryErr != nil {
		if e, ok := tkErr.IsError(deleteRepositoryErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.DeleteRepository(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteRepositoryInput),
		).Error(deleteRepositoryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	util.ResponseWithType(c, statusCode, nil)
}
