package identity

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// A missing UI control is not sufficient: even direct HTTP calls cannot mutate
// the permission catalog. No DB is supplied, so a write handler must never run.
func TestPermissionCatalogReadOnlyRoutes(t *testing.T) {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	RegisterRoutes(r.Group("/api/v1"), nil)
	paths := []string{"/api/v1/admin/permissions", "/api/v1/admin/permissions/1"}
	for _, path := range paths {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			t.Run(method+path, func(t *testing.T) {
				response := httptest.NewRecorder()
				r.ServeHTTP(response, httptest.NewRequest(method, path, nil))
				if response.Code != http.StatusMethodNotAllowed {
					t.Fatalf("got %d, want 405", response.Code)
				}
			})
		}
	}
	for _, path := range []string{"/api/v1/admin/permissions", "/api/v1/admin/permissions/:permission"} {
		found := false
		for _, route := range r.Routes() {
			if route.Method == http.MethodGet && route.Path == path {
				found = true
			}
		}
		if !found {
			t.Errorf("catalog read route missing: %s", path)
		}
	}
}
