// Package httpapi is the composition root; feature routes live with their modules.
package httpapi

import (
	_ "mini-erp/backend/docs"
	"mini-erp/backend/internal/modules/audit"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/reporting"
	"mini-erp/backend/internal/modules/trash"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/modules/whatsapp"
	"mini-erp/backend/internal/platform/audittrail"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

type API struct{ httpx.Handler }

func New(db *gorm.DB, services ...*whatsapp.Service) *gin.Engine {
	var messaging *whatsapp.Service
	if len(services) > 0 {
		messaging = services[0]
	}
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(requestID())
	r.HandleMethodNotAllowed = true
	configureProxies(r)
	r.Use(audittrail.Middleware(db))
	r.Use(recovery())
	r.Use(requestSecurity())
	r.NoRoute(func(c *gin.Context) { response.Error(c, 404, "Endpoint tidak ditemukan", nil) })
	r.NoMethod(func(c *gin.Context) { response.Error(c, 405, "Metode HTTP tidak diizinkan", nil) })
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/doc.json")))
	r.GET("/healthz", API{httpx.New(db)}.health)
	if messaging != nil {
		identity.RegisterPublic(r, db, messaging)
	} else {
		identity.RegisterPublic(r, db)
	}
	api := r.Group("/api/v1", identity.NewAuth(db).Middleware())
	identity.RegisterRoutes(api, db)
	catalog.RegisterRoutes(api, db)
	visits.RegisterRoutes(api, db)
	reporting.RegisterRoutes(api, db)
	trash.RegisterRoutes(api, db)
	audit.RegisterRoutes(api, db)
	whatsapp.RegisterRoutes(api, messaging)
	return r
}
