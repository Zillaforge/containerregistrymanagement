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
	// UpdateRepositoryInput ...
	UpdateRegistryInput struct {
		Name         string
		IsPublic     *bool `json:"is_public"`
		StorageLimit int64 `json:"storageLimit"`
		_            struct{}
	}
	// UpdateRepositoryOutput ...
	UpdateRegistryOutput struct {
		Registry
		_ struct{}
	}
)

func UpdateRegistry(c *gin.Context) {
	var (
		input      = &UpdateRegistryInput{}
		output     = &UpdateRegistryOutput{}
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

	if err = c.ShouldBindJSON(input); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(err.Error())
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

	updateRegistryInput := &pb.UpdateRegistryInput{
		Name:         projectID,
		IsPublic:     input.IsPublic,
		StorageLimit: input.StorageLimit,
	}

	updateRegistryOutput, err := crm.UpdateRegistry(updateRegistryInput, c)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.UpdateRegistry(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateRegistryInput),
		).Error(err.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	output.ExtractByProto(c, updateRegistryOutput)
	util.ResponseWithType(c, statusCode, output)
}
