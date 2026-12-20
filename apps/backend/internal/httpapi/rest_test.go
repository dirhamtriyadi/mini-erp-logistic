package httpapi

import (
	"encoding/json"
	"fmt"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/httpx"
	"net/http/httptest"
	"strings"
	"testing"

	"mini-erp/backend/seeders"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/swag"
)

func TestPaginationAndCRUDPostgres(t *testing.T) {
	db, _, c, token := setup(t)
	var ids []uint
	for i, name := range []string{"Same", "Same", "Zebra", "100% real", "100X real"} {
		var item catalog.Item
		json.Unmarshal(c.request("POST", "/admin/items", token, gin.H{"code": fmt.Sprintf("T%d", i), "name": name, "unit": "PCS"}, 201), &item)
		ids = append(ids, item.ID)
	}
	type itemPage struct {
		Data  []catalog.Item
		Meta  httpx.Pagination
		Links httpx.PageLinks
	}
	var page itemPage
	json.Unmarshal(c.request("GET", "/items?per_page=1&sort_by=name&order=asc&q=Same", token, nil, 200), &page)
	if len(page.Data) != 1 || page.Data[0].ID != ids[0] || page.Meta.Total != 2 || page.Meta.TotalPages != 2 || page.Meta.From != 1 || page.Meta.To != 1 || !page.Meta.HasNext || page.Links.Next == nil {
		t.Fatalf("bad first page: %+v", page)
	}
	json.Unmarshal(c.request("GET", strings.TrimPrefix(*page.Links.Next, "/api/v1"), token, nil, 200), &page)
	if page.Data[0].ID != ids[1] || page.Meta.HasNext || !page.Meta.HasPrevious {
		t.Fatalf("bad next page: %+v", page)
	}
	json.Unmarshal(c.request("GET", "/items?per_page=1&sort_by=name&order=desc&q=Same", token, nil, 200), &page)
	if page.Data[0].ID != ids[1] {
		t.Fatal("unstable descending tie break")
	}
	json.Unmarshal(c.request("GET", "/items?q=100%25", token, nil, 200), &page)
	if page.Meta.Total != 1 || page.Data[0].ID != ids[3] {
		t.Fatal("search wildcard was not literal")
	}
	raw := c.request("GET", "/items?page=100&per_page=2", token, nil, 200)
	json.Unmarshal(raw, &page)
	if len(page.Data) != 0 || page.Meta.From != 0 || page.Meta.To != 0 || !strings.Contains(string(raw), `"data":[]`) {
		t.Fatal("empty page must contain [] and zero bounds")
	}
	for _, query := range []string{"page=0", "page=x", "page=1000001", "per_page=101", "per_page=0", "page=1&page=2", "sort_by=password_hash", "order=drop", "active=1", "unknown=yes", "q=" + strings.Repeat("a", 101)} {
		c.request("GET", "/items?"+query, token, nil, 400)
	}
	path := fmtPath("/admin/items/%d", ids[0])
	c.request("PATCH", path, token, gin.H{"active": false}, 200)
	json.Unmarshal(c.request("GET", "/items?active=false", token, nil, 200), &page)
	if page.Meta.Total != 1 || page.Data[0].Active {
		t.Fatal("partial false update or filter failed")
	}
	c.request("PATCH", path, token, gin.H{}, 422)
	c.request("GET", fmtPath("/items/%d", ids[0]), token, nil, 200)
	c.request("DELETE", path, token, nil, 204)
	c.request("GET", fmtPath("/items/%d", ids[0]), token, nil, 404)
	c.request("DELETE", path, token, nil, 404)
	c.request("POST", "/admin/items", token, gin.H{"code": "T1", "name": "Duplicate", "unit": "PCS"}, 409)
	var exp catalog.Expedition
	json.Unmarshal(c.request("POST", "/admin/expeditions", token, gin.H{"name": "Transport"}, 201), &exp)
	c.request("GET", fmtPath("/expeditions/%d", exp.ID), token, nil, 200)
	c.request("PATCH", fmtPath("/admin/expeditions/%d", exp.ID), token, gin.H{"phone": "123"}, 200)
	_, err := (visits.Visits{DB: db}).Register(visits.Register{Plate: "B1234Q", DriverName: "Driver", ExpeditionID: exp.ID}, "+628123456789")
	if err != nil {
		t.Fatal(err)
	}
	c.request("DELETE", fmtPath("/admin/expeditions/%d", exp.ID), token, nil, 204)
	c.request("POST", "/admin/trash/expeditions/purge", token, gin.H{"ids": []uint{exp.ID}}, 409)
	c.request("POST", "/admin/trash/expeditions/restore", token, gin.H{"ids": []uint{exp.ID}}, 200)
	c.request("GET", "/visits?status=queued&sort_by=plate&order=asc", token, nil, 200)
	for _, query := range []string{"status=invalid", "from=invalid", "from=2026-12-20&to=2026-12-19"} {
		c.request("GET", "/visits?"+query, token, nil, 400)
	}
	for _, path := range []string{"/admin/users", "/admin/roles", "/admin/permissions", "/expeditions"} {
		var p struct {
			Meta httpx.Pagination
			Data []json.RawMessage
		}
		json.Unmarshal(c.request("GET", path+"?per_page=1&sort_by=id&order=desc", token, nil, 200), &p)
		if p.Meta.PerPage != 1 || len(p.Data) != 1 {
			t.Fatalf("pagination missing: %s", path)
		}
	}
}

func TestRESTErrorsPostgres(t *testing.T) {
	_, _, c, token := setup(t)
	for _, tc := range []struct {
		body, content string
		status        int
	}{
		{`null`, "application/json", 400}, {`[]`, "application/json", 400}, {`{} {}`, "application/json", 400},
		{`{"unknown":1}`, "application/json", 400}, {`{`, "application/json", 400}, {`{}`, "text/plain", 415},
		{`{}`, "application/json", 422}, {`{"code":"A","name":"B","unit":"` + strings.Repeat("x", 1<<20) + `"}`, "application/json", 413},
	} {
		req := httptest.NewRequest("POST", "/api/v1/admin/items", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.content)
		req.Header.Set("Authorization", "Bearer "+token)
		out := httptest.NewRecorder()
		c.router.ServeHTTP(out, req)
		var result struct {
			Success bool
			Error   struct {
				Code    string
				Details map[string][]string
			}
			RequestID string `json:"request_id"`
		}
		json.Unmarshal(out.Body.Bytes(), &result)
		if out.Code != tc.status || result.Success || result.Error.Code == "" || result.RequestID == "" {
			t.Fatalf("bad error %d: %s", out.Code, out.Body.String())
		}
		if tc.status == 422 && len(result.Error.Details["code"]) == 0 {
			t.Fatal("missing field validation details")
		}
	}
	c.request("GET", "/missing", token, nil, 404)
	c.request("PUT", "/items", token, nil, 405)
	c.request("GET", "/items", "", nil, 401)
}

func TestSoftDeletedUserPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	var user identity.User
	json.Unmarshal(c.request("POST", "/admin/users", admin, gin.H{"name": "Delete me", "username": "deleted", "password": "InitialPassword123!"}, 201), &user)
	token, _ := issuer.Issue(user)
	c.request("DELETE", fmtPath("/admin/users/%d", user.ID), admin, nil, 204)
	c.request("GET", fmtPath("/admin/users/%d", user.ID), admin, nil, 404)
	c.request("GET", "/me", token, nil, 401)
	c.request("POST", "/auth/login", "", gin.H{"username": "deleted", "password": "InitialPassword123!"}, 401)
	if err := db.Unscoped().First(&user, user.ID).Error; err != nil || !user.DeletedAt.Valid {
		t.Fatal("user history removed")
	}
	var initial identity.User
	db.Where("username = ?", seeders.InitialAdminUsername).First(&initial)
	db.Delete(&initial)
	if err := seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&identity.User{}).Where("username = ?", seeders.InitialAdminUsername).Count(&count)
	if count != 0 {
		t.Fatal("seeding resurrected deleted admin")
	}
}

func TestSwaggerMatchesRoutes(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	gin.SetMode(gin.TestMode)
	r := New(nil)
	raw, err := swag.ReadDoc()
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths   map[string]map[string]json.RawMessage
		Swagger string
	}
	if err = json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatal(err)
	}
	if spec.Swagger != "2.0" {
		t.Fatal("missing Swagger version")
	}
	for _, route := range r.Routes() {
		if strings.HasPrefix(route.Path, "/swagger/") {
			continue
		}
		parts := strings.Split(route.Path, "/")
		for i, p := range parts {
			if strings.HasPrefix(p, ":") {
				parts[i] = "{" + p[1:] + "}"
			}
		}
		path := strings.Join(parts, "/")
		if len(spec.Paths[path][strings.ToLower(route.Method)]) == 0 {
			t.Errorf("undocumented route: %s %s", route.Method, path)
		}
	}
	for _, path := range []string{"/swagger/index.html", "/swagger/doc.json"} {
		out := httptest.NewRecorder()
		r.ServeHTTP(out, httptest.NewRequest("GET", path, nil))
		if out.Code != 200 {
			t.Fatalf("Swagger inaccessible: %s: %d", path, out.Code)
		}
	}
}

// Catalog keys are application contracts; access.manage may assign but not edit them.
func TestPermissionCatalogReadOnlyPostgres(t *testing.T) {
	db, _, c, token := setup(t)
	var before []identity.Permission
	if err := db.Order("id").Find(&before).Error; err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/admin/permissions", fmt.Sprintf("/admin/permissions/%d", before[0].ID)} {
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			c.request(method, path, token, gin.H{"key": "changed.key", "name": "Changed"}, 405)
		}
	}
	var after []identity.Permission
	if err := db.Order("id").Find(&after).Error; err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(before)
	b, _ := json.Marshal(after)
	if string(a) != string(b) {
		t.Fatal("catalog changed through API")
	}
	c.request("GET", "/admin/permissions", token, nil, 200)
	c.request("GET", fmt.Sprintf("/admin/permissions/%d", before[0].ID), token, nil, 200)
}
