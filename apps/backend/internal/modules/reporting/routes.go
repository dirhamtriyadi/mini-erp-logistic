package reporting

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type API struct{ httpx.Handler }

func handle(db *gorm.DB, fn func(API, *gin.Context)) gin.HandlerFunc {
	return func(c *gin.Context) { database := httpx.DB(c, db); a := API{Handler: httpx.New(database)}; fn(a, c) }
}
func RegisterRoutes(group *gin.RouterGroup, db *gorm.DB) {
	group.GET("/admin/dashboard", identity.RequireAny("dashboard.read"), handle(db, API.dashboard))
	group.GET("/admin/report.xlsx", identity.RequireAny("reports.export"), handle(db, API.report))
}
