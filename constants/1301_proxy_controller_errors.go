package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	ProxyCtlROModeErrCode = 13010000
	ProxyCtlROModeErrMsg  = "read only mode currently"
)

var (
	ProxyCtlROModeErr = tkErr.Error(ProxyCtlROModeErrCode, ProxyCtlROModeErrMsg)
)
