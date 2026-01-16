package admin

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// GetRepositoryInput ...
	GetRepositoryInput struct {
		ProjectID string
		Name      string
		_         struct{}
	}
	// GetRepositoryOutput ...
	GetRepositoryOutput struct {
		Repository
		_ struct{}
	}
)

func GetRepository(c *gin.Context) {
	var (
		input      = &GetRepositoryInput{}
		output     = &GetRepositoryOutput{}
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

	input.Name = c.Param(cnt.ParamRepositoryName)
	getRepositoryInput := &pb.GetRepositoryInput{
		RegistryName: projectID,
		Name:         input.Name,
	}
	getRepositoryOutput, getRepositoryErr := crm.GetRepository(getRepositoryInput, c)
	if getRepositoryErr != nil {
		if e, ok := tkErr.IsError(getRepositoryErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.GetRepository(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getRepositoryInput),
		).Error(getRepositoryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.ExtractByProto(c, getRepositoryOutput)
	util.ResponseWithType(c, statusCode, output)

}
