package httpapi

import (
	"encoding/json"
	"fmt"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGateToExitFlowPostgres(t *testing.T) {
	db, issuer, c, admin := setup(t)
	login := func(role string) string {
		var row identity.Role
		if err := db.First(&row, "name = ?", role).Error; err != nil {
			t.Fatal(err)
		}
		user := identity.User{Name: role, Username: "flow-" + role, PasswordHash: "unused", Active: true, Roles: []identity.Role{row}}
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
		token, err := issuer.Issue(user)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	warehouse, checker, scale, guard := login("gudang"), login("checker"), login("timbang"), login("satpam")
	expedition := catalog.Expedition{Name: "Flow"}
	item := catalog.Item{Code: "FLOW", Name: "Barang", Unit: "PCS", Active: true}
	for _, row := range []any{&expedition, &item} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	// Vehicle type master data.
	var truck, inactive catalog.VehicleType
	c.request("POST", "/admin/vehicle-types", warehouse, gin.H{"name": "Fuso"}, 403)
	json.Unmarshal(c.request("POST", "/admin/vehicle-types", admin, gin.H{"name": "Fuso"}, 201), &truck)
	c.request("POST", "/admin/vehicle-types", admin, gin.H{"name": "Fuso"}, 409)
	c.request("POST", "/admin/vehicle-types", admin, gin.H{}, 422)
	json.Unmarshal(c.request("POST", "/admin/vehicle-types", admin, gin.H{"name": "Lama"}, 201), &inactive)
	c.request("PATCH", fmt.Sprintf("/admin/vehicle-types/%d", inactive.ID), admin, gin.H{"active": false}, 200)
	for _, token := range []string{warehouse, checker, scale, guard} {
		c.request("GET", "/vehicle-types?active=true&sort_by=name", token, nil, 200)
		c.request("GET", fmt.Sprintf("/vehicle-types/%d", truck.ID), token, nil, 200)
	}

	enter := func(plate string) string {
		var vehicle visits.Vehicle
		json.Unmarshal(c.request("POST", "/vehicles", admin, gin.H{"plate": plate, "driver_name": "Supir", "phone": "081234567890", "expedition_id": expedition.ID}, 201), &vehicle)
		c.request("GET", "/vehicles/"+vehicle.QRCode, checker, nil, 200)
		var visit visits.Visit
		json.Unmarshal(c.request("POST", "/vehicles/"+vehicle.QRCode+"/entry", guard, gin.H{"driver_name": "Supir", "phone": "081234567890", "expedition_id": expedition.ID, "previous_visit_id": ""}, 201), &visit)
		return "/visits/" + visit.ID
	}
	get := func(path string) visits.Visit {
		var visit visits.Visit
		json.Unmarshal(c.request("GET", path, admin, nil, 200), &visit)
		return visit
	}
	load := func(path string) {
		c.request("POST", path+"/loads", warehouse, gin.H{"item_id": item.ID, "qty": 10}, 201)
		c.request("PUT", path+"/vehicle-type", warehouse, gin.H{"vehicle_type_id": truck.ID}, 200)
		c.request("POST", path+"/complete", checker, gin.H{}, 200)
	}

	// Empty weighing recorded while queued.
	path := enter("B1001AA")
	c.request("POST", path+"/weigh-empty", warehouse, gin.H{"empty_weight": 4000}, 403)
	c.request("POST", path+"/weigh-empty", scale, gin.H{"empty_weight": 0}, 422)
	var first visits.Weighing
	json.Unmarshal(c.request("POST", path+"/weigh-empty", scale, gin.H{"empty_weight": 4000}, 201), &first)
	if first.EmptyWeight == nil || *first.EmptyWeight != 4000 || first.LoadedWeight != nil || first.NetWeight != nil || first.EmptyWeighedBy == nil || first.EmptyWeighedAt == nil || first.LoadedWeighedAt != nil {
		t.Fatalf("unexpected partial weighing %+v", first)
	}
	c.request("POST", path+"/weigh-empty", scale, gin.H{"empty_weight": 4000}, 409)
	if get(path).Status != visits.Queued {
		t.Fatal("empty weighing changed status")
	}
	c.request("POST", path+"/weigh", scale, gin.H{"loaded_weight": 5000}, 409)
	c.request("PUT", path+"/vehicle-type", warehouse, gin.H{"vehicle_type_id": truck.ID}, 409)
	c.request("POST", path+"/start", warehouse, gin.H{}, 200)
	c.request("POST", path+"/loads", warehouse, gin.H{"item_id": item.ID, "qty": 10}, 201)
	c.request("POST", path+"/complete", warehouse, gin.H{}, 403)
	c.request("POST", path+"/complete", checker, gin.H{}, 422) // no vehicle type yet
	c.request("PUT", path+"/vehicle-type", checker, gin.H{"vehicle_type_id": truck.ID}, 403)
	c.request("PUT", path+"/vehicle-type", warehouse, gin.H{"vehicle_type_id": inactive.ID}, 404)
	c.request("PUT", path+"/vehicle-type", warehouse, gin.H{}, 422)
	c.request("PUT", path+"/vehicle-type", warehouse, gin.H{"vehicle_type_id": truck.ID}, 200)
	// The snapshot survives a later master rename.
	c.request("PATCH", fmt.Sprintf("/admin/vehicle-types/%d", truck.ID), admin, gin.H{"name": "Fuso baru"}, 200)
	if got := get(path); got.VehicleTypeID == nil || *got.VehicleTypeID != truck.ID || got.VehicleTypeNameAtLoad != "Fuso" || got.VehicleType == nil || got.VehicleType.Name != "Fuso" {
		t.Fatalf("vehicle type snapshot missing: %+v", got.VehicleType)
	}
	c.request("POST", path+"/complete", checker, gin.H{}, 200)
	c.request("POST", path+"/weigh-empty", scale, gin.H{"empty_weight": 4000}, 409)
	c.request("POST", path+"/exit", guard, gin.H{}, 409)
	c.request("POST", path+"/weigh", scale, gin.H{"empty_weight": 4001, "loaded_weight": 5000}, 409)
	c.request("POST", path+"/weigh", scale, gin.H{"empty_weight": 6000, "loaded_weight": 5000}, 409)
	c.request("POST", path+"/weigh", scale, gin.H{"loaded_weight": 4000}, 422)
	var done visits.Weighing
	json.Unmarshal(c.request("POST", path+"/weigh", scale, gin.H{"empty_weight": 4000, "loaded_weight": 5000.5}, 201), &done)
	if done.NetWeight == nil || *done.NetWeight != 1000.5 || done.ID != first.ID || done.LoadedWeighedBy == nil || done.LoadedWeighedAt == nil || !done.EmptyWeighedAt.Equal(*first.EmptyWeighedAt) {
		t.Fatalf("unexpected weighing %+v", done)
	}
	var actions []string
	db.Model(&visits.Audit{}).Where("visit_id = ?", path[len("/visits/"):]).Order("id").Pluck("action", &actions)
	if fmt.Sprint(actions) != "[gate_in weigh_empty loading load_added vehicle_type_set loaded weighed waiting_exit weigh_loaded]" {
		t.Fatalf("audit trail: %v", actions)
	}
	c.request("POST", path+"/exit", guard, gin.H{}, 200)

	// Empty weighing skipped: no net weight, still allowed to exit.
	path = enter("B1002AA")
	c.request("POST", path+"/start", warehouse, gin.H{}, 200)
	load(path)
	var partial visits.Weighing
	json.Unmarshal(c.request("POST", path+"/weigh", scale, gin.H{"loaded_weight": 7000}, 201), &partial)
	if partial.EmptyWeight != nil || partial.NetWeight != nil || partial.LoadedWeight == nil {
		t.Fatalf("unexpected weighing %+v", partial)
	}
	if got := get(path); got.Status != visits.WaitingExit || got.WeightComparison.ActualNetWeight != nil {
		t.Fatalf("unexpected visit %+v", got.WeightComparison)
	}
	c.request("GET", "/admin/dashboard", admin, nil, 200)
	c.request("POST", path+"/exit", guard, gin.H{}, 200)

	// Both values at the loaded weighing (older clients), empty weighed while loading.
	path = enter("B1003AA")
	c.request("POST", path+"/start", warehouse, gin.H{}, 200)
	load(path)
	c.request("POST", path+"/weigh", scale, gin.H{"empty_weight": 7000, "loaded_weight": 7000}, 422)
	c.request("POST", path+"/weigh", scale, gin.H{"empty_weight": 3000, "loaded_weight": 7000}, 201)
	path = enter("B1004AA")
	c.request("POST", path+"/start", warehouse, gin.H{}, 200)
	c.request("POST", path+"/weigh-empty", scale, gin.H{"empty_weight": 3000}, 201)

	// Exit needs a loaded weight, not merely a weighing row.
	if err := db.Exec("UPDATE visits SET status='waiting_exit' WHERE id=?", path[len("/visits/"):]).Error; err != nil {
		t.Fatal(err)
	}
	c.request("POST", path+"/exit", guard, gin.H{}, 409)

	var dashboard struct {
		ExpeditionTonnage []struct {
			NetWeight float64 `json:"net_weight"`
			Vehicles  int     `json:"vehicles"`
		} `json:"expedition_tonnage"`
	}
	json.Unmarshal(c.request("GET", "/admin/dashboard", admin, nil, 200), &dashboard)
	if len(dashboard.ExpeditionTonnage) != 1 || dashboard.ExpeditionTonnage[0].NetWeight != 5000.5 || dashboard.ExpeditionTonnage[0].Vehicles != 2 {
		t.Fatalf("dashboard tonnage %+v", dashboard.ExpeditionTonnage)
	}

	// Used vehicle types go to the trash but cannot be purged.
	c.request("DELETE", fmt.Sprintf("/admin/vehicle-types/%d", truck.ID), admin, nil, 204)
	c.request("POST", "/admin/trash/vehicle_types/purge", admin, gin.H{"ids": []uint{truck.ID}}, 409)
	c.request("GET", "/admin/trash/vehicle_types", admin, nil, 200)
	c.request("POST", "/admin/trash/vehicle_types/restore", admin, gin.H{"ids": []uint{truck.ID}}, 200)
}
