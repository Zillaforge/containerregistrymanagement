package server

import (
	mid "ContainerRegistryManagement/middleware/api"
	"ContainerRegistryManagement/utility"
	"path"

	cnt "ContainerRegistryManagement/constants"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	tkMid "github.com/Zillaforge/toolkits/middleware"
	"github.com/Zillaforge/toolkits/mviper"
)

func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if mviper.GetBool("ContainerRegistryManagement.developer") {
		gin.SetMode(gin.DebugMode)
	}
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(utility.GinRecovery)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     mviper.GetStringSlice("ContainerRegistryManagement.http.access_control.allow_origins"),
		AllowMethods:     mviper.GetStringSlice("ContainerRegistryManagement.http.access_control.allow_methods"),
		AllowHeaders:     mviper.GetStringSlice("ContainerRegistryManagement.http.access_control.allow_headers"),
		ExposeHeaders:    mviper.GetStringSlice("ContainerRegistryManagement.http.access_control.expose_headers"),
		AllowCredentials: mviper.GetBool("ContainerRegistryManagement.http.access_control.allow_credentials"),
	}))
	router.UseRawPath = true
	router.UnescapePathValues = false
	router.Use(mid.APIOperationMiddleware, tkMid.RequestIDGenerator, mid.SetExtraHeaders, mid.AccessLoggerMiddleware)

	rootRG := router.Group(path.Join(cnt.APIPrefix, cnt.APIVersion))
	enableAdminRouter(rootRG.Group("admin"))
	enableUserRouter(rootRG.Group(""))
	return router
}
