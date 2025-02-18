package server

import (
	"ContainerRegistryManagement/authentication"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/logger"
	"ContainerRegistryManagement/modules/lbmevents"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/services"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/meteringtoolkits/metering"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func RunJobScheduler() {
	startJobScheduler()
	signJobSchedulerAction()
	stopJobScheduler()
}

func startJobScheduler() {
	prepareJobSchedulerUpstreamServices()
	startJobSchedulerUpstreamServices()
	startJobSchedulerServer()
}

func stopJobScheduler() {
	stopJobSchedulerUpstreamServices()
}

func signJobSchedulerAction() {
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

func prepareJobSchedulerUpstreamServices() {
	{ // logger
		logger.InitLoggerWithPrefix("jobscheduler.logger.system_log", "crm_jobscheduler.log")
	}
	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}
}

func startJobSchedulerUpstreamServices() {

	{ // authentication
		authentication.Init(mviper.GetString("authentication.provider"))
	}
	{ // metering init
		metering.Init(&metering.AMQP{
			Account:                mviper.GetString("metering_service.account"),
			Password:               mviper.GetString("metering_service.password"),
			Host:                   mviper.GetString("metering_service.host"),
			ManageHost:             mviper.GetString("metering_service.manage_host"),
			Timeout:                mviper.GetInt("metering_service.timeout"),
			RPCTimeout:             mviper.GetInt("metering_service.rpc_timeout"),
			Vhost:                  mviper.GetString("metering_service.vhost"),
			OperationConnectionNum: mviper.GetInt("metering_service.operation_connection_num"),
			ChannelNum:             mviper.GetInt("metering_service.channel_num"),
			ReplicaNum:             mviper.GetInt("metering_service.replica_num"),
			ConsumerConnectionNum:  mviper.GetInt("metering_service.consumer_connection_num"),
		})
	}

	{ // crm
		crm.Init(crm.PoolProvider{
			Mode:    crm.TCPMode,
			Timeout: mviper.GetDuration("jobscheduler.containerregistrymanagement.timeout"),
			TCPProvider: crm.TCPProvider{
				Hosts:       mviper.GetStringSlice("jobscheduler.containerregistrymanagement.grpc_hosts"),
				ConnPerHost: mviper.GetInt("jobscheduler.containerregistrymanagement.connection_per_host"),
			},
		})
	}
	{ // registry
		registry.Init(mviper.GetString("image_registry.provider"))
	}

	{ // littlebell
		// 啟動 LBM
		lbmevents.Init()
	}

}

func startJobSchedulerServer() {
	zap.L().Info(" JobScheduler Task Started")
	enableJobSchedulerRouter()
}

func stopJobSchedulerUpstreamServices() {
	zap.L().Sync()
}
