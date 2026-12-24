package visits

import (
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/database"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTransitions(t *testing.T) {
	states := []string{Registered, Queued, Loading, Loaded, Weighed, WaitingExit, Exited}
	for i, from := range states {
		for j, to := range states {
			if CanTransition(from, to) != (j == i+1) {
				t.Errorf("unexpected transition %s -> %s", from, to)
			}
		}
	}
}

func TestNumbers(t *testing.T) {
	for _, n := range []float64{0, -1, 1e11, 1.0001} {
		if validNumber(n) {
			t.Errorf("accepted %v", n)
		}
	}
	if !validNumber(1.125) {
		t.Fatal("valid quantity rejected")
	}
}

func TestWorkflowPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for PostgreSQL integration test")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	suffix := uuid.NewString()
	u := identity.User{Name: "Test", Username: suffix, PasswordHash: "unused", Active: true}
	e := catalog.Expedition{Name: suffix}
	i := catalog.Item{Code: suffix, Name: "Barang A", Unit: "Karton", Active: true}
	for _, row := range []any{&u, &e, &i} {
		if err = db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	v := Visits{db}
	registration := Register{Plate: "B" + suffix[:8], DriverName: "Test Driver", ExpeditionID: e.ID}
	visit, err := v.Register(registration, "+628123456789")
	if err != nil {
		t.Fatal(err)
	}
	if visit.QueueNumber == "" {
		t.Fatal("queue not generated")
	}
	if _, err = v.Register(registration, "+628123456789"); err == nil {
		t.Fatal("duplicate active visit accepted")
	}
	if v.Exit(visit.ID, u.ID) == nil {
		t.Fatal("premature exit accepted")
	}
	if err = v.Transition(visit.ID, u.ID, Loading); err != nil {
		t.Fatal(err)
	}
	if v.Transition(visit.ID, u.ID, Loaded) == nil {
		t.Fatal("empty loading accepted")
	}
	if err = v.AddLoad(visit.ID, u.ID, i.ID, 100); err != nil {
		t.Fatal(err)
	}
	loaded, err := v.Get(visit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = v.Revise(visit.ID, u.ID, loaded.Loads[0].ID, 110, "Koreksi hitung"); err != nil {
		t.Fatal(err)
	}
	var revisions int64
	db.Model(&LoadRevision{}).Where("load_id = ?", loaded.Loads[0].ID).Count(&revisions)
	if revisions != 1 {
		t.Fatal("missing revision")
	}
	if v.Transition(visit.ID, u.ID, Loaded) == nil {
		t.Fatal("loading completed without vehicle type")
	}
	vehicleType := catalog.VehicleType{Name: suffix, Active: true}
	if err = db.Create(&vehicleType).Error; err != nil {
		t.Fatal(err)
	}
	if err = v.SetVehicleType(visit.ID, u.ID, vehicleType.ID); err != nil {
		t.Fatal(err)
	}
	if err = v.Transition(visit.ID, u.ID, Loaded); err != nil {
		t.Fatal(err)
	}
	if v.Revise(visit.ID, u.ID, loaded.Loads[0].ID, 120, "Late change") == nil {
		t.Fatal("late revision accepted")
	}
	empty, high := 4000.125, 5000.0
	if v.Weigh(visit.ID, u.ID, &high, 4000) == nil {
		t.Fatal("negative net accepted")
	}
	if err = v.Weigh(visit.ID, u.ID, &empty, 6000.5); err != nil {
		t.Fatal(err)
	}
	ready, err := v.Get(visit.ID)
	if err != nil || ready.Status != WaitingExit || ready.Weighing == nil {
		t.Fatalf("not ready for gate: %+v %v", ready, err)
	}
	var history []Audit
	if err = db.Where("visit_id = ?", visit.ID).Order("id").Find(&history).Error; err != nil {
		t.Fatal(err)
	}
	stages := []string{}
	for _, event := range history {
		switch event.Action {
		case Registered, Queued, Loading, Loaded, Weighed, WaitingExit:
			stages = append(stages, event.Action)
		}
	}
	expected := []string{Registered, Queued, Loading, Loaded, Weighed, WaitingExit}
	if len(stages) != len(expected) {
		t.Fatalf("missing stages: %v", stages)
	}
	for i := range expected {
		if stages[i] != expected[i] {
			t.Fatalf("stage order: %v", stages)
		}
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for n := 0; n < 2; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- v.Exit(visit.ID, u.ID) }()
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("gate out successful %d times", success)
	}
	if _, err = v.Register(registration, "+628123456789"); err != nil {
		t.Fatal("return visit rejected", err)
	}
}
