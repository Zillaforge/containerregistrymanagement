package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	ModuleInternalServerErrorErrCode = 16000000
	ModuleInternalServerErrorErrMsg  = "internal server error"
	ModuleNonSuccessStatusErrCode    = 16000001
	ModuleNonSuccessStatusErrMsg     = "http status code not success , status code is %d"
	ModuleProjectIsEmptyErrCode      = 16000002
	ModuleProjectIsEmptyErrMsg       = "project is empty"
	ModuleRepositoryIsEmptyErrCode   = 16000003
	ModuleRepositoryIsEmptyErrMsg    = "repository is empty"
	ModuleGroupIsEmptyErrCode        = 16000004
	ModuleGroupInEmptyErrMsg         = "group (%s) is empty"
)

var (
	// 16000000(internal server error)
	ModuleInternalServerErrorErr = tkErr.Error(ModuleInternalServerErrorErrCode, ModuleInternalServerErrorErrMsg)
	// 16000001(http status code not success)
	ModuleNonSuccessStatusErr = tkErr.Error(ModuleNonSuccessStatusErrCode, ModuleNonSuccessStatusErrMsg)
	// 16000002(project is empty)
	ModuleProjectIsEmptyErr = tkErr.Error(ModuleProjectIsEmptyErrCode, ModuleProjectIsEmptyErrMsg)
	// 16000003(repository is empty)
	ModuleRepositoryIsEmptyErr = tkErr.Error(ModuleRepositoryIsEmptyErrCode, ModuleRepositoryIsEmptyErrMsg)
	// 16000004(group is empty)
	ModuleGroupInEmptyErr = tkErr.Error(ModuleGroupIsEmptyErrCode, ModuleGroupInEmptyErrMsg)
)
