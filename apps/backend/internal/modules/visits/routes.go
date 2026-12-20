package visits

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type API struct {
	httpx.Handler
	Visits Visits
}

func handle(db *gorm.DB, fn func(API, *gin.Context)) gin.HandlerFunc {
	return func(c *gin.Context) {
		database := httpx.DB(c, db)
		a := API{Handler: httpx.New(database)}
		a.Visits = Visits{DB: database}
		fn(a, c)
	}
}
func RegisterRoutes(group *gin.RouterGroup, db *gorm.DB) {
	group.GET("/visits", identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.list))
	group.POST("/visits", identity.RequireAny("visits.create"), handle(db, API.register))
	group.GET("/visits/:id", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.detail))
	group.GET("/visits/:id/loads/:load", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.load))
	group.GET("/visits/:id/weighing", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.weighing))
	group.POST("/visits/:id/start", validID(), identity.RequireAny("loads.start"), handle(db, API.start))
	group.POST("/visits/:id/complete", validID(), identity.RequireAny("loads.complete"), handle(db, API.complete))
	group.POST("/visits/:id/loads", validID(), identity.RequireAny("loads.add"), handle(db, API.addLoad))
	group.PATCH("/visits/:id/loads/:load", validID(), identity.RequireAny("loads.revise"), handle(db, API.revise))
	group.POST("/visits/:id/weigh", validID(), identity.RequireAny("weighings.create"), handle(db, API.weigh))
	group.POST("/visits/:id/exit", validID(), identity.RequireAny("gate_out.create"), handle(db, API.exit))
	group.GET("/visits/:id/audit", validID(), identity.RequireAny("audit.read"), handle(db, API.audit))
	group.GET("/visits/:id/revisions", validID(), identity.RequireAny("audit.read"), handle(db, API.revisions))
}
