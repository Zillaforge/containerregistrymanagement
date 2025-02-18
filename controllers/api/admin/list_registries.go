package admin

import (
	cnt "ContainerRegistryManagement/constants"
	util "ContainerRegistryManagement/utility"
	"net/http"

	"ContainerRegistryManagement/controllers/api"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// ListRegistriesInput
	ListRegistriesInput struct {
		pagination
		_ struct{}
	}

	// ListRegistriesOutput
	ListRegistriesOutput struct {
		Registries []Registry `json:"registries"`
		Total      int        `json:"total"`
		_          struct{}
	}
)

func ListRegistries(c *gin.Context) {
	var (
		input      = &ListRegistriesInput{}
		output     = &ListRegistriesOutput{}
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
	listRegistriesInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
	}
	listRegistriesOutput, listRegistriesErr := crm.ListRegistries(listRegistriesInput, c)
	if listRegistriesErr != nil {
		if e, ok := tkErr.IsError(listRegistriesErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.ListRegistries(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listRegistriesInput),
		).Error(listRegistriesErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.Registries = []Registry{}
	output.Total = int(listRegistriesOutput.Count)
	for _, registry := range listRegistriesOutput.Data {
		r := Registry{}
		r.ExtractByProto(c, registry)
		output.Registries = append(output.Registries, r)
	}
	util.ResponseWithType(c, statusCode, output)
}
