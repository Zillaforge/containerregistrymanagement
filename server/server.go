package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ContainerRegistryManagement/authentication"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/logger"
	"ContainerRegistryManagement/modules/eventconsume"
	"ContainerRegistryManagement/modules/registry"
	"ContainerRegistryManagement/services"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

var (
	srvHTTP *http.Server
	srvGRPC *grpc.Server
)

func Run() {
	start()
	signAction()
	stop()
}

func start() {
	prepareUpstreamServices()
	startUpstreamServices()
	startGRPCServer()
	startHTTPServer()
}

func stop() {
	stopHTTPServer()
	stopGRPCServer()
	closeUpstreamServices()
}

func startGRPCServer() {
	zap.L().Info(serverStartInfo("GRPC", mviper.GetString("ContainerRegistryManagement.grpc.host"), mviper.GetBool("ContainerRegistryManagement.tls.enable")))

	lis, err := net.Listen("tcp", mviper.GetString("ContainerRegistryManagement.grpc.host"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("ContainerRegistryManagement.grpc.host")))
	}
	grpcOptions := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(tracer.RequestIDParser()),
		grpc.UnaryInterceptor(tracer.NewGRPCUnaryServerInterceptor()),
		grpc.WriteBufferSize(mviper.GetInt("ContainerRegistryManagement.grpc.write_buffer_size")),
		grpc.ReadBufferSize(mviper.GetInt("ContainerRegistryManagement.grpc.read_buffer_size")),
		grpc.MaxRecvMsgSize(mviper.GetInt("ContainerRegistryManagement.grpc.max_receive_message_size")),
		grpc.MaxSendMsgSize(mviper.GetInt("ContainerRegistryManagement.grpc.max_send_message_size")),
	}

	if mviper.GetBool("ContainerRegistryManagement.tls.enable") {
		c, err := credentials.NewServerTLSFromFile(mviper.GetString("ContainerRegistryManagement.tls.cert_path"), mviper.GetString("ContainerRegistryManagement.tls.key_path"))
		if err != nil {
			log.Fatalf("credentials.NewServerTLSFromFile err: %v", err)
		}
		grpcOptions = append(grpcOptions, grpc.Creds(c))
	}

	srvGRPC = grpc.NewServer(grpcOptions...)
	grpcRouters(srvGRPC)
	go func() {
		if err := srvGRPC.Serve(lis); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()
	os.Remove(mviper.GetString("ContainerRegistryManagement.grpc.unix_socket.path"))
	lis2, err := net.Listen("unix", mviper.GetString("ContainerRegistryManagement.grpc.unix_socket.path"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("ContainerRegistryManagement.grpc.host")))
	}
	go func() {
		if err := srvGRPC.Serve(lis2); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()

	// crmclint init
	crm.Init(crm.PoolProvider{
		Mode: crm.UnixMode,
		UnixProvider: crm.UnixProvider{
			SocketPath: mviper.GetString("ContainerRegistryManagement.grpc.unix_socket.path"),
			ConnCount:  mviper.GetInt("ContainerRegistryManagement.grpc.unix_socket.conn_count"),
		},
		WriteBufferSize:       mviper.GetInt("ContainerRegistryManagement.grpc.write_buffer_size"),
		ReadBufferSize:        mviper.GetInt("ContainerRegistryManagement.grpc.read_buffer_size"),
		MaxReceiveMessageSize: mviper.GetInt("ContainerRegistryManagement.grpc.max_receive_message_size"),
		MaxSendMessageSize:    mviper.GetInt("ContainerRegistryManagement.grpc.max_send_message_size"),
	})
}

func stopGRPCServer() {
	srvGRPC.GracefulStop()
}

func startHTTPServer() {
	zap.L().Info(serverStartInfo("HTTP", mviper.GetString("ContainerRegistryManagement.http.host"), mviper.GetBool("ContainerRegistryManagement.tls.enable")))

	if mviper.GetBool("ContainerRegistryManagement.tls.enable") {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("ContainerRegistryManagement.http.host"),
			Handler: router(),
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				MaxVersion: tls.VersionTLS13,
			},
		}
		go func() {
			if err := srvHTTP.ListenAndServeTLS(
				mviper.GetString("ContainerRegistryManagement.tls.cert_path"),
				mviper.GetString("ContainerRegistryManagement.tls.key_path")); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	} else {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("ContainerRegistryManagement.http.host"),
			Handler: router(),
		}

		go func() {
			if err := srvHTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	}
}

func stopHTTPServer() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srvHTTP.Shutdown(ctx); err != nil {
		log.Fatal("HTTP Server forced to shutdown:", err)
	}
}

func signAction() {
	quit := make(chan os.Signal)
	//lint:ignore SA1017 ...
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)
	//lint:ignore S1000 ...
	for {
		select {
		case sign := <-quit:
			switch sign {
			case syscall.SIGINT, syscall.SIGTERM:
				zap.L().Info("Shutdown Service.")
				return
			case syscall.SIGUSR2:
				stop()
				start()
			default:
				fmt.Println("Other Signal ", sign)
				return
			}
		}
	}
}

func prepareUpstreamServices() {
	if mviper.GetBool("ContainerRegistryManagement.tracer.enable") {
		tracer.Init(&tracer.Config{
			ServiceName: cnt.Kind,
			Endpoint:    mviper.GetString("ContainerRegistryManagement.tracer.host"),
			Timeout:     mviper.GetInt("ContainerRegistryManagement.tracer.timeout"),
		})
	}
	// 初始化 Logger
	logger.Init("crm.log")
	logger.InitAccessLogger("crm_access.log")
	// 初始化 Event Consume Logger
	logger.InitEventConsumeLogger("crm_eventconsume.log")
}
func startUpstreamServices() {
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
	// registry
	{
		registry.Init(mviper.GetString("image_registry.provider"))
	}
	{
		eventconsume.New(mviper.GetString("event_consume.service"))
	}
}

func closeUpstreamServices() {
	zap.L().Sync()
}

func serverStartInfo(serverName, host string, tlsEnable bool) string {
	tls := "disabled"
	if tlsEnable {
		tls = "enabled"
	}
	return fmt.Sprintf("%s server started at %s and TLS is %s", serverName, host, tls)
}
