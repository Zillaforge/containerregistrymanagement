package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1102xxxx: server

	ServerInternalServerErrCode              = 11020000
	ServerInternalServerErrMsg               = "internal server error"
	ServerProxyModeIsNotSupportedErrCode     = 11020001
	ServerProxyModeIsNotSupportedErrMsg      = "proxy mode (%s) is not supported"
	ServerProxyProviderIsNotSupportedErrCode = 11020002
	ServerProxyProviderIsNotSupportedErrMsg  = "proxy provider (%s) is not supported"
)

var (
	// 1102xxxx: server

	// 11020000(internal server error)
	ServerInternalServerErr = tkErr.Error(ServerInternalServerErrCode, ServerInternalServerErrMsg)
	// 11020001(proxy mode is not supported)
	ServerProxyModeIsNotSupportedErr = tkErr.Error(ServerProxyModeIsNotSupportedErrCode, ServerProxyModeIsNotSupportedErrMsg)
	// 11020002(proxy provider (%s) is not supported)
	ServerProxyProviderIsNotSupportedErr = tkErr.Error(ServerProxyProviderIsNotSupportedErrCode, ServerProxyProviderIsNotSupportedErrMsg)
)
