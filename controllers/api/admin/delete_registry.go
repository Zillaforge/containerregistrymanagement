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
	// DeleteRegistryInput
	DeleteRegistryInput struct {
		ProjectID string
		_         struct{}
	}
)

func DeleteRegistry(c *gin.Context) {
	var (
		input      = &DeleteRegistryInput{}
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
	deleteRegistriesInput := &pb.DeleteRegistryInput{
		ProjectId: input.ProjectID,
		Name:      projectID,
	}
	if deleteRegistriesErr := crm.DeleteRegistry(deleteRegistriesInput, c); deleteRegistriesErr != nil {
		if e, ok := tkErr.IsError(deleteRegistriesErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.DeleteRegistry(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteRegistriesInput),
		).Error(deleteRegistriesErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	util.ResponseWithType(c, statusCode, nil)
}
