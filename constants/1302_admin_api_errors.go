package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 13020000: Admin API
	AdminAPIInternalServerErrCode       = 13000000
	AdminAPIInternalServerErrMsg        = "internal server error"
	AdminAPISenderMalformedInputErrCode = 13020001
	AdminAPISenderMalformedInputErrMsg  = "input format is invalid (%s)"
	AdminAPILogFileNotFoundErrCode      = 13000002
	AdminAPILogFileNotFoundErrMsg       = "log file not found"
)

var (
	// 13000000(internal server error)
	AdminAPIInternalServerErr = tkErr.Error(AdminAPIInternalServerErrCode, AdminAPIInternalServerErrMsg)
	// 13020001(input format is invalid)
	AdminAPISenderMalformedInputErr = tkErr.Error(AdminAPISenderMalformedInputErrCode, AdminAPISenderMalformedInputErrMsg)
	// 13000001(log file not found)
	AdminAPILogFileNotFoundErr = tkErr.Error(AdminAPILogFileNotFoundErrCode, AdminAPILogFileNotFoundErrMsg)
)
