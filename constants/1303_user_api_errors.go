package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 13030000: User API
	UserAPIInternalServerErrCode       = 13030000
	UserAPIInternalServerErrMsg        = "internal server error"
	UserAPISenderMalformedInputErrCode = 13030001
	UserAPISenderMalformedInputErrMsg  = "input format is invalid (%s)"
	UserAPIRouterPathNotFoundErrCode   = 13030002
	UserAPIRouterPathNotFoundErrMsg    = "router path not found"
)

var (
	// 13030000(internal server error)
	UserAPIInternalServerErr = tkErr.Error(UserAPIInternalServerErrCode, UserAPIInternalServerErrMsg)
	// 13030001(input format is invalid)
	UserAPISenderMalformedInputErr = tkErr.Error(UserAPISenderMalformedInputErrCode, UserAPISenderMalformedInputErrMsg)
	// 13030002(router path not found)
	UserAPIRouterPathNotFoundErr = tkErr.Error(UserAPIRouterPathNotFoundErrCode, UserAPIRouterPathNotFoundErrMsg)
)
