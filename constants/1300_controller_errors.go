package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	ControllerInternalServerErrCode = 13000000
	ControllerInternalServerErrMsg  = "internal server error"
	ControllerProjectExtraKeyNotFoundErrCode = 13000001
	ControllerProjectExtraKeyNotFoundErrMsg  = "project extra key not found"
)

var (
	ControllerInternalServerErr = tkErr.Error(ControllerInternalServerErrCode, ControllerInternalServerErrMsg)
	ControllerProjectExtraKeyNotFoundErr = tkErr.Error(ControllerProjectExtraKeyNotFoundErrCode, ControllerProjectExtraKeyNotFoundErrMsg)
)
