// Package audittrail owns request attribution; the audit module owns querying history.
package audittrail

import (
	"context"
	"fmt"
	"log/slog"
	"mini-erp/backend/internal/platform/response"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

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
			route := c.FullPath()
			if route == "" {
				route = "[unmatched]"
			}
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
			if err := record("request_started", nil, nil); err != nil {
				return err
			}
			c.Next()
			if err := record("request_completed", c.Writer.Status(), time.Since(started).Milliseconds()); err != nil {
				// Started event remains durable. A missing completion is an explicit investigation signal.
				slog.Error("audit completion failed", "request_id", requestID, "status", c.Writer.Status(), "error", err)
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
