package user

import (
	auth "ContainerRegistryManagement/authentication"
	"ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	util "ContainerRegistryManagement/utility"
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/containerregistrymanagementclient/crm"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// ListPublicRepositoriesInput
	ListPublicRepositoriesInput struct {
		_ struct{}
	}

	// ListPublicRepositoriesOutput
	ListPublicRepositoriesOutput struct {
		Repositories []Repository `json:"repositories"`
		Total        int          `json:"total"`
		_            struct{}
	}
)

func ListPublicRepositories(c *gin.Context) {
	var (
		input  = &ListPublicRepositoriesInput{}
		output = &ListPublicRepositoriesOutput{
			Total:        0,
			Repositories: []Repository{},
		}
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

	listRegistriesInput := &pb.ListInput{
		Where:  []string{fmt.Sprintf("public=%s", "true")},
		Limit:  -1,
		Offset: 0,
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

	for _, registry := range listRegistriesOutput.Data {
		if slices.Contains(mviper.GetStringSlice("image_registry.skip_public_registries"), registry.Name) {
			continue
		}

		listRepositoriesInput := &pb.ListRepositoriesInput{
			ListInput: &pb.ListInput{
				Limit:  -1,
				Offset: 0,
			},
			RegistryName: registry.Name,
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
		for _, repository := range listRepositoriesOutput.Data {
			r := Repository{
				ProjectId: retrieveProject(c, registry.Name),
			}
			r.ExtractByProto(c, repository)
			output.Repositories = append(output.Repositories, r)
		}
		output.Total += int(listRepositoriesOutput.TotalCount)
	}
	util.ResponseWithType(c, statusCode, output)
}

func retrieveProject(c *gin.Context, registryName string) (projectId string) {
	var (
		requestID = c.Value(tracer.RequestID).(string)
		funcName  = tkUtils.NameOfFunction().Name()
	)

	ctx, f := tracer.StartWithContext(c, funcName)
	defer f(tracer.Attributes{
		"registryName": registryName,
		"output":       projectId,
	})
	projectExtraKey := mviper.GetString("containerregistrymanagement.scopes.project_extra_key")
	if projectExtraKey == "" {
		return registryName
	}

	getProjectByExtraIn := &common.GetProjectByExtraInput{
		Key:   projectExtraKey,
		Value: registryName,
	}
	getProjectByExtraOut, err := auth.Use().GetProjectByExtra(ctx, getProjectByExtraIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, " auth.Use().GetProjectByExtra(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getProjectByExtraIn),
		).Error(err.Error())
		return ""
	}
	return getProjectByExtraOut.ID
}
