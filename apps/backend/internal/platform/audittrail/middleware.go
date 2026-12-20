// Package audittrail owns request attribution; the audit module owns querying history.
package audittrail

import (
	"context"
	"fmt"
	"log/slog"
	"mini-erp/backend/internal/platform/response"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Access logs have independent Docker retention; they never contain request bodies,
// raw URLs/query strings, credentials, or arbitrary unmatched paths.
var accessLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

const ExportRoute = "/api/v1/admin/report.xlsx"

func importantRequest(method, route string) bool {
	return (method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions) || route == ExportRoute
}

// ImportantHistory also filters legacy polling rows without modifying immutable history.
const ImportantHistory = "(kind = 'data_change' OR method NOT IN ('GET','HEAD','OPTIONS') OR route = '" + ExportRoute + "' OR status >= 400)"

func limited(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// With a pinned connection, attribution cannot leak to concurrent requests.
// Session values are cleared before the connection returns to the pool.
func Middleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/healthz" || strings.HasPrefix(c.Request.URL.Path, "/swagger/") {
			c.Next()
			return
		}
		started := time.Now()
		requestID := c.GetString("request_id")
		route := c.FullPath()
		if route == "" {
			route = "[unmatched]"
		}
		important := importantRequest(c.Request.Method, route)
		defer func() {
			accessLogger.Info("http_access",
				"request_id", requestID, "method", c.Request.Method,
				"route", route, "status", c.Writer.Status(),
				"duration_ms", time.Since(started).Milliseconds(),
				"actor_id", c.GetUint("audit_actor_id"),
				"ip_address", limited(c.ClientIP(), 64))
		}()
		err := db.WithContext(c.Request.Context()).Connection(func(conn *gorm.DB) error {
			clean := conn.WithContext(context.Background())
			if err := conn.Exec("SELECT set_config('aruslog.request_id',?,false),set_config('aruslog.actor_id','',false),set_config('aruslog.actor_name','anonymous',false)", requestID).Error; err != nil {
				return err
			}
			defer func() {
				if err := clean.Exec("RESET aruslog.request_id; RESET aruslog.actor_id; RESET aruslog.actor_name").Error; err != nil {
					slog.Error("audit connection reset failed", "request_id", requestID, "error", err)
				}
			}()
			c.Set("request_db", conn)
			record := func(kind string, status any, duration any) error {
				actor, _ := c.Get("audit_actor_id")
				name := c.GetString("audit_actor_name")
				if name == "" {
					name = "anonymous"
				}
				resourceID := c.Param("id")
				for _, key := range []string{"user", "role", "permission", "item", "expedition"} {
					if c.Param(key) != "" {
						resourceID = c.Param(key)
					}
				}
				return clean.Exec(`INSERT INTO activity_logs(kind,request_id,actor_id,actor_name,attempted_subject,action,resource_id,method,route,status,ip_address,user_agent,duration_ms) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, kind, requestID, actor, name, limited(c.GetString("audit_subject"), 128), c.Request.Method+" "+route, limited(resourceID, 128), c.Request.Method, route, status, limited(c.ClientIP(), 64), limited(c.GetHeader("User-Agent"), 512), duration).Error
			}
			// Writes and exports must have a durable start before executing.
			if important {
				if err := record("request_started", nil, nil); err != nil {
					return err
				}
			}
			c.Next()
			// Routine successful reads belong only to technical access logs.
			// Failed reads (including auth/RBAC denials) remain durable audit events.
			if important || c.Writer.Status() >= 400 {
				if err := record("request_completed", c.Writer.Status(), time.Since(started).Milliseconds()); err != nil {
					slog.Error("audit completion failed", "request_id", requestID, "status", c.Writer.Status(), "error", err)
				}
			}
			return nil
		})
		if err != nil {
			slog.Error("audit unavailable", "request_id", requestID, "error", err)
			if !c.Writer.Written() {
				response.Error(c, 503, "Audit log tidak tersedia; permintaan tidak diproses", nil)
			} else {
				c.Abort()
			}
		}
	}
}

// SetActor is called only after authentication has verified the user.
func SetActor(c *gin.Context, id uint, name string) bool {
	c.Set("audit_actor_id", id)
	c.Set("audit_actor_name", name)
	if value, ok := c.Get("request_db"); ok {
		if err := value.(*gorm.DB).Exec("SELECT set_config('aruslog.actor_id',?,false),set_config('aruslog.actor_name',?,false)", fmt.Sprint(id), name).Error; err != nil {
			response.Error(c, 503, "Audit log tidak tersedia", nil)
			return false
		}
	}
	return true
}

// Driver contact sessions are not verified user accounts. Never assign a user ID.
func SetDriverActor(c *gin.Context, sessionID string) bool {
	name := "driver-session:" + sessionID
	c.Set("audit_actor_name", name)
	if value, ok := c.Get("request_db"); ok {
		if err := value.(*gorm.DB).Exec("SELECT set_config('aruslog.actor_id','',false),set_config('aruslog.actor_name',?,false)", name).Error; err != nil {
			response.Error(c, 503, "Audit log tidak tersedia; permintaan tidak diproses", nil)
			return false
		}
	}
	return true
}
