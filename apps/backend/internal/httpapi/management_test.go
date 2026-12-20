package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"testing"
)

func TestVehicleVisitManagementPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	e := catalog.Expedition{Name: "Management"}
	item := catalog.Item{Code: "EDIT", Name: "Barang", Unit: "PCS", Active: true}
	for _, row := range []any{&e, &item} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	var car visits.Vehicle
	json.Unmarshal(c.request("POST", "/vehicles", admin, gin.H{"plate": "AA 1234 BCD", "driver_name": "Supir lama", "phone": "081234567890", "expedition_id": e.ID}, 201), &car)
	vehiclePath := "/vehicles/" + car.QRCode
	entry := gin.H{"driver_name": "Supir lama", "phone": "081234567890", "expedition_id": e.ID}
	var visit visits.Visit
	json.Unmarshal(c.request("POST", vehiclePath+"/entry", admin, entry, 201), &visit)
	path := "/visits/" + visit.ID
	edit := gin.H{"plate": "AB-1234-CD", "driver_name": "Supir baru", "phone": "081234567899", "expedition_id": e.ID, "reason": "Koreksi identitas"}
	var permission identity.Permission
	db.First(&permission, "key=?", "vehicles.update")
	editor := identity.User{Name: "Editor", Username: "editor-management", PasswordHash: "unused", Active: true, Permissions: []identity.Permission{permission}}
	if err := db.Create(&editor).Error; err != nil {
		t.Fatal(err)
	}
	token, err := issuer.Issue(editor)
	if err != nil {
		t.Fatal(err)
	}
	c.request("PATCH", vehiclePath, token, edit, 200)
	c.request("DELETE", vehiclePath, token, gin.H{"reason": "Tidak berhak"}, 403)
	c.request("PATCH", path, token, edit, 403)
	var historical visits.Visit
	json.Unmarshal(c.request("GET", path, admin, nil, 200), &historical)
	if historical.DriverName != "Supir lama" || historical.Vehicle.Plate != "AA1234BCD" || historical.Vehicle.QRCode != car.QRCode {
		t.Fatal("profile edit rewrote visit or QR")
	}
	c.request("PATCH", path, admin, edit, 200)
	json.Unmarshal(c.request("GET", path, admin, nil, 200), &historical)
	if historical.Vehicle.Plate != "AB1234CD" || historical.DriverName != "Supir baru" || historical.Status != visits.Queued {
		t.Fatal("snapshot correction failed")
	}
	c.request("DELETE", vehiclePath, admin, gin.H{"reason": "Masih aktif"}, 409)
	c.request("POST", path+"/start", admin, gin.H{}, 200)
	var load visits.Load
	json.Unmarshal(c.request("POST", path+"/loads", admin, gin.H{"item_id": item.ID, "qty": 10}, 201), &load)
	c.request("PATCH", fmt.Sprintf("%s/loads/%d", path, load.ID), admin, gin.H{"qty": 12, "reason": "Revisi uji"}, 200)
	var actor identity.User
	db.First(&actor, "username=?", "admin")
	if err := (visits.Visits{DB: db}).Cancel(visit.ID, actor.ID, visits.CancelInput{Reason: "Tidak jadi", EmptyConfirmed: true, Returns: []visits.ReturnInput{{LoadID: load.ID, Qty: 12}}}); err != nil {
		t.Fatal(err)
	}
	c.request("DELETE", path, admin, gin.H{"reason": "Salah transaksi"}, 200)
	c.request("GET", path, admin, nil, 404)
	c.request("POST", path+"/exit", admin, gin.H{}, 404)
	var visible struct{ Data []visits.Visit }
	json.Unmarshal(c.request("GET", "/visits?q="+visit.QueueNumber, admin, nil, 200), &visible)
	if len(visible.Data) != 0 {
		t.Fatal("soft deleted visit remained visible")
	}
	var dashboard struct {
		Counts struct {
			Today int64 `json:"today"`
		}
	}
	json.Unmarshal(c.request("GET", "/admin/dashboard", admin, nil, 200), &dashboard)
	if dashboard.Counts.Today != 0 {
		t.Fatal("dashboard includes deleted visits")
	}
	page := c.request("GET", "/admin/trash/visits?sort_by=name", admin, nil, 200)
	var list struct{ Data []struct{ ID string } }
	json.Unmarshal(page, &list)
	if len(list.Data) != 1 || list.Data[0].ID != visit.ID {
		t.Fatalf("trash missing visit: %s", page)
	}
	c.request("POST", "/admin/trash/visits/purge", token, gin.H{"ids": []string{visit.ID}, "reason": "Tidak boleh"}, 403)
	// A new arrival can start after a mistaken visit is soft-deleted. Restoring
	// the old active visit must fail atomically, not create two active visits.
	var next visits.Visit
	json.Unmarshal(c.request("POST", vehiclePath+"/entry", admin, entry, 201), &next)
	c.request("POST", "/admin/trash/visits/restore", admin, gin.H{"all": true, "reason": "Pulihkan semua"}, 409)
	c.request("DELETE", "/visits/"+next.ID, admin, gin.H{"reason": "Transaksi uji"}, 200)
	c.request("POST", "/admin/trash/visits/restore", admin, gin.H{"all": true, "reason": "Dua transaksi aktif bertabrakan"}, 409)
	c.request("GET", path, admin, nil, 404) // entire restore-all rolled back

	c.request("DELETE", vehiclePath, admin, gin.H{"reason": "Kendaraan uji"}, 200)
	c.request("GET", vehiclePath, admin, nil, 404)
	c.request("POST", vehiclePath+"/entry", admin, entry, 404)
	c.request("POST", "/admin/trash/visits/restore", admin, gin.H{"ids": []string{visit.ID}, "reason": "Parent terhapus"}, 409)
	c.request("POST", "/admin/trash/vehicles/purge", admin, gin.H{"ids": []string{fmt.Sprint(car.ID)}, "reason": "Masih direferensikan"}, 409)
	var grants []identity.Permission
	db.Where("key IN ?", []string{"trash.read", "vehicles.restore"}).Find(&grants)
	if err := db.Model(&editor).Association("Permissions").Replace(grants); err != nil {
		t.Fatal(err)
	}
	c.request("POST", "/admin/trash/vehicles/restore", token, gin.H{"all": true, "reason": "Pulihkan kendaraan"}, 200)
	c.request("POST", "/admin/trash/vehicles/purge", token, gin.H{"ids": []string{fmt.Sprint(car.ID)}, "reason": "Tanpa izin purge"}, 403)
	c.request("POST", "/admin/trash/visits/restore", admin, gin.H{"ids": []string{visit.ID}, "reason": "Pulihkan transaksi"}, 200)
	c.request("POST", path+"/exit", admin, gin.H{}, 200)
	c.request("DELETE", path, admin, gin.H{"reason": "Hapus final uji"}, 200)
	c.request("POST", "/admin/trash/visits/purge", admin, gin.H{"ids": []string{visit.ID, next.ID}, "reason": "Hapus permanen uji"}, 200)
	for _, table := range []string{"visits", "loads", "gate_entries", "gate_outs", "weighings", "cancellations"} {
		var count int64
		db.Table(table).Count(&count)
		if count != 0 {
			t.Fatalf("purge left operational rows in %s", table)
		}
	}
	for _, table := range []string{"audits", "load_revisions", "load_returns", "activity_logs"} {
		var count int64
		db.Table(table).Count(&count)
		if count == 0 {
			t.Fatalf("purge lost immutable evidence %s", table)
		}
	}
	var auditCount int64
	db.Table("activity_logs").Where("resource='visits' AND action='delete'").Count(&auditCount)
	if auditCount != 2 {
		t.Fatal("purge audit missing")
	}
	c.request("DELETE", vehiclePath, admin, gin.H{"reason": "Hapus kendaraan uji"}, 200)
	c.request("POST", "/admin/trash/vehicles/purge", admin, gin.H{"ids": []string{fmt.Sprint(car.ID)}, "reason": "Final kendaraan"}, 200)
	if err := db.Create(&visits.Audit{VisitID: visit.ID, Actor: "test", Action: "invalid_new_history"}).Error; err == nil {
		t.Fatal("new history allowed for purged parent")
	}
	if err := db.Exec("DELETE FROM load_returns").Error; err == nil {
		t.Fatal("purge weakened immutable evidence")
	}
}
