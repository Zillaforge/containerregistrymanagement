package admin

import (
	cnt "ContainerRegistryManagement/constants"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

	"ContainerRegistryManagement/controllers/api"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// ListTagsInput
	ListTagsInput struct {
		ProjectID      string
		RepositoryName string
		pagination
		_ struct{}
	}

	// ListTagsOutput
	ListTagsOutput struct {
		Tags  []Tag `json:"tags"`
		Total int   `json:"total"`
		_     struct{}
	}
)

func ListTags(c *gin.Context) {
	var (
		input      = &ListTagsInput{}
		output     = &ListTagsOutput{}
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

	input.RepositoryName, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))

	listTagsInput := &pb.ListTagsInput{
		ListInput: &pb.ListInput{
			Limit:  int32(input.Limit),
			Offset: int32(input.Offset),
		},
		RegistryName:   projectID,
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
