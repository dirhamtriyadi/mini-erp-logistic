package httpapi

import (
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/platform/response"
)

// Cookie-authenticated writes require a configured browser origin. The allowlist
// is explicit in every environment; never trust Host or forwarded headers here.
func requestSecurity() gin.HandlerFunc {
	allowed := map[string]bool{}
	origins := append([]string{os.Getenv("WEB_ORIGIN"), os.Getenv("API_PUBLIC_ORIGIN")}, strings.Split(os.Getenv("WEB_ALLOWED_ORIGINS"), ",")...)
	for _, value := range origins {
		origin := strings.TrimSuffix(strings.TrimSpace(value), "/")
		u, err := url.Parse(origin)
		if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" {
			allowed[origin] = true
		}
	}
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		if c.Request.Method != "GET" && c.Request.Method != "HEAD" && c.GetHeader("Authorization") == "" {
			origin := c.GetHeader("Origin")
			if origin != "" && !allowed[origin] {
				response.Error(c, 403, "Origin browser tidak diizinkan oleh konfigurasi server", nil)
				return
			}
			if _, err := c.Cookie("session"); err == nil && origin == "" {
				response.Error(c, 403, "Origin wajib dikirim untuk aksi dengan sesi browser", nil)
				return
			}
		}
		c.Next()
	}
}
