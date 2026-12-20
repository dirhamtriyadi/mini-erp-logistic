package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"mini-erp/backend/seeders"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type testClient struct {
	t      *testing.T
	router *gin.Engine
}

func (c testClient) request(method, path, token string, body any, status int) []byte {
	c.t.Helper()
	encoded, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(encoded))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	out := httptest.NewRecorder()
	c.router.ServeHTTP(out, req)
	if out.Code != status {
		c.t.Fatalf("%s %s: got %d want %d: %s", method, path, out.Code, status, out.Body.String())
	}
	if status == 201 && out.Header().Get("Location") == "" {
		c.t.Fatal("201 response missing Location")
	}
	if status == 204 {
		if out.Body.Len() != 0 {
			c.t.Fatal("204 response must be empty")
		}
		return nil
	}
	var envelope struct {
		Success   bool                   `json:"success"`
		Data      json.RawMessage        `json:"data"`
		Meta      json.RawMessage        `json:"meta"`
		Error     *struct{ Code string } `json:"error"`
		RequestID string                 `json:"request_id"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &envelope); err != nil {
		c.t.Fatal(err)
	}
	if envelope.RequestID == "" || envelope.RequestID != out.Header().Get("X-Request-ID") {
		c.t.Fatal("missing request ID")
	}
	if status >= 400 {
		if envelope.Success || envelope.Error == nil {
			c.t.Fatal("invalid error envelope")
		}
		return out.Body.Bytes()
	}
	if !envelope.Success {
		c.t.Fatal("invalid success envelope")
	}
	if len(envelope.Meta) > 0 {
		return out.Body.Bytes()
	}
	return envelope.Data
}
func setup(t *testing.T) (*gorm.DB, identity.Auth, testClient, string) {
	db := testutil.Database(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "test-secret-at-least-thirty-two-characters")
	t.Setenv("APP_ENV", "test")
	t.Setenv("WEB_ORIGIN", "http://localhost:3000")
	issuer := identity.Auth{DB: db, Secret: []byte("test-secret-at-least-thirty-two-characters")}
	var admin identity.User
	if err := db.Where("username = ?", seeders.InitialAdminUsername).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	token, err := issuer.Issue(admin)
	if err != nil {
		t.Fatal(err)
	}
	return db, issuer, testClient{t, New(db)}, token
}
func TestDynamicRBACPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	var p []identity.Permission
	db.Find(&p)
	ids := map[string]uint{}
	for _, permission := range p {
		ids[permission.Key] = permission.ID
	}
	var created identity.User
	json.Unmarshal(c.request("POST", "/admin/users", admin, gin.H{"name": "Direct User", "username": "direct", "password": "InitialPassword123!", "permission_ids": []uint{ids["dashboard.read"]}}, 201), &created)
	var user identity.User
	db.First(&user, created.ID)
	token, _ := issuer.Issue(user)
	c.request("GET", "/admin/dashboard", token, nil, 200)
	c.request("GET", "/admin/roles", token, nil, 403)
	var me identity.Principal
	json.Unmarshal(c.request("GET", "/me", token, nil, 200), &me)
	if len(me.Roles) != 0 || !me.Can("dashboard.read") {
		t.Fatal("direct permission without role failed")
	}
	var role identity.Role
	json.Unmarshal(c.request("POST", "/admin/roles", admin, gin.H{"name": "Auditor baru", "permission_ids": []uint{ids["reports.export"]}}, 201), &role)
	path := fmtPath("/admin/users/%d/access", user.ID)
	c.request("PUT", path, admin, gin.H{"role_ids": []uint{role.ID}, "permission_ids": []uint{ids["dashboard.read"]}}, 200)
	json.Unmarshal(c.request("GET", "/me", token, nil, 200), &me)
	if !me.Can("reports.export") || !me.Can("dashboard.read") {
		t.Fatal("role/direct union missing")
	}
	c.request("PUT", fmtPath("/admin/roles/%d", role.ID), admin, gin.H{"name": "Auditor diubah", "permission_ids": []uint{}}, 200)
	c.request("GET", "/admin/report.xlsx", token, nil, 403)
	c.request("GET", "/admin/dashboard", token, nil, 200)
	// Invalid replacements must roll back, retaining existing direct grants.
	c.request("PUT", path, admin, gin.H{"role_ids": []uint{999999}, "permission_ids": []uint{}}, 422)
	c.request("GET", "/admin/dashboard", token, nil, 200)
	c.request("PUT", path, admin, gin.H{"role_ids": []uint{}, "permission_ids": []uint{}}, 200)
	c.request("GET", "/admin/dashboard", token, nil, 403)
	// Two roles combine, and direct grants survive role deletion.
	c.request("PUT", fmtPath("/admin/roles/%d", role.ID), admin, gin.H{"name": "Auditor diubah", "permission_ids": []uint{ids["dashboard.read"]}}, 200)
	var second identity.Role
	json.Unmarshal(c.request("POST", "/admin/roles", admin, gin.H{"name": "Pembaca barang", "permission_ids": []uint{ids["items.read"]}}, 201), &second)
	c.request("PUT", path, admin, gin.H{"role_ids": []uint{role.ID, second.ID}, "permission_ids": []uint{ids["dashboard.read"]}}, 200)
	c.request("GET", "/items", token, nil, 200)
	c.request("DELETE", fmtPath("/admin/roles/%d", role.ID), admin, nil, 204)
	c.request("GET", "/admin/dashboard", token, nil, 200)
	c.request("POST", "/me/password", token, gin.H{"current_password": "InitialPassword123!", "new_password": "ChangedPassword456!"}, 204)
	c.request("GET", "/me", token, nil, 401)
	c.request("POST", "/auth/login", "", gin.H{"username": "direct", "password": "InitialPassword123!"}, 401)
	var session struct{ Token string }
	json.Unmarshal(c.request("POST", "/auth/login", "", gin.H{"username": "direct", "password": "ChangedPassword456!"}, 200), &session)
	c.request("PATCH", fmtPath("/admin/users/%d", user.ID), admin, gin.H{"name": "Direct User", "active": false}, 200)
	c.request("GET", "/me", session.Token, nil, 401)
	c.request("PATCH", fmtPath("/admin/users/%d", user.ID), admin, gin.H{"name": "Direct User", "active": true}, 200)
	c.request("GET", "/me", session.Token, nil, 401)
}
func TestOwnershipAndOTPPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	user, err := issuer.OTPUser("+628222222222")
	if err != nil {
		t.Fatal(err)
	}
	token, _ := issuer.Issue(user)
	exp := catalog.Expedition{Name: "Test"}
	db.Create(&exp)
	visit, err := (visits.Visits{DB: db}).Register(visits.Register{Plate: "B1234ZZ", DriverName: "Other Driver", ExpeditionID: exp.ID}, "+628111111111")
	if err != nil {
		t.Fatal(err)
	}
	c.request("GET", "/visits/"+visit.ID, token, nil, 404)
	c.request("GET", "/admin/dashboard", token, nil, 403)
	var page struct{ Data []visits.Visit }
	json.Unmarshal(c.request("GET", "/visits", token, nil, 200), &page)
	if len(page.Data) != 0 {
		t.Fatal("ownership leaked")
	}
	c.request("POST", "/visits/"+visit.ID+"/exit", token, gin.H{}, 403)
	c.request("POST", "/visits", token, gin.H{"plate": "B5678AA", "driver_name": "Own Driver", "expedition_id": exp.ID}, 410)
	own, err := (visits.Visits{DB: db}).Register(visits.Register{Plate: "B5678AA", DriverName: "Own Driver", ExpeditionID: exp.ID}, user.Phone)
	if err != nil {
		t.Fatal(err)
	}
	if own.Phone != user.Phone {
		t.Fatal("unverified phone registered")
	}
	c.request("GET", "/visits/"+own.ID, token, nil, 200)
	c.request("PUT", fmtPath("/admin/users/%d/access", user.ID), admin, gin.H{"role_ids": []uint{}, "permission_ids": []uint{}}, 200)
	if _, err = issuer.OTPUser(user.Phone); err != nil {
		t.Fatal(err)
	}
	c.request("GET", "/visits", token, nil, 403) // OTP login cannot restore a revoked role.
	code, err := issuer.RequestOTP(user.Phone)
	if err != nil {
		t.Fatal(err)
	}
	if issuer.VerifyOTP(user.Phone, "000invalid") {
		t.Fatal("invalid OTP accepted")
	}
	if !issuer.VerifyOTP(user.Phone, code) {
		t.Fatal("valid OTP rejected")
	}
	if issuer.VerifyOTP(user.Phone, code) {
		t.Fatal("OTP replay accepted")
	}
	c.request("GET", "/visits/not-a-uuid", admin, nil, 400)
}

func fmtPath(format string, id uint) string { return fmt.Sprintf(format, id) }
