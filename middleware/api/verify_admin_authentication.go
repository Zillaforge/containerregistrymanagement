package api

import (
	"ContainerRegistryManagement/authentication"
	authCom "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtil "github.com/Zillaforge/toolkits/utilities"
)

type VerifyAdminAuthenticationInput struct {
	UserID        string
	Account       string
	IsSystemAdmin string
	_             struct{}
}

func VerifyAdminAuthentication(c *gin.Context) {
	f := tracer.StartWithGinContext(
		c,
		tkUtil.NameOfFunction().String(),
	)
	input := &VerifyAdminAuthenticationInput{}
	var err error
	var statusCode int = http.StatusOK
	var message string
	var errCode int
	defer f(tracer.Attributes{
		"input":      input,
		"err":        err,
		"statusCode": &statusCode,
		"message":    &message,
		"errCode":    &errCode,
	})
	// 若透過 Kong 進來的 Request，則 System-Admin 必定有值(true/false)
	// 若為空值，則表示該 Request 未經過 Kong
	input.IsSystemAdmin = c.GetHeader(cnt.SystemAdminFromKong)
	if input.IsSystemAdmin != "" {
		// 若 input.IsSystemAdmin = true，則將 Header 的值存進對應的變數中
		if input.IsSystemAdmin == "true" {
			input.UserID = c.GetHeader(cnt.UserIDFromKong)
			input.Account = c.GetHeader(cnt.UserAccountFromKong)
		} else {
			// 其餘皆回傳 Permission Denied 錯誤
			statusCode = http.StatusForbidden
			errCode = cnt.MidPermissionDeniedErrCode
			message = cnt.MidPermissionDeniedErrMsg
			utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
				ErrorCode: errCode,
				Message:   message,
			})
			return
		}
	} else {
		// 若 Request 沒有經過 Kong，則利用 Token 取得對應的 UserID 與 Account
		verifySystemAdminTokenInput := &authCom.VerifySystemAdminTokenInput{
			Token: c.GetHeader(cnt.HdrAuthorization),
		}
		verifySystemAdminTokenOutput, err := authentication.Use().VerifySystemAdminToken(c, verifySystemAdminTokenInput)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Middleware, "authentication.Use().VerifySystemAdminToken(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.Any("input", verifySystemAdminTokenInput),
			).Error(err.Error())
			statusCode = http.StatusUnauthorized
			errCode = cnt.MidUnauthorizedErrCode
			message = cnt.MidUnauthorizedErrMsg
			if err, ok := tkErr.IsError(err); ok {
				switch err.Code() {
				case cnt.AuthPermissionDeniedErrCode:
					statusCode = http.StatusForbidden
					errCode = cnt.MidPermissionDeniedErrCode
					message = cnt.MidPermissionDeniedErrMsg
				case cnt.AuthIncorrectFormatErrCode:
					statusCode = http.StatusBadRequest
					errCode = cnt.MidIncorrectFormatErrCode
					message = cnt.MidIncorrectFormatErrMsg
				case cnt.AuthInternalServerErrCode:
					statusCode = http.StatusInternalServerError
					errCode = cnt.MidInternalServerErrorErrCode
					message = cnt.MidInternalServerErrorErrMsg
				}
			}
			utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
				ErrorCode: errCode,
				Message:   message,
			})
			return
		}
		input.UserID = verifySystemAdminTokenOutput.UserID
		input.Account = verifySystemAdminTokenOutput.Account
	}
	// set the UserID and UserAccount to context
	c.Set(cnt.CtxUserID, input.UserID)
	c.Set(cnt.CtxUserAccount, input.Account)
	c.Next()
}
