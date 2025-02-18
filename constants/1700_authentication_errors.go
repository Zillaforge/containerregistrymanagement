package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	AuthInternalServerErrCode     = 17000000
	AuthInternalServerErrMsg      = "internal server error"
	AuthUserNotFoundErrCode       = 17000001
	AuthUserNotFoundErrMsg        = "user not found"
	AuthIncorrectFormatErrCode    = 17000002
	AuthIncorrectFormatErrMsg     = "incorrect format of authentication"
	AuthPermissionDeniedErrCode   = 17000003
	AuthPermissionDeniedErrMsg    = "permission denied"
	AuthUserHasBeenFrozenErrCode  = 17000004
	AuthUserHasBeenFrozenErrMsg   = "the user has been frozen. please contact administrator"
	AuthMembershipNotFoundErrCode = 17000005
	AuthMembershipNotFoundErrMsg  = "membership not found"
	AuthProjectNotFoundErrCode    = 17000006
	AuthProjectNotFoundErrMsg     = "project not found"
)

var (
	// 17000000(internal server error)
	AuthInternalServerErr = tkErr.Error(AuthInternalServerErrCode, AuthInternalServerErrMsg)
	// 17000001(user not found)
	AuthUserNotFoundErr = tkErr.Error(AuthUserNotFoundErrCode, AuthUserNotFoundErrMsg)
	// 17000002(incorrect format of authentication)
	AuthIncorrectFormatErr = tkErr.Error(AuthIncorrectFormatErrCode, AuthIncorrectFormatErrMsg)
	// 17000003(permission denied)
	AuthPermissionDeniedErr = tkErr.Error(AuthPermissionDeniedErrCode, AuthPermissionDeniedErrMsg)
	// 17000004(user has been frozen)
	AuthUserHasBeenFrozenErr = tkErr.Error(AuthUserHasBeenFrozenErrCode, AuthUserHasBeenFrozenErrMsg)
	// 17000005(membership not found)
	AuthMembershipNotFoundErr = tkErr.Error(AuthMembershipNotFoundErrCode, AuthMembershipNotFoundErrMsg)
	// 17000006(project not found)
	AuthProjectNotFoundErr = tkErr.Error(AuthProjectNotFoundErrCode, AuthProjectNotFoundErrMsg)
)
