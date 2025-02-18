package user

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
	// GetRepositoryInput ...
	GetRepositoryInput struct {
		ProjectID string
		Name      string
		_         struct{}
	}
	// GetRepositoryOutput ...
	GetRepositoryOutput struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		ArtifactCount int32  `json:"artifactCount"`
		PullCount     int32  `json:"pullCount"`
		CreatedAt     string `json:"createdAt"`
		UpdatedAt     string `json:"updatedAt"`
		_             struct{}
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

	input.Name, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))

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
	output.Name = getRepositoryOutput.Name
	output.Description = getRepositoryOutput.Description
	output.ArtifactCount = getRepositoryOutput.ArtifactCount
	output.PullCount = getRepositoryOutput.PullCount
	output.CreatedAt = getRepositoryOutput.CreationTime
	output.UpdatedAt = getRepositoryOutput.UpdateTime
	util.ResponseWithType(c, statusCode, output)
}
