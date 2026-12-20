package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/audit"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"net/url"
	"testing"
	"time"
)

func TestDriverContactSessionPostgres(t *testing.T) {
	db, _, c, admin := setup(t)
	phone := "+6281234567890"
	// A claimed staff phone must never authenticate that staff account.
	if err := db.Model(&identity.User{}).Where("username = ?", "admin").Update("phone", phone).Error; err != nil {
		t.Fatal(err)
	}
	var usersBefore int64
	db.Model(&identity.User{}).Count(&usersBefore)
	var expedition catalog.Expedition
	if err := json.Unmarshal(c.request("POST", "/admin/expeditions", admin, gin.H{"name": "Contact Expedition"}, 201), &expedition); err != nil {
		t.Fatal(err)
	}
	enter := func(rawPhone string) identity.Session {
		t.Helper()
		var session identity.Session
		if err := json.Unmarshal(c.request("POST", "/auth/driver/contact", "", gin.H{"phone": rawPhone}, 200), &session); err != nil {
			t.Fatal(err)
		}
		if session.User.UserID != 0 || session.User.DriverSessionID == "" || session.User.Phone != phone || session.Token == "" {
			t.Fatalf("invalid contact session: %+v", session.User)
		}
		return session
	}
	first := enter("0812-3456-7890")
	var vehicle visits.Vehicle
	if err := json.Unmarshal(c.request("POST", "/vehicles", first.Token, gin.H{"plate": "B-1234-XYZ", "driver_name": "Supir Kontak", "expedition_id": expedition.ID}, 201), &vehicle); err != nil {
		t.Fatal(err)
	}
	c.request("POST", "/visits", first.Token, gin.H{}, 410)
	c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", first.Token, gin.H{}, 403)
	var visit visits.Visit
	if err := json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, gin.H{"driver_name": "Supir Kontak", "phone": phone, "expedition_id": expedition.ID}, 201), &visit); err != nil {
		t.Fatal(err)
	}
	if visit.Phone != phone || visit.DriverSessionID == nil || *visit.DriverSessionID != first.User.DriverSessionID {
		t.Fatal("contact/ownership not stored")
	}
	c.request("GET", "/visits/"+visit.ID, first.Token, nil, 200)
	c.request("GET", "/visits/"+visit.ID, admin, nil, 200)
	if vehicle.Plate != "B1234XYZ" {
		t.Fatal("plate identity was not canonicalized")
	}
	for query, want := range map[string]int{"B1234XYZ": 1, "b 1234 xyz": 1, "B-1234-XYZ": 1, "B-123": 1, "--": 0} {
		for _, resource := range []string{"/vehicles", "/visits"} {
			var result struct {
				Data []json.RawMessage
				Meta struct{ Total int }
			}
			if err := json.Unmarshal(c.request("GET", resource+"?q="+url.QueryEscape(query), first.Token, nil, 200), &result); err != nil {
				t.Fatal(err)
			}
			if result.Meta.Total != want || len(result.Data) != want {
				t.Fatalf("%s search %q: total=%d want=%d", resource, query, result.Meta.Total, want)
			}
		}
	}
	for _, plate := range []string{"B 1234 XYZ", "b-1234-xyz"} {
		c.request("POST", "/vehicles", first.Token, gin.H{"plate": plate, "driver_name": "Supir Kontak", "expedition_id": expedition.ID}, 409)
	}

	second := enter("6281234567890")
	c.request("GET", "/vehicles/"+vehicle.QRCode, second.Token, nil, 404)
	c.request("POST", "/vehicles", second.Token, gin.H{"plate": "B1234XYZ", "driver_name": "Another", "expedition_id": expedition.ID}, 409)
	if first.User.DriverSessionID == second.User.DriverSessionID {
		t.Fatal("same phone reused a session")
	}
	c.request("GET", "/visits/"+visit.ID, second.Token, nil, 404)
	c.request("GET", "/visits/"+visit.ID+"/loads/1", second.Token, nil, 404)
	c.request("GET", "/visits/"+visit.ID+"/weighing", second.Token, nil, 404)
	var page struct {
		Data []visits.Visit
		Meta struct{ Total int64 }
	}
	if err := json.Unmarshal(c.request("GET", "/visits", second.Token, nil, 200), &page); err != nil {
		t.Fatal(err)
	}
	if page.Meta.Total != 0 || len(page.Data) != 0 {
		t.Fatal("same-phone session accessed another visit")
	}
	for _, path := range []string{"/admin/users", "/admin/dashboard", "/admin/activity-logs", "/admin/whatsapp"} {
		c.request("GET", path, first.Token, nil, 403)
	}
	c.request("POST", "/visits/"+visit.ID+"/start", first.Token, gin.H{}, 403)
	c.request("POST", "/me/password", first.Token, gin.H{}, 403)
	// Disabled endpoints must not create or deliver any OTP challenge.
	c.request("POST", "/auth/otp/request", "", gin.H{"phone": phone}, 410)
	c.request("POST", "/auth/otp/verify", "", gin.H{"phone": phone, "code": "123456"}, 410)
	var challenges int64
	db.Table("otp_challenges").Count(&challenges)
	if challenges != 0 {
		t.Fatal("OTP still active")
	}
	c.request("POST", "/auth/driver/contact", "", gin.H{"phone": "not-a-phone"}, 422)
	var usersAfter int64
	db.Model(&identity.User{}).Count(&usersAfter)
	if usersAfter != usersBefore {
		t.Fatal("contact entry created a user account")
	}
	var event audit.ActivityLog
	if err := db.Where("resource='vehicles' AND resource_id=? AND action='insert'", fmt.Sprint(vehicle.ID)).First(&event).Error; err != nil {
		t.Fatal(err)
	}
	if event.ActorID != nil || event.ActorName != "driver-session:"+first.User.DriverSessionID {
		t.Fatal("unverified phone attributed to a verified user")
	}
	c.request("POST", "/auth/logout", first.Token, nil, 204)
	c.request("GET", "/me", first.Token, nil, 401)
	if err := db.Model(&identity.DriverSession{}).Where("id = ?", second.User.DriverSessionID).Update("expires_at", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	c.request("GET", "/me", second.Token, nil, 401)
	// Changes to RBAC apply to existing sessions, but can never elevate guests to staff.
	third := enter(phone)
	var defaults identity.AuthDefault
	db.First(&defaults, "method = ?", "driver_contact")
	var permissions []identity.Permission
	db.Where("key IN ?", []string{"visits.read", "access.manage", "gate_out.create", "vehicles.manage", "gate_in.create", "visits.cancel.approve"}).Find(&permissions)
	for _, p := range permissions {
		if err := db.Create(&identity.RolePermission{RoleID: defaults.RoleID, PermissionID: p.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	var principal identity.Principal
	if err := json.Unmarshal(c.request("GET", "/me", third.Token, nil, 200), &principal); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"visits.read", "access.manage", "gate_out.create", "vehicles.manage", "gate_in.create", "visits.cancel.approve"} {
		if principal.Can(key) {
			t.Fatalf("public contact acquired staff permission %s", key)
		}
	}
	c.request("GET", "/visits/"+visit.ID, third.Token, nil, 404)
	var create identity.Permission
	db.First(&create, "key = ?", "visits.create")
	if err := db.Exec("DELETE FROM role_permissions WHERE role_id=? AND permission_id=?", defaults.RoleID, create.ID).Error; err != nil {
		t.Fatal(err)
	}
	c.request("POST", "/vehicles", third.Token, gin.H{"plate": "B5678XYZ", "driver_name": "Supir", "expedition_id": expedition.ID}, 403)
	c.request("POST", "/auth/driver/contact", "", gin.H{"phone": phone}, 403)
	c.request("GET", fmt.Sprintf("/admin/users/%d", 1), admin, nil, 200)
}
