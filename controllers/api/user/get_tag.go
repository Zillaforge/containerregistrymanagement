package user

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/controllers/api"
	util "ContainerRegistryManagement/utility"
	"fmt"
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
	// GetTagInput
	GetTagInput struct {
		ProjectID      string
		RepositoryName string
		TagName        string
		_              struct{}
	}

	// GetTagOutput
	GetTagOutput struct {
		Digest            string `json:"digest,omitempty"`
		ExtraAttrs        []byte `json:"extraAttrs,omitempty"`
		ManifestMediaType string `json:"manifestMediaType,omitempty"`
		MediaType         string `json:"mediaType,omitempty"`
		Size              int64  `json:"size,omitempty"`
		Type              string `json:"type,omitempty"`
		Name              string `json:"name,omitempty"`
		PullAt            string `json:"pullAt,omitempty"`
		PushAt            string `json:"pushAt,omitempty"`
		_                 struct{}
	}
)

func GetTag(c *gin.Context) {
	var (
		input      = &GetTagInput{}
		output     = &GetTagOutput{}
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

	input.RepositoryName, _ = url.PathUnescape(c.Param(cnt.ParamRepositoryName))
	input.TagName = c.Param(cnt.ParamTagName)

	listTagsInput := &pb.ListTagsInput{
		ListInput: &pb.ListInput{
			Limit:  1,
			Offset: 0,
			Where:  []string{fmt.Sprintf("tags=%s", input.TagName)},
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
	if listTagsInputOutput.TotalCount != 0 {
		output = &GetTagOutput{
			Digest:            listTagsInputOutput.Data[0].Digest,
			ExtraAttrs:        listTagsInputOutput.Data[0].ExtraAttrs,
			ManifestMediaType: listTagsInputOutput.Data[0].ManifestMediaType,
			MediaType:         listTagsInputOutput.Data[0].MediaType,
			Size:              listTagsInputOutput.Data[0].Size,
			Type:              listTagsInputOutput.Data[0].Type,
			Name:              listTagsInputOutput.Data[0].Name,
			PullAt:            listTagsInputOutput.Data[0].PullTime,
			PushAt:            listTagsInputOutput.Data[0].PushTime,
		}
	}
	util.ResponseWithType(c, statusCode, output)
}
