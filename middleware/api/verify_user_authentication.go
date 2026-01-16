package api

import (
	"ContainerRegistryManagement/authentication"
	authCom "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/utility"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtil "github.com/Zillaforge/toolkits/utilities"
)

type VerifyUserAuthenticationInput struct {
	UserID      string
	Account     string
	DisplayName string
	SAATUserID  string
	_           struct{}
}

func VerifyUserAuthentication(c *gin.Context) {
	f := tracer.StartWithGinContext(
		c,
		tkUtil.NameOfFunction().String(),
	)
	input := &VerifyUserAuthenticationInput{}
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
	// 若透過 Kong 進來的 Request，則 User-ID 必定不為空
	input.UserID = c.GetHeader(cnt.UserIDFromKong)
	if input.UserID != "" {
		input.Account = c.GetHeader(cnt.UserAccountFromKong)
		input.DisplayName, err = url.QueryUnescape(c.GetHeader(cnt.UserNameFromKong))
		if err != nil {
			statusCode = http.StatusInternalServerError
			errCode = cnt.MidInternalServerErrorErrCode
			message = cnt.MidInternalServerErrorErrMsg
			zap.L().With(
				zap.String(cnt.Middleware, "url.QueryUnescape(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.Any("input", cnt.UserNameFromKong),
			).Error(err.Error())
			utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
				ErrorCode: errCode,
				Message:   message,
			})
			return
		}
		input.SAATUserID = c.GetHeader(cnt.SAATUserIDFromKong)
	} else {
		// 若 Request 沒有經過 Kong，則利用 Token 取得對應的 UserID 與 Account
		verifyTokenInput := &authCom.VerifyTokenInput{
			Token: c.GetHeader(cnt.HdrAuthorization),
		}
		verifyTokenOutput, err := authentication.Use().VerifyToken(c, verifyTokenInput)
		if err != nil {
			statusCode = http.StatusUnauthorized
			errCode = cnt.MidUnauthorizedErrCode
			message = cnt.MidUnauthorizedErrMsg
			if err, ok := tkErr.IsError(err); ok {
				switch err.Code() {
				case cnt.AuthUserNotFoundErrCode:
					statusCode = http.StatusUnauthorized
					errCode = cnt.MidUnauthorizedErrCode
					message = cnt.MidUnauthorizedErrMsg
				case cnt.AuthIncorrectFormatErrCode:
					statusCode = http.StatusBadRequest
					errCode = cnt.MidIncorrectFormatErrCode
					message = cnt.MidIncorrectFormatErrMsg
				case cnt.AuthUserHasBeenFrozenErrCode:
					statusCode = http.StatusForbidden
					errCode = cnt.MidUserHasBeenFrozenErrCode
					message = cnt.MidUserHasBeenFrozenErrMsg
				case cnt.AuthInternalServerErrCode:
					statusCode = http.StatusInternalServerError
					errCode = cnt.MidInternalServerErrorErrCode
					message = cnt.MidInternalServerErrorErrMsg
				default:
					zap.L().With(
						zap.String(cnt.Middleware, "authentication.Use().VerifyToken(...)"),
						zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
						zap.Any("input", verifyTokenInput),
					).Error(err.Error())
				}
			} else {
				zap.L().With(
					zap.String(cnt.Middleware, "authentication.Use().VerifyToken(...)"),
					zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
					zap.Any("input", verifyTokenInput),
				).Error(err.Error())
			}
			utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
				ErrorCode: errCode,
				Message:   message,
			})
			return
		}
		input.UserID = verifyTokenOutput.UserID
		input.Account = verifyTokenOutput.Account
		input.DisplayName = verifyTokenOutput.DisplayName
		input.SAATUserID = verifyTokenOutput.SAATUserID
	}
	// set the UserID and UserAccount to context
	c.Set(cnt.CtxUserID, input.UserID)
	c.Set(cnt.CtxUserAccount, input.Account)
	c.Set(cnt.CtxUserDisplayName, input.DisplayName)
	c.Set(cnt.CtxSAATUserID, input.SAATUserID)
	c.Next()
}
