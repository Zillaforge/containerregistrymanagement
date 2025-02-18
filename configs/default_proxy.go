package configs

import (
	cnt "ContainerRegistryManagement/constants"

	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func InitProxy() {

	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "Proxy", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	mviper.SetDefault("proxy.instance", "ContainerRegistryManagement-Proxy", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("proxy.developer", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// http server setting
	mviper.SetDefault("proxy.http.host", "0.0.0.0:8108	", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.http.access_control.allow_origins", []string{"*"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.http.access_control.allow_credentials", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.http.access_control.allow_headers", []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.http.access_control.allow_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.http.access_control.expose_headers", []string{"host-id", "version-id", "location-id"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// log
	// system-log
	mviper.SetDefault("proxy.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// access-log
	mviper.SetDefault("proxy.logger.access_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.access_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.access_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.access_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.access_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.logger.access_log.default_source_ip", "196.254.1.0", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tracer
	mviper.SetDefault("proxy.tracer.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.tracer.host", "http://pegasus-cloud-jaeger:14268/api/traces", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.tracer.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// mode
	mviper.SetDefault("proxy.mode", "rw", "oneof=ro rw", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// scope
	mviper.SetDefault("proxy.scopes.external_domain", "http://pegasus-cloud-crm-server:8107", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.scopes.project_extra_key", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("proxy.scopes.user_extra_key", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// authentication
	mviper.SetDefault("authentication.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// services
	mviper.SetDefault("services", []interface{}{}, "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
}
