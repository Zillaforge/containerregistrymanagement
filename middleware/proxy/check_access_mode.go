package proxy

import (
	cnt "ContainerRegistryManagement/constants"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func CheckAccessMode(c *gin.Context) {
	if mviper.GetString("proxy.mode") == "ro" {
		switch c.Request.Method {
		// 針對 containerd 且使用 secret 呼叫 docker login
		case http.MethodPost:
			if strings.Contains(c.Request.URL.String(), "/service/token") {
				break
			}
			fallthrough
		case http.MethodPut,
			http.MethodPatch,
			http.MethodDelete:
			resp := &errorResponseBody{}
			resp.Errors = append(resp.Errors, errorInfo{
				Code:    "DENIED",
				Message: cnt.ProxyCtlROModeErrMsg,
			})
			c.AbortWithStatusJSON(http.StatusForbidden, resp)
			return
		}
	}
	c.Next()
}
