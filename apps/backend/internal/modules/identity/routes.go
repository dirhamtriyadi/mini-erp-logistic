package identity

import (
	"mini-erp/backend/internal/platform/httpx"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type API struct {
	httpx.Handler
	Auth Auth
}

func handle(db *gorm.DB, fn func(API, *gin.Context), senders ...OTPSender) gin.HandlerFunc {
	return func(c *gin.Context) {
		database := httpx.DB(c, db)
		a := API{Handler: httpx.New(database)}
		a.Auth = NewAuth(database)
		if len(senders) > 0 {
			a.Auth.Sender = senders[0]
		}
		fn(a, c)
	}
}
func RegisterRoutes(group *gin.RouterGroup, db *gorm.DB) {
	group.GET("/me", handle(db, API.me))
	group.POST("/me/password", handle(db, API.changePassword))
	group.GET("/admin/permissions", RequireAny("access.manage"), handle(db, API.permissions))
	group.GET("/admin/permissions/:permission", RequireAny("access.manage"), handle(db, API.permission))
	group.GET("/admin/roles", RequireAny("access.manage"), handle(db, API.roles))
	group.GET("/admin/roles/:role", RequireAny("access.manage"), handle(db, API.role))
	group.POST("/admin/roles", RequireAny("access.manage"), handle(db, API.createRole))
	group.PUT("/admin/roles/:role", RequireAny("access.manage"), handle(db, API.updateRole))
	group.DELETE("/admin/roles/:role", RequireAny("access.manage"), handle(db, API.deleteRole))
	group.GET("/admin/users", RequireAny("access.manage"), handle(db, API.users))
	group.GET("/admin/users/:user", RequireAny("access.manage"), handle(db, API.user))
	group.POST("/admin/users/:user/reset-password", RequireAny("access.manage"), RequireAny("users.reset_password"), handle(db, API.resetPassword))
	group.POST("/admin/users", RequireAny("access.manage"), handle(db, API.createUser))
	group.PUT("/admin/users/:user/access", RequireAny("access.manage"), handle(db, API.updateUserAccess))
	group.PATCH("/admin/users/:user", RequireAny("access.manage"), handle(db, API.updateUser))
	group.DELETE("/admin/users/:user", RequireAny("access.manage"), handle(db, API.deleteUser))
}
func NewAuth(db *gorm.DB) Auth {
	return Auth{DB: db, Secret: []byte(os.Getenv("JWT_SECRET")), Production: os.Getenv("APP_ENV") == "production"}
}
func RegisterPublic(r *gin.Engine, db *gorm.DB, senders ...OTPSender) {
	group := r.Group("/api/v1", rateLimit())
	group.POST("/auth/login", handle(db, API.login))
	group.POST("/auth/driver/contact", handle(db, API.driverContact))
	group.POST("/auth/otp/request", handle(db, API.requestOTP, senders...))
	group.POST("/auth/otp/verify", handle(db, API.verifyOTP))
	group.POST("/auth/logout", handle(db, API.logout))
}
