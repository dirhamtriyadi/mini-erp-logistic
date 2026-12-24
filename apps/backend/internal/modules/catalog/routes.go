package catalog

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
	group.GET("/items", identity.RequireAny("items.read", "items.manage"), handle(db, API.items))
	group.GET("/items/:item", identity.RequireAny("items.read", "items.manage"), handle(db, API.item))
	group.GET("/vehicle-types", identity.RequireAny("vehicle_types.read", "vehicle_types.manage"), handle(db, API.vehicleTypes))
	group.GET("/vehicle-types/:vehicle_type", identity.RequireAny("vehicle_types.read", "vehicle_types.manage"), handle(db, API.vehicleType))
	group.POST("/admin/vehicle-types", identity.RequireAny("vehicle_types.manage"), handle(db, API.createVehicleType))
	group.PATCH("/admin/vehicle-types/:vehicle_type", identity.RequireAny("vehicle_types.manage"), handle(db, API.updateVehicleType))
	group.DELETE("/admin/vehicle-types/:vehicle_type", identity.RequireAny("vehicle_types.manage"), handle(db, API.deleteVehicleType))
	group.GET("/expeditions", identity.RequireAny("expeditions.read", "expeditions.manage"), handle(db, API.expeditions))
	group.GET("/expeditions/:expedition", identity.RequireAny("expeditions.read", "expeditions.manage"), handle(db, API.expedition))
	group.POST("/admin/items", identity.RequireAny("items.manage"), handle(db, API.createItem))
	group.POST("/admin/expeditions", identity.RequireAny("expeditions.manage"), handle(db, API.createExpedition))
	group.PATCH("/admin/items/:item", identity.RequireAny("items.manage"), handle(db, API.updateItem))
	group.DELETE("/admin/items/:item", identity.RequireAny("items.manage"), handle(db, API.deleteItem))
	group.PATCH("/admin/expeditions/:expedition", identity.RequireAny("expeditions.manage"), handle(db, API.updateExpedition))
	group.DELETE("/admin/expeditions/:expedition", identity.RequireAny("expeditions.manage"), handle(db, API.deleteExpedition))
}
