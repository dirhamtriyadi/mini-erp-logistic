package audit

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(api *gin.RouterGroup, db *gorm.DB) {
	group := api.Group("/admin/activity-logs", identity.RequireAny("audit.read"))
	group.GET("", func(c *gin.Context) { list(c, httpx.DB(c, db)) })
	group.GET("/:log", func(c *gin.Context) { detail(c, httpx.DB(c, db)) })
}
