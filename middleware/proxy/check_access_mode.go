package proxy

import (
	cnt "ContainerRegistryManagement/constants"
	"net/http"

	"github.com/gin-gonic/gin"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func CheckAccessMode(c *gin.Context) {
	if mviper.GetString("proxy.mode") == "ro" {
		switch c.Request.Method {
		case http.MethodPost,
			http.MethodPut,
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
