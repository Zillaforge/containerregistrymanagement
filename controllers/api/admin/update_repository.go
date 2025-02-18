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
	// UpdateRepositoryInput ...
	UpdateRepositoryInput struct {
		ProjectID   string
		Name        string
		Description string `json:"description"`
		_           struct{}
	}
	// UpdateRepositoryOutput ...
	UpdateRepositoryOutput struct {
		Repository
		_ struct{}
	}
)

func UpdateRepository(c *gin.Context) {
	var (
		input      = &UpdateRepositoryInput{}
		output     = &UpdateRepositoryOutput{}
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

	if shouldBindJSONErr := c.ShouldBindJSON(input); shouldBindJSONErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(shouldBindJSONErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(err)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	projectID, err := api.RetrieveProject(c, c.Param(cnt.ParamProjectID))
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}

	input.Name, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))

	updateRepositoryInput := &pb.UpdateRepositoryInput{
		RegistryName: projectID,
		Name:         input.Name,
		Description:  input.Description,
	}
	updateRepositoryOutput, updateRepositoryErr := crm.UpdateRepository(updateRepositoryInput, c)
	if updateRepositoryErr != nil {
		if e, ok := tkErr.IsError(updateRepositoryErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.UpdateRepository(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateRepositoryInput),
		).Error(updateRepositoryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.ExtractByProto(c, updateRepositoryOutput)
	util.ResponseWithType(c, statusCode, output)
}
