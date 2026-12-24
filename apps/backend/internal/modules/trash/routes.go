package trash

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
)

func RegisterRoutes(group *gin.RouterGroup, db *gorm.DB) {
	for _, action := range []string{"list", "restore", "purge"} {
		permission := "trash." + action
		if action == "list" {
			permission = "trash.read"
		}
		handler := func(c *gin.Context) {
			resource := c.Param("resource")
			if resource == "vehicles" || resource == "visits" {
				p := identity.Current(c)
				allowed := p.Can(resource + "." + action)
				if action == "list" {
					allowed = p.Can(resource+".delete") || p.Can(resource+".restore") || p.Can(resource+".purge")
				}
				if !allowed {
					response.Error(c, 403, "Tidak memiliki izin untuk tindakan ini", nil)
					return
				}
				a := API{Handler: httpx.New(httpx.DB(c, db)), Resource: resource}
				if action == "list" {
					a.operationList(c)
				} else {
					a.operationMutate(c, action)
				}
				return
			}
			if action != "list" && !identity.Current(c).Can("trash."+action) {
				response.Error(c, 403, "Tidak memiliki izin Sampah", nil)
				return
			}
			key, ok := map[string]string{"users": "access.manage", "roles": "access.manage", "items": "items.manage", "expeditions": "expeditions.manage", "vehicle_types": "vehicle_types.manage"}[resource]
			if !ok {
				response.Error(c, 404, "Jenis sampah tidak tersedia", nil)
				return
			}
			if !identity.Current(c).Can(key) {
				response.Error(c, 403, "Tidak memiliki akses untuk jenis data ini", nil)
				return
			}
			a := API{Handler: httpx.New(httpx.DB(c, db)), Resource: resource}
			if action == "list" {
				a.list(c)
			} else {
				a.mutate(c, action)
			}
		}
		if action == "list" {
			group.GET("/admin/trash/:resource", identity.RequireAny(permission), handler)
		} else {
			group.POST("/admin/trash/:resource/"+action, identity.RequireAny("trash.read"), handler)
		}
	}
}
