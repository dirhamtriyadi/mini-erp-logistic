package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/audit"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/httpx"
)

// PostgreSQL integration coverage; run only against the isolated test database.
func TestTrashLifecyclePostgres(t *testing.T) {
	db, _, c, admin := setup(t)
	var first, second catalog.Item
	json.Unmarshal(c.request("POST", "/admin/items", admin, gin.H{"code": "TRASH-A", "name": "First", "unit": "PCS"}, 201), &first)
	json.Unmarshal(c.request("POST", "/admin/items", admin, gin.H{"code": "TRASH-B", "name": "Second", "unit": "PCS"}, 201), &second)
	for _, id := range []uint{first.ID, second.ID} {
		c.request("DELETE", fmtPath("/admin/items/%d", id), admin, nil, 204)
	}
	c.request("GET", fmtPath("/items/%d", first.ID), admin, nil, 404)
	var page struct {
		Data []struct{ ID uint }
		Meta httpx.Pagination
	}
	if err := json.Unmarshal(c.request("GET", "/admin/trash/items?per_page=1&sort_by=id&order=asc", admin, nil, 200), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Meta.Total != 2 || !page.Meta.HasNext {
		t.Fatalf("trash pagination incorrect: rows=%d meta=%+v", len(page.Data), page.Meta)
	}
	c.request("POST", "/admin/trash/items/restore", admin, gin.H{"ids": []uint{first.ID, 99999999}}, 409)
	c.request("GET", fmtPath("/items/%d", first.ID), admin, nil, 404) // atomic failure
	c.request("POST", "/admin/trash/items/restore", admin, gin.H{"ids": []uint{first.ID}}, 200)
	c.request("GET", fmtPath("/items/%d", first.ID), admin, nil, 200)
	c.request("POST", "/admin/trash/items/purge", admin, gin.H{"ids": []uint{first.ID}}, 409) // active rows never purged
	c.request("POST", "/admin/trash/items/restore", admin, gin.H{"all": true}, 200)
	for _, id := range []uint{first.ID, second.ID} {
		c.request("DELETE", fmtPath("/admin/items/%d", id), admin, nil, 204)
	}
	c.request("POST", "/admin/trash/items/purge", admin, gin.H{"ids": []uint{first.ID, second.ID}}, 200)
	var count int64
	if err := db.Unscoped().Model(&catalog.Item{}).Where("id IN ?", []uint{first.ID, second.ID}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("purge did not remove selected rows")
	}
	for _, body := range []gin.H{{}, {"all": true, "ids": []uint{1}}, {"ids": []uint{1, 1}}, {"ids": []uint{0}}} {
		c.request("POST", "/admin/trash/items/restore", admin, body, 422)
	}
	c.request("POST", "/admin/trash/items/purge", admin, gin.H{"all": true}, 422)
	c.request("GET", "/admin/trash/permissions", admin, nil, 404)

	var expedition, unused catalog.Expedition
	json.Unmarshal(c.request("POST", "/admin/expeditions", admin, gin.H{"name": "Referenced carrier"}, 201), &expedition)
	json.Unmarshal(c.request("POST", "/admin/expeditions", admin, gin.H{"name": "Unused carrier"}, 201), &unused)
	visit, err := (visits.Visits{DB: db}).Register(visits.Register{Plate: "B5555AA", DriverName: "Driver", ExpeditionID: expedition.ID}, "+628123450001")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []uint{expedition.ID, unused.ID} {
		c.request("DELETE", fmtPath("/admin/expeditions/%d", id), admin, nil, 204)
	}
	detail, err := (visits.Visits{DB: db}).Get(visit.ID)
	if err != nil || detail.Expedition.Name != expedition.Name {
		t.Fatal("soft delete hid historical expedition")
	}
	if _, err = (visits.Visits{DB: db}).Register(visits.Register{Plate: "B5556AA", DriverName: "Driver", ExpeditionID: expedition.ID}, "+628123450001"); err == nil {
		t.Fatal("deleted expedition accepted for new visit")
	}
	c.request("POST", "/admin/trash/expeditions/purge", admin, gin.H{"ids": []uint{unused.ID, expedition.ID}}, 409)
	if err = db.Unscoped().First(&unused, unused.ID).Error; err != nil {
		t.Fatal("failed batch partially purged data")
	}
	c.request("POST", "/admin/trash/expeditions/restore", admin, gin.H{"all": true}, 200)
	var authDefault identity.AuthDefault
	db.First(&authDefault, "method = ?", "otp")
	c.request("DELETE", fmtPath("/admin/roles/%d", authDefault.RoleID), admin, nil, 409)
}

func TestResetPermissionAndRestoredSessionsPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	var access identity.Permission
	db.First(&access, "key = ?", "access.manage")
	var created identity.User
	json.Unmarshal(c.request("POST", "/admin/users", admin, gin.H{"name": "Access operator", "username": "reset-target", "password": "password", "permission_ids": []uint{access.ID}}, 201), &created)
	var target identity.User
	db.First(&target, created.ID)
	oldToken, err := issuer.Issue(target)
	if err != nil {
		t.Fatal(err)
	}
	path := fmtPath("/admin/users/%d/reset-password", target.ID)
	c.request("POST", path, oldToken, gin.H{"new_password": "new-password"}, 403)
	c.request("GET", "/admin/trash/users", oldToken, nil, 403)
	c.request("POST", path, admin, gin.H{"new_password": "short"}, 422)
	c.request("POST", path, admin, gin.H{"new_password": "new-password"}, 204)
	c.request("GET", "/me", oldToken, nil, 401)
	c.request("POST", "/auth/login", "", gin.H{"username": target.Username, "password": "password"}, 401)
	c.request("POST", "/auth/login", "", gin.H{"username": target.Username, "password": "new-password"}, 200)
	var logs []audit.ActivityLog
	db.Where("resource = ? AND resource_id = ? AND credential_changed = true", "users", fmt.Sprint(target.ID)).Find(&logs)
	if len(logs) < 2 {
		t.Fatal("reset credential audit missing")
	}
	for _, entry := range logs {
		value := string(entry.AfterData) + string(entry.BeforeData)
		if strings.Contains(value, "new-password") || strings.Contains(value, "password_hash") {
			t.Fatal("credential leaked to audit")
		}
	}
	db.First(&target, target.ID)
	beforeDelete, _ := issuer.Issue(target)
	c.request("DELETE", fmtPath("/admin/users/%d", target.ID), admin, nil, 204)
	c.request("GET", "/me", beforeDelete, nil, 401)
	c.request("POST", "/admin/trash/users/restore", admin, gin.H{"ids": []uint{target.ID}}, 200)
	c.request("GET", "/me", beforeDelete, nil, 401) // restore cannot revive old sessions
	c.request("POST", "/auth/login", "", gin.H{"username": target.Username, "password": "new-password"}, 200)
}
