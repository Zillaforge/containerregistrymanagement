package user

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	"ContainerRegistryManagement/utility"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// ListRepositoryTagsInput
	ListRepositoryTagsInput struct {
		RepositoryName string `form:"-"`
		ProjectID      string `form:"project-id"`
		_              struct{}
		pagination
	}

	// ListRepositoryTagsOutput
	ListRepositoryTagsOutput struct {
		Tags  []Tag `json:"tags"`
		Total int   `json:"total"`
		_     struct{}
	}
)

func ListRepositoryTags(c *gin.Context) {
	var (
		input      = &ListRepositoryTagsInput{}
		output     = &ListRepositoryTagsOutput{}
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
			case cnt.UserAPISenderMalformedInputErrCode:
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

	fullPath := c.Param(cnt.ParamRepositoryName)
	if !strings.HasSuffix(fullPath, "/tags") {
		err = tkErr.New(cnt.UserAPIRouterPathNotFoundErr)
		zap.L().With(
			zap.String(cnt.Controller, "strings.HasSuffix(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("s", cnt.ParamRepositoryName),
		).Error(err.Error())
		statusCode = http.StatusNotFound
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	repositoryPath := strings.TrimSuffix(fullPath, "/tags")
	repositoryName := strings.TrimPrefix(repositoryPath, "/")
	input.RepositoryName = repositoryName

	if input.ProjectID == "" {
		err = tkErr.New(cnt.UserAPISenderMalformedInputErr)
		zap.L().With(
			zap.String(cnt.Controller, "c.Query(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("c.Query", input.ProjectID),
		).Error(err.Error())
		statusCode = http.StatusBadRequest
		util.ResponseWithType(c, statusCode, err)
		return
	}
	retrieveProjectID, err := api.RetrieveProject(c, input.ProjectID)
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}
	listTagsInput := &pb.ListTagsInput{
		ListInput: &pb.ListInput{
			Limit:  int32(input.Limit),
			Offset: int32(input.Offset),
		},
		RegistryName:   retrieveProjectID,
		RepositoryName: input.RepositoryName,
	}
	listTagsInputOutput, listTagsErr := crm.ListTags(listTagsInput, c)
	if listTagsErr != nil {
		if e, ok := tkErr.IsError(listTagsErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.ListTags(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listTagsInput),
		).Error(listTagsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.Tags = []Tag{}
	output.Total = int(listTagsInputOutput.TotalCount)
	for _, tag := range listTagsInputOutput.Data {
		t := Tag{}
		t.ExtractByProto(c, tag)
		output.Tags = append(output.Tags, t)
	}
	util.ResponseWithType(c, statusCode, output)
}
