package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"mini-erp/backend/internal/modules/audit"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
)

func TestActivityLogPostgres(t *testing.T) {
	db, issuer, c, token := setup(t)
	var admin identity.User
	db.Where("username = ?", "admin").First(&admin)
	var item catalog.Item
	json.Unmarshal(c.request("POST", "/admin/items", token, gin.H{"code": "AUDIT", "name": "Before", "unit": "PCS"}, 201), &item)
	c.request("PATCH", fmtPath("/admin/items/%d", item.ID), token, gin.H{"name": "After"}, 200)
	var change audit.ActivityLog
	if err := db.Where("resource = ? AND resource_id = ? AND action = ?", "items", fmt.Sprint(item.ID), "update").First(&change).Error; err != nil {
		t.Fatal(err)
	}
	if change.ActorID == nil || *change.ActorID != admin.ID || change.ActorName != admin.Name || change.RequestID == "" {
		t.Fatalf("missing actor attribution: %+v", change)
	}
	if !strings.Contains(string(change.BeforeData), `"Before"`) || !strings.Contains(string(change.AfterData), `"After"`) || !strings.Contains(string(change.AfterData), `"AUDIT"`) {
		t.Fatal("before/after snapshots incorrect")
	}
	var events []audit.ActivityLog
	db.Where("request_id = ?", change.RequestID).Order("id").Find(&events)
	if len(events) != 3 || events[0].Kind != "request_started" || events[2].Kind != "request_completed" || events[2].Status == nil || *events[2].Status != 200 {
		t.Fatalf("request/change correlation incorrect: %+v", events)
	}
	var page struct {
		Data []audit.ActivityLog
		Meta struct{ Total int64 }
	}
	json.Unmarshal(c.request("GET", "/admin/activity-logs?kind=data_change&resource=items&request_id="+change.RequestID, token, nil, 200), &page)
	if page.Meta.Total != 1 || len(page.Data) != 1 {
		t.Fatal("audit filters failed")
	}
	c.request("GET", fmt.Sprintf("/admin/activity-logs/%d", change.ID), token, nil, 200)
	c.request("GET", "/admin/activity-logs?status=x", token, nil, 400)
	c.request("GET", "/admin/activity-logs?kind=invalid", token, nil, 400)
	c.request("GET", "/admin/activity-logs?from=bad", token, nil, 400)
	c.request("GET", "/admin/activity-logs?from=2026-12-20&to=2026-12-19", token, nil, 400)
	// A user without audit.read cannot inspect the log, and the denial is logged.
	user := identity.User{Name: "No audit", Username: "no-audit", Active: true}
	db.Create(&user)
	other, _ := issuer.Issue(user)
	c.request("GET", "/admin/activity-logs", other, nil, 403)
	var denied audit.ActivityLog
	db.Where("kind='request_completed' AND actor_id = ? AND status=403", user.ID).First(&denied)
	if denied.ID == 0 {
		t.Fatal("permission denial was not recorded")
	}
	c.request("POST", "/auth/login", "", gin.H{"username": "admin", "password": "DoNotStoreThisPassword"}, 401)
	var failed audit.ActivityLog
	db.Where("kind='request_completed' AND route='/api/v1/auth/login' AND status=401").First(&failed)
	if failed.ID == 0 || failed.AttemptedSubject != "username:admin" {
		t.Fatal("failed login missing")
	}
	c.request("POST", "/auth/logout", token, nil, 204)
	var logout audit.ActivityLog
	db.Where("kind='request_completed' AND route='/api/v1/auth/logout'").Last(&logout)
	if logout.ActorID == nil || *logout.ActorID != admin.ID {
		t.Fatal("logout actor missing")
	}
	c.router.GET("/api/v1/testpanic", func(ctx *gin.Context) { panic("test panic") })
	c.request("GET", "/testpanic", token, nil, 500)
	var panicLog audit.ActivityLog
	db.Where("kind='request_completed' AND route='/api/v1/testpanic' AND status=500").First(&panicLog)
	if panicLog.ID == 0 {
		t.Fatal("panic result missing from audit")
	}
	// Credential writes record a change indicator but never plaintext/hash values.
	if err := db.Model(&user).Update("password_hash", "test-sensitive-hash").Error; err != nil {
		t.Fatal(err)
	}
	var secretChange audit.ActivityLog
	db.Where("resource='users' AND resource_id=? AND action='update'", fmt.Sprint(user.ID)).First(&secretChange)
	if !secretChange.CredentialChanged {
		t.Fatal("credential change marker missing")
	}
	var raw string
	db.Raw("SELECT coalesce(jsonb_agg(to_jsonb(activity_logs))::text,'') FROM activity_logs").Scan(&raw)
	for _, secret := range []string{"DoNotStoreThisPassword", "test-sensitive-hash", "password_hash", "code_hash", token} {
		if strings.Contains(raw, secret) {
			t.Fatalf("audit leaked %s", secret)
		}
	}
	// Transaction rollback also rolls back its data-change audit.
	err := db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Model(&item).Update("name", "Rolled back").Error; e != nil {
			return e
		}
		return fmt.Errorf("rollback requested")
	})
	if err == nil {
		t.Fatal("expected rollback")
	}
	var count int64
	db.Model(&audit.ActivityLog{}).Where("after_data->>'name' = ?", "Rolled back").Count(&count)
	if count != 0 {
		t.Fatal("rolled back change appeared in audit")
	}
	// UPDATE, DELETE and TRUNCATE cannot erase history through normal DML.
	for _, sql := range []string{"UPDATE activity_logs SET actor_name='tampered'", "DELETE FROM activity_logs", "TRUNCATE activity_logs", "TRUNCATE items CASCADE"} {
		if err := db.Exec(sql).Error; err == nil {
			t.Fatalf("audit bypass allowed: %s", sql)
		}
	}
}

func TestConcurrentAuditAttributionPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	var permission identity.Permission
	db.Where("key = ?", "items.manage").First(&permission)
	var users []identity.User
	var tokens []string
	for i := 0; i < 2; i++ {
		var user identity.User
		json.Unmarshal(c.request("POST", "/admin/users", admin, gin.H{"name": fmt.Sprintf("Operator %d", i), "username": fmt.Sprintf("operator%d", i), "password": "InitialPassword123!", "permission_ids": []uint{permission.ID}}, 201), &user)
		users = append(users, user)
		db.First(&user, user.ID)
		token, _ := issuer.Issue(user)
		tokens = append(tokens, token)
	}
	sql, _ := db.DB()
	sql.SetMaxOpenConns(2)
	sql.SetMaxIdleConns(2)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.request("POST", "/admin/items", tokens[i%2], gin.H{"code": fmt.Sprintf("ACT%d", i), "name": fmt.Sprintf("User %d", i%2), "unit": "PCS"}, 201)
		}(i)
	}
	wg.Wait()
	var changes []audit.ActivityLog
	db.Where("resource='items' AND action='insert'").Find(&changes)
	if len(changes) != 10 {
		t.Fatalf("missing changes: %d", len(changes))
	}
	for _, row := range changes {
		var after struct{ Name string }
		json.Unmarshal(row.AfterData, &after)
		index := 0
		if after.Name == "User 1" {
			index = 1
		}
		if row.ActorID == nil || *row.ActorID != users[index].ID {
			t.Fatal("actor mixed between requests")
		}
	}
	// Reusing the pooled connection for background work must not inherit a user.
	item := catalog.Item{Code: "SYSTEM", Name: "System", Unit: "PCS", Active: true}
	db.Create(&item)
	var row audit.ActivityLog
	db.Where("resource='items' AND resource_id=?", fmt.Sprint(item.ID)).First(&row)
	if row.ActorID != nil || row.RequestID != "" {
		t.Fatal("request identity leaked to background operation")
	}
}

func TestAuditUnavailableBlocksMutationPostgres(t *testing.T) {
	db, _, c, admin := setup(t)
	// Simulate an unavailable audit store before request execution.
	if err := db.Exec("ALTER TABLE activity_logs RENAME TO unavailable_activity_logs").Error; err != nil {
		t.Fatal(err)
	}
	c.request("POST", "/admin/items", admin, gin.H{"code": "BLOCKED", "name": "Blocked", "unit": "PCS"}, 503)
	var n int64
	db.Model(&catalog.Item{}).Where("code='BLOCKED'").Count(&n)
	if n != 0 {
		t.Fatal("mutation happened without audit")
	}
}

// Routine reads must neither grow audit history nor hide important legacy events.
func TestRoutineReadsAndLegacyAuditPostgres(t *testing.T) {
	db, _, c, token := setup(t)
	count := func() int64 {
		t.Helper()
		var n int64
		if err := db.Model(&audit.ActivityLog{}).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	for i := 0; i < 3; i++ {
		for _, path := range []string{"/me", "/visits", "/admin/dashboard", "/admin/activity-logs", "/admin/activity-logs?scope=all"} {
			c.request("GET", path, token, nil, 200)
		}
	}
	if got := count(); got != before {
		t.Fatalf("routine polling added %d audit rows", got-before)
	}
	// Successful export is a sensitive GET and must retain start + completion.
	req := httptest.NewRequest("GET", "/api/v1/admin/report.xlsx?from=2026-12-20&to=2026-12-20", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	out := httptest.NewRecorder()
	c.router.ServeHTTP(out, req)
	if out.Code != 200 {
		t.Fatalf("export failed: %d %s", out.Code, out.Body.String())
	}
	var export []audit.ActivityLog
	if err := db.Where("request_id = ?", out.Header().Get("X-Request-ID")).Order("id").Find(&export).Error; err != nil {
		t.Fatal(err)
	}
	if len(export) != 2 || export[0].Kind != "request_started" || export[1].Kind != "request_completed" || export[1].ActorID == nil {
		t.Fatalf("export audit missing: %+v", export)
	}
	c.request("GET", "/me", "", nil, 401)
	if got := count(); got != before+3 {
		t.Fatalf("failed read was not recorded exactly once: %d", got-before)
	}
	statusOK, statusDenied := 200, 403
	legacy := []audit.ActivityLog{
		{Kind: "request_started", RequestID: "legacy-read", Action: "GET /api/v1/me", Method: "GET", Route: "/api/v1/me"},
		{Kind: "request_completed", RequestID: "legacy-read", Action: "GET /api/v1/me", Method: "GET", Route: "/api/v1/me", Status: &statusOK},
		{Kind: "request_completed", RequestID: "legacy-denied", Action: "GET /api/v1/me", Method: "GET", Route: "/api/v1/me", Status: &statusDenied},
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query string
		want  int64
	}{
		{"request_id=legacy-read", 0},
		{"scope=all&request_id=legacy-read", 2},
		{"request_id=legacy-denied", 1},
		{"scope=all&request_id=legacy-denied", 1},
	} {
		var result struct {
			Meta struct{ Total int64 }
			Data []audit.ActivityLog
		}
		if err := json.Unmarshal(c.request("GET", "/admin/activity-logs?"+tc.query, token, nil, 200), &result); err != nil {
			t.Fatal(err)
		}
		if result.Meta.Total != tc.want || int64(len(result.Data)) != tc.want {
			t.Fatalf("%s: got %d/%d want %d", tc.query, result.Meta.Total, len(result.Data), tc.want)
		}
	}
	c.request("GET", fmt.Sprintf("/admin/activity-logs/%d", legacy[0].ID), token, nil, 200)
	c.request("GET", "/admin/activity-logs?scope=invalid", token, nil, 400)
	var stored int64
	if err := db.Model(&audit.ActivityLog{}).Where("request_id LIKE 'legacy-%'").Count(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored != 3 {
		t.Fatal("legacy audit history was modified")
	}
}
