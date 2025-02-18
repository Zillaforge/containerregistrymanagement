package server

import (
	"ContainerRegistryManagement/authentication"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/logger"
	"ContainerRegistryManagement/services"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	proxyCtl "ContainerRegistryManagement/controllers/proxy"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

var _proxyHTTPServer *http.Server

func RunProxy() {
	startProxy()
	signProxyAction()
	stopProxy()
}

func startProxy() {
	prepareProxyUpstreamServices()
	startProxyUpstreamServices()
	startProxyHTTPServer()
}

func stopProxy() {
	stopProxyHTTPServer()
	stopProxyUpstreamServices()
}

func startProxyHTTPServer() {
	var u *url.URL
	switch mviper.GetString("image_registry.provider") {
	case "harbor":
		var err error
		u, err = url.Parse(mviper.GetString("image_registry.harbor.host"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	default:
		fmt.Println(tkErr.New(cnt.ServerProxyProviderIsNotSupportedErr, mviper.GetString("image_registry.provider")))
		os.Exit(1)
	}
	proxyCtl.SetURL(u)

	go func() {
		zap.L().Info(" Proxy Server Started at " + mviper.GetString("proxy.http.host"))
		_proxyHTTPServer = &http.Server{
			Addr:    mviper.GetString("proxy.http.host"),
			Handler: enableRouter(),
		}
		if err := _proxyHTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zap.L().Error(fmt.Sprintf("Failed to listen and serve: %v", err))
		}
	}()
}

func stopProxyHTTPServer() {}

func prepareProxyUpstreamServices() {}

func startProxyUpstreamServices() {
	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}
	{ // authentication
		authentication.Init(mviper.GetString("authentication.provider"))
	}
	{ // logger
		// 初始化 Access Logger
		logger.InitProxy("crm_proxy.log")
		logger.InitProxyAccessLogger("proxy_access.log")
	}
	{ // tracer (jaeger)
		if mviper.GetBool("containerregistrymanagement.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: cnt.Kind,
				Endpoint:    mviper.GetString("containerregistrymanagement.tracer.host"),
				Timeout:     mviper.GetInt("containerregistrymanagement.tracer.timeout"),
			})
		}
	}
}

func stopProxyUpstreamServices() {

}

func signProxyAction() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)

	for {
		sign := <-quit
		switch sign {
		case syscall.SIGINT, syscall.SIGTERM:
			zap.L().Info("Shutdown Service.")
			return
		case syscall.SIGUSR2:
			zap.L().Info("Restarting after got SIGUSR2 signal.")
			stopProxy()
			startProxy()
		default:
			fmt.Println("Other Signal ", sign)
			return
		}
	}
}
