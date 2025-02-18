package api

import (
	"context"

	auth "ContainerRegistryManagement/authentication"
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	util "ContainerRegistryManagement/utility"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func RetrieveProject(ctx context.Context, projectID string) (output string, err error) {
	var (
		requestID = ctx.Value(tracer.RequestID).(string)
		funcName  = tkUtils.NameOfFunction().Name()
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  projectID,
		"output": output,
		"err":    &err,
	})

	getProjectInput := &authComm.GetProjectInput{
		ProjectID: projectID,
	}
	getProjectOutput, getProjectErr := auth.Use().GetProject(ctx, getProjectInput)
	if getProjectErr != nil {
		err = getProjectErr
		zap.L().With(
			zap.String(cnt.Controller, "auth.Use().GetProject(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getProjectInput),
		).Error(err.Error())
		return "", tkErr.New(cnt.ControllerInternalServerErr)
	}

	extractProjectID, extractProjectIDErr := util.ExtractProjectExtraKey(getProjectOutput.Project.Extra)
	if extractProjectIDErr != nil {
		err = extractProjectIDErr
		if e, ok := tkErr.IsError(extractProjectIDErr); ok {
			switch e.Code() {
			case cnt.ControllerProjectExtraKeyNotFoundErrCode:
				return "", tkErr.New(cnt.ControllerProjectExtraKeyNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "util.ExtractProjectExtraKey(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("extra", string(getProjectOutput.Project.Extra)),
		).Error(err.Error())
		return "", tkErr.New(cnt.ControllerInternalServerErr)
	}

	if extractProjectID == "" {
		output = projectID
		return projectID, nil
	}

	output = extractProjectID
	return extractProjectID, nil
}
