package api

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/containerregistrymanagementclient/constants"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// GetRegistryInput ...
	VerifyRegistryInput struct {
		ProjectID    string
		RegistryName string
		Public       bool
		_            struct{}
	}
)

func VerifyRegistry(c *gin.Context) {
	var (
		input      = &VerifyRegistryInput{}
		err        error
		requestID      = util.MustGetContextRequestID(c)
		funcName       = tkUtils.NameOfFunction().Name()
		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	input.ProjectID = c.Param(cnt.ParamProjectID)

	projectID, err := api.RetrieveProject(c, input.ProjectID)
	if err != nil {
		statusCode = http.StatusInternalServerError
		util.ResponseWithType(c, statusCode, err)
		return
	}

	getRegistryInput := &pb.GetRegistryInput{
		Name:      projectID,
		ProjectId: input.ProjectID,
	}
	getRegistryOutput, getRegistryErr := crm.GetRegistry(getRegistryInput, c)
	if getRegistryErr != nil {
		if e, ok := tkErr.IsError(getRegistryErr); ok {
			switch e.Code() {
			case cCnt.GRPCStatusCodeIsNotSuccessfulErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidRegistryNotFoundErr)
				util.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.GetRegistry(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getRegistryInput),
		).Error(getRegistryErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	input.Public = getRegistryOutput.Public
	input.RegistryName = getRegistryInput.Name

	c.Set(cnt.CtxIsPublicRegistry, input.Public)
	c.Set(cnt.CtxRegistry, input.RegistryName)
	c.Next()
}
