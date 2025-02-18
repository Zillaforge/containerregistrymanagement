package server

import (
	cnt "ContainerRegistryManagement/constants"
	apiSysCtl "ContainerRegistryManagement/controllers/api/system"
	apiUserCtl "ContainerRegistryManagement/controllers/api/user"
	mid "ContainerRegistryManagement/middleware/api"
	"fmt"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableUserRouter(rg *gin.RouterGroup) {
	pbac.GET(rg, "version", apiSysCtl.GetPlainTextVersion, cnt.UserVersion.Name, false)
	pbac.GET(rg, "scopes", apiSysCtl.GetScopes, cnt.SystemGetScopes.Name, false)
	rg.Use(mid.VerifyUserAuthentication)

	pbac.GET(rg, "repositories", apiUserCtl.ListPublicRepositories, cnt.UserListPublicRepositories.Name, false)
	pbac.GET(rg, fmt.Sprintf("repository/*%s", cnt.ParamRepositoryName), apiUserCtl.ListRepositoryTags, cnt.UserListRepositoryTags.Name, false)

	projRG := rg.Group(fmt.Sprintf("project/:%s", cnt.ParamProjectID), mid.VerifyRegistry, mid.VerifyMembership)
	{
		pbac.GET(projRG, "", apiUserCtl.GetRegistry, cnt.UserGetRegistry.Name, false)

		pbac.GET(projRG, "repositories", apiUserCtl.ListRepositories, cnt.UserListRepositories.Name, false)
		repoRG := projRG.Group(fmt.Sprintf("repository/:%s", cnt.ParamRepositoryName), mid.VerifyRepository)
		{
			pbac.GET(repoRG, "", apiUserCtl.GetRepository, cnt.UserGetRepository.Name, false)
			pbac.PUT(repoRG, "", apiUserCtl.UpdateRepository, cnt.UserUpdateRepository.Name, true)
			pbac.DELETE(repoRG, "", apiUserCtl.DeleteRepository, cnt.UserDeleteRepository.Name, false)

			pbac.GET(repoRG, "tags", apiUserCtl.ListTags, cnt.UserListTags.Name, false)
			tagRG := repoRG.Group(fmt.Sprintf("tag/:%s", cnt.ParamTagName), mid.VerifyTag)
			{
				pbac.GET(tagRG, "", apiUserCtl.GetTag, cnt.UserGetTag.Name, false)
				pbac.DELETE(tagRG, "", apiUserCtl.DeleteTag, cnt.UserDeleteTag.Name, false)
			}
		}
	}
}
