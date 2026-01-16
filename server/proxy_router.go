package server

import (
	proxyCtl "ContainerRegistryManagement/controllers/proxy"
	proxyMid "ContainerRegistryManagement/middleware/proxy"

	"github.com/gin-gonic/gin"
	tkMid "github.com/Zillaforge/toolkits/middleware"
	"github.com/Zillaforge/toolkits/mviper"
)

func enableRouter() *gin.Engine {
	if mviper.GetBool("proxy.developer") {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Logger())
	router.NoRoute(proxyMid.CheckAccessMode, tkMid.RequestIDGenerator, proxyCtl.ProxyHandler, proxyMid.AccessLoggerMiddleware)
	return router
}
