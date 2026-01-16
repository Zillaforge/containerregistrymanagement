package proxy

import (
	auth "ContainerRegistryManagement/authentication"
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/logger"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
)

type Claims struct {
	Sub string `json:"sub"`
}

func AccessLoggerMiddleware(c *gin.Context) {
	// Start timer
	params := logger.NewAccessParams()
	start := time.Now()
	path := c.Request.URL.Path
	raw := c.Request.URL.RawQuery

	// Process request
	c.Next()

	re := regexp.MustCompile(`/v2/([^/]+)/`)

	if strings.Contains(path, "v2") {
		if c.Request.Method == http.MethodPut && c.Writer.Status() == http.StatusCreated && strings.Contains(path, "manifests") {
			// PUT request with status code 201 and path contains "manifests"
			params.Action.Name = cnt.CriPush.Name
			params.Action.ID = strconv.Itoa(cnt.CriPush.ID)
			if match := re.FindStringSubmatch(path); len(match) > 1 {
				registryName := match[1]
				if !isValidUUID(registryName) {
					getProjectByExtraIn := &authComm.GetProjectByExtraInput{
						Key:   mviper.GetString("proxy.scopes.project_extra_key"),
						Value: registryName,
					}
					getProjectByExtraOut, err := auth.Use().GetProjectByExtra(c, getProjectByExtraIn)
					if err != nil {
						zap.L().With(
							zap.String(cnt.Controller, " auth.Use().GetProjectByExtra(...)"),
							zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
							zap.Any("input", getProjectByExtraIn),
						).Error(err.Error())
						return
					}
					params.SetProjectID(getProjectByExtraOut.ID)
				} else {
					params.SetProjectID(registryName)
				}
			}
		} else if c.Request.Method == http.MethodHead && c.Writer.Status() == http.StatusOK && strings.Contains(path, "manifests") {
			// Head request with status code 200 and path contains "manifests"
			params.Action.Name = cnt.CriPull.Name
			params.Action.ID = strconv.Itoa(cnt.CriPull.ID)
			if match := re.FindStringSubmatch(path); len(match) > 1 {
				registryName := match[1]
				if !isValidUUID(registryName) {
					getProjectByExtraIn := &authComm.GetProjectByExtraInput{
						Key:   mviper.GetString("proxy.scopes.project_extra_key"),
						Value: registryName,
					}
					getProjectByExtraOut, err := auth.Use().GetProjectByExtra(c, getProjectByExtraIn)
					if err != nil {
						zap.L().With(
							zap.String(cnt.Controller, " auth.Use().GetProjectByExtra(...)"),
							zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
							zap.Any("input", getProjectByExtraIn),
						).Error(err.Error())
						return
					}
					params.SetProjectID(getProjectByExtraOut.ID)
				} else {
					params.SetProjectID(registryName)
				}
			}
		} else if c.Request.Method == http.MethodGet && c.Writer.Status() == http.StatusOK && path == "/v2/" {
			// GET request with status code 200
			params.Action.Name = cnt.CriLogin.Name
			params.Action.ID = strconv.Itoa(cnt.CriLogin.ID)
		} else {
			return
		}
	}
	if c.Request.Method == http.MethodPost && c.Writer.Status() == http.StatusOK && path == "/service/token" {
		// TODO: 仍存在問題
		// 針對 containerd 且使用 secret 呼叫 docker login
		params.Action.Name = cnt.CriLogin.Name
		params.Action.ID = strconv.Itoa(cnt.CriLogin.ID)
	} else {
		return
	}

	if raw != "" {
		path = path + "?" + raw
	}

	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		parts := strings.Split(tokenString, ".")
		if len(parts) != 3 {
			err := tkErr.New(cnt.MidTagInvalidTokenFormatErr)
			zap.L().With(
				zap.String(cnt.Controller, "strings.Split(...)"),
				zap.Any("s", tokenString),
			).Error(err.Error())
			return
		}
		payload, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "base64.RawURLEncoding.DecodeString(...)"),
				zap.Any("s", parts[1]),
			).Error(err.Error())
			return
		}

		var userID string
		var claims Claims

		if err := json.Unmarshal(payload, &claims); err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "json.Unmarshal(...)"),
				zap.Any("data", payload),
			).Error(err.Error())
			return
		}

		getUserByAccountIn := &authComm.GetUserByAccountInput{
			Account: claims.Sub,
		}
		getUserByAccountOutput, err := auth.Use().GetUserByAccount(c, getUserByAccountIn)
		if err != nil {
			if tkerr, ok := tkErr.IsError(err); ok {
				switch tkerr.Code() {
				case cnt.AuthUserNotFoundErrCode:
					getUserByExtraInput := &authComm.GetUserByExtraInput{
						Key:   mviper.GetString("proxy.scopes.user_extra_key"),
						Value: claims.Sub,
					}
					getUserByExtraOutput, getUserByExtraErr := auth.Use().GetUserByExtra(c, getUserByExtraInput)
					if getUserByExtraErr != nil {
						if e, ok := tkErr.IsError(getUserByExtraErr); ok {
							switch e.Code() {
							case cnt.AuthUserHasBeenFrozenErrCode:
								err := tkErr.New(cnt.MidUserHasBeenFrozenErr)
								zap.L().With(
									zap.String(cnt.Controller, "auth.Use().GetUserByExtra(...)"),
									zap.Any("input", getUserByExtraInput),
								).Error(err.Error())
								return
							case cnt.AuthUserNotFoundErrCode:
								err := tkErr.New(cnt.MidUserNotFoundErr)
								zap.L().With(
									zap.String(cnt.Controller, "auth.Use().GetUserByExtra(...)"),
									zap.Any("input", getUserByExtraInput),
								).Error(err.Error())
								return
							}
						}
						zap.L().With(
							zap.String(cnt.Authentication, "auth.Use().GetUserByExtra(...)"),
							zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
							zap.Any("input", getUserByExtraInput),
						).Error(getUserByExtraErr.Error())
						return
					}
					userID = getUserByExtraOutput.UserID
					params.SetUserID(userID)
				default:
					zap.L().With(
						zap.String(cnt.Controller, "auth.Use().GetUserByAccount(...)"),
						zap.Any("input", getUserByAccountIn),
					).Error(err.Error())
					return
				}
			} else {
				zap.L().With(
					zap.String(cnt.Controller, "auth.Use().GetUserByAccount(...)"),
					zap.Any("input", getUserByAccountIn),
				).Error(err.Error())
				return
			}
		} else {
			userID = getUserByAccountOutput.User.ID
			params.SetUserID(userID)
		}
	}

	params.Meta.Latency = time.Since(start).String()
	params.Meta.Path = path
	params.Meta.Method = c.Request.Method
	params.Meta.StatusCode = c.Writer.Status()
	params.
		SetSAATUserIDByContext(c).
		SetRequestID(c.GetString(cnt.RequestID)).
		SetTriggerType(logger.API).
		SetSourceIP(c.ClientIP()).
		SetAccessLoggerInfoByPBAC(c).
		ProxyWriter()
}

func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
