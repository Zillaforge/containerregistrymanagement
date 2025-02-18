package server

import (
	apiAdminCtl "ContainerRegistryManagement/controllers/api/admin"
	apiMetricsCtl "ContainerRegistryManagement/controllers/api/metrics"
	apiSysCtl "ContainerRegistryManagement/controllers/api/system"
	"fmt"

	cnt "ContainerRegistryManagement/constants"
	mid "ContainerRegistryManagement/middleware/api"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableAdminRouter(rg *gin.RouterGroup) {
	pbac.GET(rg, "metrics", apiMetricsCtl.Metrics, cnt.MetricsGetMetrics.Name, true)
	rg.Use(mid.VerifyAdminAuthentication)
	system := rg.Group("system")
	{
		pbac.GET(system, "versions", apiSysCtl.GetDetailVersion, cnt.AdminVersions.Name, true)
		pbac.GET(system, "scopes", apiSysCtl.GetScopes, cnt.SystemGetScopes.Name, false)
		pbac.GET(system, "configurations", apiSysCtl.GetSystemConfigurations, cnt.SystemGetSystemConfigurations.Name, true)
		logs := system.Group("logs")
		{
			pbac.GET(logs, "", apiSysCtl.ListLogs, cnt.SystemListLogs.Name, true)
			pbac.GET(logs, "download", apiSysCtl.DownloadLog, cnt.SystemDownloadLog.Name, true)
		}
	}
	pbac.GET(rg, "projects", apiAdminCtl.ListRegistries, cnt.AdminListRegistries.Name, true)
	projRG := rg.Group(fmt.Sprintf("project/:%s", cnt.ParamProjectID), mid.VerifyRegistry)
	{
		pbac.GET(projRG, "", apiAdminCtl.GetRegistry, cnt.AdminGetRegistry.Name, true)
		pbac.DELETE(projRG, "", apiAdminCtl.DeleteRegistry, cnt.AdminDeleteRegistry.Name, true)
		pbac.PUT(projRG, "", apiAdminCtl.UpdateRegistry, cnt.AdminUpdateRegistry.Name, true)

		pbac.GET(projRG, "repositories", apiAdminCtl.ListRepositories, cnt.AdminListRepositories.Name, true)
		repoRG := projRG.Group(fmt.Sprintf("repository/:%s", cnt.ParamRepositoryName), mid.VerifyRepository)
		{
			pbac.GET(repoRG, "", apiAdminCtl.GetRepository, cnt.AdminGetRepository.Name, true)
			pbac.PUT(repoRG, "", apiAdminCtl.UpdateRepository, cnt.AdminUpdateRepository.Name, true)
			pbac.DELETE(repoRG, "", apiAdminCtl.DeleteRepository, cnt.AdminDeleteRepository.Name, true)

			pbac.GET(repoRG, "tags", apiAdminCtl.ListTags, cnt.AdminListTags.Name, true)
			tagRG := repoRG.Group(fmt.Sprintf("tag/:%s", cnt.ParamTagName), mid.VerifyTag)
			{
				pbac.GET(tagRG, "", apiAdminCtl.GetTag, cnt.AdminGetTag.Name, true)
				pbac.DELETE(tagRG, "", apiAdminCtl.DeleteTag, cnt.AdminDeleteTag.Name, true)
			}
		}
	}
}
