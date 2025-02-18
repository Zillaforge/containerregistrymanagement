package system

import (
	cnt "ContainerRegistryManagement/constants"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetPlainTextVersion(c *gin.Context) {
	c.String(http.StatusOK, cnt.Version)
}
