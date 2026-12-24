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

func TestItemWeightSnapshotPostgres(t *testing.T) {
	db, _, c, admin := setup(t)
	for i, value := range []float64{0, -1, 1.2345, 1e11} {
		c.request("POST", "/admin/items", admin, gin.H{"code": fmt.Sprintf("INVALID%d", i), "name": "Invalid", "unit": "Karton", "unit_weight_kg": value}, 422)
	}
	var item catalog.Item
	json.Unmarshal(c.request("POST", "/admin/items", admin, gin.H{"code": "WEIGHT", "name": "Barang berat", "unit": "Karton", "unit_weight_kg": 12.5}, 201), &item)
	if item.UnitWeightKG == nil || *item.UnitWeightKG != 12.5 {
		t.Fatal("master weight missing")
	}
	e := catalog.Expedition{Name: "Weight"}
	db.Create(&e)
	svc := visits.Visits{DB: db}
	visit, err := svc.Register(visits.Register{Plate: "B1234BW", DriverName: "Supir", ExpeditionID: e.ID}, "+6281234567890")
	if err != nil {
		t.Fatal(err)
	}
	path := "/visits/" + visit.ID
	c.request("POST", path+"/start", admin, gin.H{}, 200)
	var load visits.Load
	json.Unmarshal(c.request("POST", path+"/loads", admin, gin.H{"item_id": item.ID, "qty": 100}, 201), &load)
	c.request("PATCH", fmt.Sprintf("/admin/items/%d", item.ID), admin, gin.H{"unit_weight_kg": 15}, 200)
	var got visits.Visit
	json.Unmarshal(c.request("GET", path, admin, nil, 200), &got)
	if got.WeightComparison == nil || *got.WeightComparison.ExpectedNetWeight != 1250 || *got.Loads[0].UnitWeightKG != 12.5 {
		t.Fatal("master update changed historical reference")
	}
	c.request("PATCH", fmt.Sprintf("%s/loads/%d", path, load.ID), admin, gin.H{"qty": 80, "reason": "Revisi qty"}, 200)
	var vehicleType catalog.VehicleType
	json.Unmarshal(c.request("POST", "/admin/vehicle-types", admin, gin.H{"name": "Truk engkel"}, 201), &vehicleType)
	c.request("PUT", path+"/vehicle-type", admin, gin.H{"vehicle_type_id": vehicleType.ID}, 200)
	c.request("POST", path+"/complete", admin, gin.H{}, 200)
	c.request("POST", path+"/weigh", admin, gin.H{"empty_weight": 4000, "loaded_weight": 4990}, 201)
	json.Unmarshal(c.request("GET", path, admin, nil, 200), &got)
	if *got.WeightComparison.ExpectedNetWeight != 1000 || *got.WeightComparison.Difference != -10 || got.WeightComparison.Status != "under" {
		t.Fatalf("wrong comparison %+v", got.WeightComparison)
	}
	// Comparison is informative, not a new gate-out approval requirement.
	c.request("POST", path+"/exit", admin, gin.H{}, 200)
	// Changing unit without providing a corresponding new weight clears the master reference.
	c.request("PATCH", fmt.Sprintf("/admin/items/%d", item.ID), admin, gin.H{"unit": "PCS"}, 200)
	var updated catalog.Item
	json.Unmarshal(c.request("GET", fmt.Sprintf("/items/%d", item.ID), admin, nil, 200), &updated)
	if updated.UnitWeightKG != nil {
		t.Fatal("weight retained across incompatible unit change")
	}
	// Legacy clients/rows without weight remain supported and never compare as zero.
	var old catalog.Item
	json.Unmarshal(c.request("POST", "/admin/items", admin, gin.H{"code": "OLDWEIGHT", "name": "Old", "unit": "PCS"}, 201), &old)
	next, err := svc.Register(visits.Register{Plate: "B2345BW", DriverName: "Supir", ExpeditionID: e.ID}, "+6281234567890")
	if err != nil {
		t.Fatal(err)
	}
	var actor identity.User
	db.First(&actor, "username=?", "admin")
	if err = svc.Transition(next.ID, actor.ID, visits.Loading); err != nil {
		t.Fatal(err)
	}
	if err = svc.AddLoad(next.ID, actor.ID, old.ID, 10); err != nil {
		t.Fatal(err)
	}
	c.request("PATCH", fmt.Sprintf("/admin/items/%d", old.ID), admin, gin.H{"unit_weight_kg": 3}, 200)
	got, err = svc.Get(next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.WeightComparison.Status != "missing_reference" || got.WeightComparison.ExpectedNetWeight != nil || got.WeightComparison.Difference != nil {
		t.Fatal("historical missing weight fabricated")
	}
}
