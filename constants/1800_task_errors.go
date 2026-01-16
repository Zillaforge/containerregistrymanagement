package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1800xxxx: Task

	TaskInternalServerErrCode = 18000000
	TaskInternalServerErrMsg  = "internal server error"
)

var (
	// 1800xxxx: Task

	// 18000000(internal server error)
	TaskInternalServerErr = tkErr.Error(TaskInternalServerErrCode, TaskInternalServerErrMsg)
)
