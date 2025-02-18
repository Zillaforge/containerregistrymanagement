package admin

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
	// ListRepositoriesInput ...
	ListRepositoriesInput struct {
		ProjectID string
		pagination
		_ struct{}
	}
	// ListRepositoriesOutput ...
	ListRepositoriesOutput struct {
		Repositories []Repository `json:"repositories"`
		Total        int          `json:"total"`
		_            struct{}
	}
)

func ListRepositories(c *gin.Context) {
	var (
		input      = &ListRepositoriesInput{}
		output     = &ListRepositoriesOutput{}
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

	if shouldBindQueryErr := c.ShouldBindQuery(input); err != nil {
		if e, ok := tkErr.IsError(api.Malformed(shouldBindQueryErr)); ok {
			switch e.Code() {
			case cnt.AdminAPISenderMalformedInputErrCode:
				statusCode = http.StatusBadRequest
				util.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	projectID, err := api.RetrieveProject(c, c.Param(cnt.ParamProjectID))
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}
	
	listRepositoriesInput := &pb.ListRepositoriesInput{
		ListInput: &pb.ListInput{
			Limit:  int32(input.Limit),
			Offset: int32(input.Offset),
		},
		RegistryName: projectID,
	}
	listRepositoriesOutput, listRepositoriesErr := crm.ListRepositories(listRepositoriesInput, c)
	if listRepositoriesErr != nil {
		if e, ok := tkErr.IsError(listRepositoriesErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.ListRepositories(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listRepositoriesInput),
		).Error(listRepositoriesErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.Repositories = []Repository{}
	output.Total = int(listRepositoriesOutput.TotalCount)
	for _, repository := range listRepositoriesOutput.Data {
		r := Repository{}
		r.ExtractByProto(c, repository)
		output.Repositories = append(output.Repositories, r)
	}
	util.ResponseWithType(c, statusCode, output)
}
