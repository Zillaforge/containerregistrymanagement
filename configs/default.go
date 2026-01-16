package configs

import (
	cnt "ContainerRegistryManagement/constants"
	"math"

	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	// Container Registry Management
	{
		mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		mviper.SetDefault("kind", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		mviper.SetDefault("location_id", getLocation(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)
		mviper.SetDefault("host_id", getHostname(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)

		mviper.SetDefault("containerregistrymanagement.developer", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		mviper.SetDefault("containerregistrymanagement.instance", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

		// grpc server setting
		mviper.SetDefault("containerregistrymanagement.grpc.host", "0.0.0.0:5104", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		mviper.SetDefault("containerregistrymanagement.grpc.unix_socket.path", "/run/ContainerRegistryManagement.sock", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.grpc.unix_socket.conn_count", 20, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.grpc.write_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.grpc.read_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.grpc.max_receive_message_size", 1024*1024*4, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.grpc.max_send_message_size", math.MaxInt32, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// http server setting
		mviper.SetDefault("containerregistrymanagement.http.host", "0.0.0.0:8104	", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.http.access_control.allow_origins", []string{"*"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.http.access_control.allow_credentials", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.http.access_control.allow_headers", []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.http.access_control.allow_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.http.access_control.expose_headers", []string{"host-id", "version-id", "location-id"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// tls
		mviper.SetDefault("containerregistrymanagement.tls.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.tls.cert_path", "/var/lib/ASUS/crm/tls/cert.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.tls.key_path", "/var/lib/ASUS/crm/tls/cert-key.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// tracer
		mviper.SetDefault("containerregistrymanagement.tracer.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.tracer.host", "http://127.0.0.1:14268/api/traces", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.tracer.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// log
		// system-log
		mviper.SetDefault("containerregistrymanagement.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		// access-log
		mviper.SetDefault("containerregistrymanagement.logger.access_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.access_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.access_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.access_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.access_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.access_log.default_source_ip", "196.254.1.0", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.memcache.ttl", 60, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		// event-log
		mviper.SetDefault("containerregistrymanagement.logger.event_consume_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.event_consume_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.event_consume_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.event_consume_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.logger.event_consume_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

		// scope
		mviper.SetDefault("containerregistrymanagement.scopes.default_registry_storage_limit", 10737418240, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
		mviper.SetDefault("containerregistrymanagement.scopes.project_extra_key", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("containerregistrymanagement.scopes.availability_district", "default", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)

		// Event consume
		mviper.SetDefault("event_consume.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("event_consume.redis_sentinel.channels", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// metering service
		mviper.SetDefault("metering_service.account", "account", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.password", "password", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.host", "127.0.0.1:5672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.manage_host", "127.0.0.1:15672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.rpc_timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.vhost", "/", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.operation_connection_num", 2, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.channel_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.replica_num", 0, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
		mviper.SetDefault("metering_service.consumer_connection_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

		// services
		mviper.SetDefault("services", []interface{}{}, "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)

		// authentication
		mviper.SetDefault("authentication.service", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("authentication.provider", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

		// image_registry
		mviper.SetDefault("image_registry.provider", "harbor", "oneof=harbor", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.static_registries", []string{"tci000000", "system"}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.skip_public_registries", []string{"system"}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.harbor.host", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.harbor.timeout_sec", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.harbor.username", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
		mviper.SetDefault("image_registry.harbor.password", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

		// littlebell
		mviper.SetDefault("littlebell.arn", "arn:aws:sns:default:14735dfa-5553-46cc-b4bd-405e711b223f:lbm-svc-event-publish-topic", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.host", "http://sns-service.pegasus-system:8092", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.region", "default", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.access_key", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.secret_key", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.credential.project_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
		mviper.SetDefault("littlebell.credential.user_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	}

}
