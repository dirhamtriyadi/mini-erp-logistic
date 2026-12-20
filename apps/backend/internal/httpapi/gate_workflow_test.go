package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"sync"
	"testing"
	"time"
)

func TestPermanentVehicleCancellationPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	t.Setenv("CANCEL_REQUIRE_WEIGHING", "true")
	var guardRole, warehouseRole identity.Role
	db.First(&guardRole, "name = ?", "satpam")
	db.First(&warehouseRole, "name = ?", "gudang")
	guardUser := identity.User{Name: "Satpam pembatalan", Username: "guard-cancel", PasswordHash: "unused", Active: true, Roles: []identity.Role{guardRole}}
	warehouseUser := identity.User{Name: "Gudang", Username: "warehouse-cancel", PasswordHash: "unused", Active: true, Roles: []identity.Role{warehouseRole}}
	for _, u := range []*identity.User{&guardUser, &warehouseUser} {
		if err := db.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	guard, err := issuer.Issue(guardUser)
	if err != nil {
		t.Fatal(err)
	}
	warehouse, err := issuer.Issue(warehouseUser)
	if err != nil {
		t.Fatal(err)
	}
	// Renaming the role must not affect permission-based authorization.
	if err := db.Model(&guardRole).Update("name", "Security Operations").Error; err != nil {
		t.Fatal(err)
	}

	var operator identity.User
	db.First(&operator, "username = ?", "admin")
	expedition := catalog.Expedition{Name: "Ekspedisi awal"}
	item := catalog.Item{Code: "GATE", Name: "Barang", Unit: "Karton", Active: true}
	for _, v := range []any{&expedition, &item} {
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	var vehicle visits.Vehicle
	json.Unmarshal(c.request("POST", "/vehicles", admin, gin.H{"plate": "B 1234 ZZ", "driver_name": "Supir awal", "phone": "081234567890", "expedition_id": expedition.ID}, 201), &vehicle)
	if vehicle.QRCode == "" || vehicle.Plate != "B1234ZZ" {
		t.Fatal("invalid permanent identity")
	}
	var count int64
	db.Model(&visits.Visit{}).Count(&count)
	if count != 0 {
		t.Fatal("registration created a visit before gate entry")
	}
	body := gin.H{"driver_name": "Supir awal", "phone": "081234567890", "expedition_id": expedition.ID, "previous_visit_id": ""}
	var first visits.Visit
	json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, body, 201), &first)
	if first.GateEntry == nil || first.QueueNumber == "" || first.Status != visits.Queued {
		t.Fatalf("entry missing: %+v", first)
	}
	var again visits.Visit
	json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, body, 200), &again)
	if again.ID != first.ID {
		t.Fatal("duplicate gate scan created a visit")
	}
	path := "/visits/" + first.ID
	for _, denied := range []string{admin, warehouse} {
		for _, action := range []string{"/cancellation", "/cancellation/confirm-empty", "/cancellation/approve"} {
			c.request("POST", path+action, denied, gin.H{}, 403)
		}
	}

	c.request("POST", path+"/start", admin, gin.H{}, 200)
	var load visits.Load
	json.Unmarshal(c.request("POST", path+"/loads", admin, gin.H{"item_id": item.ID, "qty": 100}, 201), &load)
	c.request("POST", path+"/cancellation", guard, gin.H{"reason": "Pesanan tidak jadi"}, 422)
	c.request("POST", path+"/cancellation", guard, gin.H{"reason": "Tidak lengkap", "empty_confirmed": true}, 422)
	c.request("POST", path+"/cancellation", guard, gin.H{"reason": "Kurang jumlah", "empty_confirmed": true, "returns": []gin.H{{"load_id": load.ID, "qty": 99}}}, 422)
	var unchanged visits.Visit
	db.First(&unchanged, "id = ?", first.ID)
	db.Model(&visits.Cancellation{}).Count(&count)
	if unchanged.Status != visits.Loading || count != 0 {
		t.Fatal("invalid cancellation changed transaction")
	}
	cancelBody := gin.H{"reason": "Pesanan tidak jadi", "empty_confirmed": true, "returns": []gin.H{{"load_id": load.ID, "qty": 100}}, "waive_weighing": true}
	c.request("POST", path+"/cancellation", guard, cancelBody, 422)
	cancelBody["waive_weighing"] = false
	var cancelled visits.Visit
	json.Unmarshal(c.request("POST", path+"/cancellation", guard, cancelBody, 200), &cancelled)
	if cancelled.Status != visits.CancelWaitingExit || cancelled.Cancellation == nil || cancelled.Cancellation.CancelledAt == nil || cancelled.Cancellation.ApprovedAt != nil {
		t.Fatal("cancellation must be final without approval")
	}
	c.request("POST", path+"/cancellation", guard, cancelBody, 409)
	c.request("POST", path+"/cancellation/confirm-empty", guard, gin.H{}, 410)
	c.request("POST", path+"/cancellation/approve", guard, gin.H{}, 410)
	c.request("POST", path+"/loads", admin, gin.H{"item_id": item.ID, "qty": 1}, 409)
	c.request("PATCH", fmt.Sprintf("%s/loads/%d", path, load.ID), admin, gin.H{"qty": 1, "reason": "Hapus jejak"}, 409)
	c.request("POST", path+"/complete", admin, gin.H{}, 409)
	c.request("POST", path+"/exit", guard, gin.H{}, 409)
	json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, body, 200), &again)
	if again.ID != first.ID {
		t.Fatal("cancelled pending exit lost active visit")
	}
	c.request("POST", path+"/cancellation/weigh", admin, gin.H{"weight": 4000.125}, 200)
	var closed visits.Visit
	json.Unmarshal(c.request("POST", path+"/exit", admin, gin.H{}, 200), &closed)
	if closed.Outcome != "cancelled" || closed.GateOut.Mode != "cancelled" || closed.Loads[0].Qty != 100 || len(closed.Cancellation.Returns) != 1 || closed.Cancellation.Returns[0].Qty != 100 || closed.Cancellation.RequestedBy != guardUser.ID || closed.Cancellation.CancelledBy == nil || *closed.Cancellation.CancelledBy != guardUser.ID {
		t.Fatalf("cancellation did not preserve loads: %+v", closed)
	}
	c.request("POST", path+"/exit", admin, gin.H{}, 409)
	c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, body, 409) // stale retry after exit
	if err := db.Model(&expedition).Update("name", "Ekspedisi baru").Error; err != nil {
		t.Fatal(err)
	}
	body["previous_visit_id"] = first.ID
	body["driver_name"] = "Supir baru"
	body["phone"] = "081234567891"
	var second visits.Visit
	json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", admin, body, 201), &second)
	if second.ID == first.ID || second.QueueNumber == first.QueueNumber || second.Vehicle.QRCode != vehicle.QRCode {
		t.Fatal("QR or new visit identity incorrect")
	}
	var historical visits.Visit
	json.Unmarshal(c.request("GET", path, admin, nil, 200), &historical)
	if historical.DriverName != "Supir awal" || historical.Expedition.Name != "Ekspedisi awal" || historical.Vehicle.DriverName != "Supir awal" || historical.Vehicle.Phone != "+6281234567890" {
		t.Fatalf("historical snapshot mutated: %+v", historical)
	}
	// Permission checks apply to direct grants as well as roles.
	var approve identity.Permission
	db.First(&approve, "key = ?", "visits.cancel.request")
	restricted := identity.User{Name: "Approver", Username: "approver", PasswordHash: "unused", Active: true, Permissions: []identity.Permission{approve}}
	if err := db.Create(&restricted).Error; err != nil {
		t.Fatal(err)
	}
	token, err := issuer.Issue(restricted)
	if err != nil {
		t.Fatal(err)
	}
	p2 := "/visits/" + second.ID
	t.Setenv("CANCEL_REQUIRE_WEIGHING", "false")
	c.request("POST", p2+"/cancellation", token, gin.H{"reason": "Tanpa izin pengecualian", "empty_confirmed": true, "waive_weighing": true}, 403)
	c.request("POST", p2+"/cancellation", guard, gin.H{"reason": "Kosong tanpa timbang sesuai kebijakan", "empty_confirmed": true, "waive_weighing": true}, 200)
	// Revoking server waiver before exit takes effect immediately.
	t.Setenv("CANCEL_REQUIRE_WEIGHING", "true")
	c.request("POST", p2+"/exit", admin, gin.H{}, 409)
	t.Setenv("CANCEL_REQUIRE_WEIGHING", "false")
	c.request("POST", p2+"/exit", admin, gin.H{}, 200)
	var returns int64
	db.Table("activity_logs").Where("resource = ? AND action = ?", "load_returns", "insert").Count(&returns)
	if returns != 1 {
		t.Fatal("return audit missing")
	}
	if err := db.Exec("DELETE FROM load_returns").Error; err == nil {
		t.Fatal("return history was mutable")
	}
}

func TestConcurrentVehicleEntryPostgres(t *testing.T) {
	db, _, _, _ := setup(t)
	var guard identity.User
	db.First(&guard, "username = ?", "admin")
	e := catalog.Expedition{Name: "Concurrent"}
	db.Create(&e)
	v := visits.Vehicle{Plate: "B7777ZZ", DriverName: "Supir", Phone: "+628123456789", ExpeditionID: &e.ID}
	if err := db.Create(&v).Error; err != nil {
		t.Fatal(err)
	}
	svc := visits.Visits{DB: db}
	in := visits.EntryInput{DriverName: v.DriverName, Phone: v.Phone, ExpeditionID: e.ID}
	type outcome struct {
		visit   visits.Visit
		created bool
		err     error
	}
	results := make(chan outcome, 8)
	var wg sync.WaitGroup
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			row, created, err := svc.Enter(v.QRCode, in, guard.ID)
			results <- outcome{row, created, err}
		}()
	}
	wg.Wait()
	close(results)
	id := ""
	created := 0
	for r := range results {
		if r.err != nil {
			t.Fatal(r.err)
		}
		if id != "" && id != r.visit.ID {
			t.Fatal("multiple active visits")
		}
		id = r.visit.ID
		if r.created {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("created %d visits", created)
	}
	t.Setenv("CANCEL_REQUIRE_WEIGHING", "true")
	for _, err := range []error{svc.Cancel(id, guard.ID, visits.CancelInput{Reason: "Batal transaksi", EmptyConfirmed: true}), svc.WeighCancelled(id, guard.ID, 4000)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	exits := make(chan error, 2)
	for n := 0; n < 2; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); exits <- svc.Exit(id, guard.ID) }()
	}
	wg.Wait()
	close(exits)
	success := 0
	for err := range exits {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("duplicate cancelled gate out")
	}
}

func TestLegacyPendingCancellationFinishesWithoutDuplicatingReturns(t *testing.T) {
	for _, confirmed := range []bool{false, true} {
		t.Run(fmt.Sprint(confirmed), func(t *testing.T) {
			db, _, _, _ := setup(t)
			var user identity.User
			if err := db.First(&user, "username = ?", "admin").Error; err != nil {
				t.Fatal(err)
			}
			expedition := catalog.Expedition{Name: "Legacy"}
			item := catalog.Item{Code: "OLD", Name: "Barang", Unit: "PCS", Active: true}
			for _, row := range []any{&expedition, &item} {
				if err := db.Create(row).Error; err != nil {
					t.Fatal(err)
				}
			}
			vehicle := visits.Vehicle{Plate: "B100OLD", DriverName: "Supir", Phone: "+628123456789", ExpeditionID: &expedition.ID}
			if err := db.Create(&vehicle).Error; err != nil {
				t.Fatal(err)
			}
			svc := visits.Visits{DB: db}
			visit, _, err := svc.Enter(vehicle.QRCode, visits.EntryInput{DriverName: vehicle.DriverName, Phone: vehicle.Phone, ExpeditionID: expedition.ID}, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			load := visits.Load{VisitID: visit.ID, ItemID: item.ID, Qty: 10, Unit: "PCS"}
			if err = db.Create(&load).Error; err != nil {
				t.Fatal(err)
			}
			old := visits.Cancellation{VisitID: visit.ID, Reason: "Permintaan lama", FromStatus: visits.Loading, RequestedBy: user.ID, RequesterName: "Nama historis"}
			if confirmed {
				now := time.Now().Add(-time.Hour)
				old.EmptyConfirmedAt = &now
				old.EmptyConfirmedBy = &user.ID
				old.EmptyConfirmerName = "Pemeriksa lama"
			}
			if err = db.Create(&old).Error; err != nil {
				t.Fatal(err)
			}
			if confirmed {
				if err = db.Create(&visits.LoadReturn{CancellationID: old.ID, LoadID: load.ID, Qty: 10, UserID: user.ID}).Error; err != nil {
					t.Fatal(err)
				}
			}
			if err = db.Model(&visit).Update("status", visits.CancelRequested).Error; err != nil {
				t.Fatal(err)
			}
			if err = svc.Cancel(visit.ID, user.ID, visits.CancelInput{Reason: "Keputusan satpam", EmptyConfirmed: true, Returns: []visits.ReturnInput{{LoadID: load.ID, Qty: 10}}}); err != nil {
				t.Fatal(err)
			}
			got, err := svc.Get(visit.ID)
			if err != nil {
				t.Fatal(err)
			}
			c := got.Cancellation
			if got.Status != visits.CancelWaitingExit || c.CancelledAt == nil || c.ApprovedAt != nil || c.RequesterName != "Nama historis" || len(c.Returns) != 1 || c.Returns[0].Qty != 10 {
				t.Fatalf("legacy cancellation corrupted: %+v", c)
			}
			if confirmed && c.EmptyConfirmerName != "Pemeriksa lama" {
				t.Fatal("historical inspection overwritten")
			}
		})
	}
}
