package httpapi

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestClientIPTrustBoundary(t *testing.T) {
	for _, tc := range []struct{ name, trusted, remote, forwarded, want string }{
		{"direct peer", "", "192.168.1.7:12000", "203.0.113.8", "192.168.1.7"},
		{"untrusted peer", "172.30.250.2", "172.20.0.4:12000", "203.0.113.8", "172.20.0.4"},
		{"trusted edge LAN", "172.30.250.2", "172.30.250.2:12000", "192.168.1.7", "192.168.1.7"},
		{"trusted edge IPv6", "172.30.250.2", "172.30.250.2:12000", "2001:db8::7", "2001:db8::7"},
		{"invalid header", "172.30.250.2", "172.30.250.2:12000", "invalid", "172.30.250.2"},
		{"untrusted earlier hop", "172.30.250.2", "172.30.250.2:12000", "203.0.113.8, 192.168.1.7", "192.168.1.7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", tc.trusted)
			r := gin.New()
			configureProxies(r)
			r.GET("/", func(c *gin.Context) { c.String(200, c.ClientIP()) })
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tc.remote
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			req.Header.Set("X-Real-IP", "198.51.100.99")
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, req)
			if recorder.Body.String() != tc.want {
				t.Fatalf("got %s want %s", recorder.Body.String(), tc.want)
			}
		})
	}
}
