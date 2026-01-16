package user

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// UpdateRepositoryInput ...
	UpdateRepositoryInput struct {
		ProjectID    string `json:"-"`
		RegistryName string `json:"-"`
		Name         string `json:"-"`
		Description  string `json:"description"`
		_            struct{}
	}
	// UpdateRepositoryOutput ...
	UpdateRepositoryOutput struct {
		Repository
		_ struct{}
	}
)

func UpdateRepository(c *gin.Context) {
	var (
		input = &UpdateRepositoryInput{
			ProjectID:    c.Param(cnt.ParamProjectID),
			RegistryName: c.GetString(cnt.CtxRegistry),
		}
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

	input.Name, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))

	updateRepositoryInput := &pb.UpdateRepositoryInput{
		RegistryName: input.RegistryName,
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
	output.ProjectId = input.ProjectID
	util.ResponseWithType(c, statusCode, output)
}
