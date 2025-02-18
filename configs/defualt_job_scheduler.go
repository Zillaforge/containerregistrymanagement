package configs

import (
	cnt "ContainerRegistryManagement/constants"

	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func InitJobScheduler() {

	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "JobScheduler", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	mviper.SetDefault("jobscheduler.instance", "ContainerRegistryManagement-JobScheduler", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	// log
	// system-log
	mviper.SetDefault("jobscheduler.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tasks
	mviper.SetDefault("jobscheduler.tasks.sync_projects.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.tasks.sync_image_registry_group.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.tasks.size_hard_limited_exceed.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.tasks.size_metering.cron_expression", "0 */1 * * * * *", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.tasks.size_metering.metering_service.exchange", "mts", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.tasks.size_metering.metering_service.routing_key", "crm_image_size", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// crm
	mviper.SetDefault("jobscheduler.containerregistrymanagement.grpc_hosts", []string{"pegasus-cloud-crmserver:5107"}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.containerregistrymanagement.connection_per_host", 1, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("jobscheduler.containerregistrymanagement.timeout", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
}
