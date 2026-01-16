package api

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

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
	// VerifyRepositoryInput ...
	VerifyRepositoryInput struct {
		ProjectID string
		Name      string
		_         struct{}
	}
)

func VerifyRepository(c *gin.Context) {
	var (
		input      = &VerifyRepositoryInput{}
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
	if _, getRepositoryErr := crm.GetRepository(getRepositoryInput, c); getRepositoryErr != nil {
		if e, ok := tkErr.IsError(getRepositoryErr); ok {
			switch e.Code() {
			case cCnt.GRPCStatusCodeIsNotSuccessfulErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidRepositoryNotFoundErr)
				util.ResponseWithType(c, statusCode, err)
				return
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
	c.Next()
}
