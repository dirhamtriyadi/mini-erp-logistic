package httpapi

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBrowserOriginAllowlist(t *testing.T) {
	t.Setenv("WEB_ORIGIN", "http://192.168.1.34:3001")
	t.Setenv("API_PUBLIC_ORIGIN", "http://192.168.1.34:8081")
	t.Setenv("WEB_ALLOWED_ORIGINS", " http://localhost:3001/, http://127.0.0.1:3001 , *, null, https://bad.invalid/path")
	r := gin.New()
	r.Use(requestSecurity())
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		r.Handle(method, "/action", func(c *gin.Context) { c.Status(204) })
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		for _, origin := range []string{"http://localhost:3001", "http://127.0.0.1:3001", "http://192.168.1.34:3001", "http://192.168.1.34:8081", "http://localhost:3000", "http://localhost:3001.evil.invalid", "https://bad.invalid", "http://evil.invalid", "null", ""} {
			t.Run(method+origin, func(t *testing.T) {
				req := httptest.NewRequest(method, "/action", nil)
				req.AddCookie(&http.Cookie{Name: "session", Value: "test-session"})
				req.Header.Set("Origin", origin)
				out := httptest.NewRecorder()
				r.ServeHTTP(out, req)
				want := 403
				for _, value := range []string{"http://localhost:3001", "http://127.0.0.1:3001", "http://192.168.1.34:3001", "http://192.168.1.34:8081"} {
					if origin == value {
						want = 204
					}
				}
				if out.Code != want {
					t.Fatalf("got %d, want %d: %s", out.Code, want, out.Body.String())
				}
			})
		}
	}
	req := httptest.NewRequest("POST", "/action", nil)
	req.Header.Set("Authorization", "Bearer native-client-token")
	out := httptest.NewRecorder()
	r.ServeHTTP(out, req)
	if out.Code != 204 {
		t.Fatal("native bearer request requires browser origin")
	}
}

func TestProductionHasNoImplicitLocalOrigins(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("WEB_ORIGIN", "https://erp.example.com")
	t.Setenv("API_PUBLIC_ORIGIN", "")
	t.Setenv("WEB_ALLOWED_ORIGINS", "")
	r := gin.New()
	r.Use(requestSecurity())
	r.POST("/action", func(c *gin.Context) { c.Status(204) })
	for _, origin := range []string{"http://localhost:3001", "http://192.168.1.34:3001", "https://erp.example.com"} {
		req := httptest.NewRequest("POST", "/action", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: "test-session"})
		req.Header.Set("Origin", origin)
		out := httptest.NewRecorder()
		r.ServeHTTP(out, req)
		want := 403
		if origin == "https://erp.example.com" {
			want = 204
		}
		if out.Code != want {
			t.Fatalf("%s: got %d want %d", origin, out.Code, want)
		}
	}
}
