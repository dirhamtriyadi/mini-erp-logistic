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
	group.PATCH("/vehicles/:vehicle", identity.RequireAny("vehicles.update"), handle(db, API.updateVehicle))
	group.DELETE("/vehicles/:vehicle", identity.RequireAny("vehicles.delete"), handle(db, API.deleteVehicle))
	group.PATCH("/visits/:id", validID(), identity.RequireAny("visits.update"), handle(db, API.updateVisit))
	group.DELETE("/visits/:id", validID(), identity.RequireAny("visits.delete"), handle(db, API.deleteVisit))
	group.GET("/vehicles", identity.RequireAny("vehicles.read", "vehicles.manage", "gate_in.create", "visits.read.own"), handle(db, API.vehicleList))
	group.POST("/vehicles", identity.RequireAny("vehicles.manage", "visits.create"), handle(db, API.createVehicle))
	group.GET("/vehicles/:vehicle", identity.RequireAny("vehicles.read", "vehicles.manage", "gate_in.create", "visits.read.own"), handle(db, API.vehicleLookup))
	group.POST("/vehicles/:vehicle/entry", identity.RequireAny("gate_in.create"), handle(db, API.gateEntry))
	group.POST("/visits/:id/cancellation", validID(), identity.RequireAny("visits.cancel.request"), handle(db, API.requestCancellation))
	group.POST("/visits/:id/cancellation/confirm-empty", validID(), identity.RequireAny("visits.cancel.request"), handle(db, API.confirmEmpty))
	group.POST("/visits/:id/cancellation/approve", validID(), identity.RequireAny("visits.cancel.request"), handle(db, API.approveCancellation))
	group.POST("/visits/:id/cancellation/weigh", validID(), identity.RequireAny("weighings.create"), handle(db, API.weighCancelled))

	group.GET("/visits", identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.list))
	group.POST("/visits", identity.RequireAny("visits.create"), handle(db, API.register))
	group.GET("/visits/:id", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.detail))
	group.GET("/visits/:id/loads/:load", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.load))
	group.GET("/visits/:id/weighing", validID(), identity.RequireAny("visits.read", "visits.read.own"), handle(db, API.weighing))
	group.POST("/visits/:id/start", validID(), identity.RequireAny("loads.start"), handle(db, API.start))
	group.POST("/visits/:id/complete", validID(), identity.RequireAny("loads.complete"), handle(db, API.complete))
	group.POST("/visits/:id/loads", validID(), identity.RequireAny("loads.add"), handle(db, API.addLoad))
	group.PATCH("/visits/:id/loads/:load", validID(), identity.RequireAny("loads.revise"), handle(db, API.revise))
	group.PUT("/visits/:id/vehicle-type", validID(), identity.RequireAny("loads.add"), handle(db, API.setVehicleType))
	group.POST("/visits/:id/weigh-empty", validID(), identity.RequireAny("weighings.create"), handle(db, API.weighEmpty))
	group.POST("/visits/:id/weigh", validID(), identity.RequireAny("weighings.create"), handle(db, API.weigh))
	group.POST("/visits/:id/exit", validID(), identity.RequireAny("gate_out.create"), handle(db, API.exit))
	group.GET("/visits/:id/audit", validID(), identity.RequireAny("audit.read"), handle(db, API.audit))
	group.GET("/visits/:id/revisions", validID(), identity.RequireAny("audit.read"), handle(db, API.revisions))
}
