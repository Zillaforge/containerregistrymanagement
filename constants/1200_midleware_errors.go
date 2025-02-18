package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	MidInternalServerErrorErrCode     = 12000000
	MidInternalServerErrorErrMsg      = "internal server error"
	MidPermissionDeniedErrCode        = 12000001
	MidPermissionDeniedErrMsg         = "permission denied"
	MidUnauthorizedErrCode            = 12000002
	MidUnauthorizedErrMsg             = "unauthorized"
	MidIncorrectFormatErrCode         = 12000003
	MidIncorrectFormatErrMsg          = "incorrect format of authentication"
	MidUserHasBeenFrozenErrCode       = 12000004
	MidUserHasBeenFrozenErrMsg        = "the user has been frozen, please contact administrator"
	MidMembershipHasBeenFrozenErrCode = 12000005
	MidMembershipHasBeenFrozenErrMsg  = "the membership has been frozen, please contact administrator"
	MidRegistryNotFoundErrCode        = 12000006
	MidRegistryNotFoundErrMsg         = "registry not found"
	MidRepositoryNotFoundErrCode      = 12000007
	MidRepositoryNotFoundErrMsg       = "repository not found"
	MidTagNotFoundErrCode             = 12000008
	MidTagNotFoundErrMsg              = "tag not found"
	MidTagInvalidTokenFormatCode      = 12000009
	MidTagInvalidTokenFormatMsg       = "invalid token format"
	MidUserNotFoundCode               = 12000010
	MidUserNotFoundMsg                = "user not found"
)

var (
	// 12000000(internal server error)
	MidInternalServerErrorErr = tkErr.Error(MidInternalServerErrorErrCode, MidInternalServerErrorErrMsg)
	// 12000001(permission denied)
	MidPermissionDeniedErr = tkErr.Error(MidPermissionDeniedErrCode, MidPermissionDeniedErrMsg)
	// 12000002(unauthorized)
	MidUnauthorizedErr = tkErr.Error(MidUnauthorizedErrCode, MidUnauthorizedErrMsg)
	// 12000003(incorrect format of authentication)
	MidIncorrectFormatErr = tkErr.Error(MidIncorrectFormatErrCode, MidIncorrectFormatErrMsg)
	// 12000004(user has been frozen)
	MidUserHasBeenFrozenErr = tkErr.Error(MidUserHasBeenFrozenErrCode, MidUserHasBeenFrozenErrMsg)
	// 12000005(the membership has been frozen, please contact administrator)
	MidMembershipHasBeenFrozenErr = tkErr.Error(MidMembershipHasBeenFrozenErrCode, MidMembershipHasBeenFrozenErrMsg)
	// 12000006(registry not found)
	MidRegistryNotFoundErr = tkErr.Error(MidRegistryNotFoundErrCode, MidRegistryNotFoundErrMsg)
	// 12000007(repository not found)
	MidRepositoryNotFoundErr = tkErr.Error(MidRepositoryNotFoundErrCode, MidRepositoryNotFoundErrMsg)
	// 12000008(tag not found)
	MidTagNotFoundErr = tkErr.Error(MidTagNotFoundErrCode, MidTagNotFoundErrMsg)
	// 12000009(invalid token format)
	MidTagInvalidTokenFormatErr = tkErr.Error(MidTagInvalidTokenFormatCode, MidTagInvalidTokenFormatMsg)
	// 12000010(user not found)
	MidUserNotFoundErr = tkErr.Error(MidUserNotFoundCode, MidUserNotFoundMsg)
)
