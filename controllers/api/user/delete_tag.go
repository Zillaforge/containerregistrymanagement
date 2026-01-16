package user

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// DeleteTagInput
	DeleteTagInput struct {
		ProjectID      string
		RepositoryName string
		Digest         string
		TagName        string
		_              struct{}
	}
)

func DeleteTag(c *gin.Context) {
	var (
		input      = &DeleteTagInput{}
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

	input.RepositoryName, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))
	input.TagName = c.Param(cnt.ParamTagName)

	deleteTagInput := &pb.DeleteTagInput{
		RegistryName:   projectID,
		RepositoryName: input.RepositoryName,
		Digest:         input.Digest,
		Name:           input.TagName,
	}
	if deleteTagErr := crm.DeleteTag(deleteTagInput, c); deleteTagErr != nil {
		if e, ok := tkErr.IsError(deleteTagErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "crm.ListTags(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteTagInput),
		).Error(deleteTagErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	util.ResponseWithType(c, statusCode, nil)
}
