package database_test

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"mini-erp/backend/migrations"
	"mini-erp/backend/seeders"
	"strings"
	"testing"
)

func TestLegacyAccessMigration(t *testing.T) {
	db := testutil.Database(t)
	if err := db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"001_initial.sql", "002_gate_out_actor_name.sql"} {
		sql, _ := migrations.Files.ReadFile(name)
		if err := db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
		db.Exec("INSERT INTO schema_migrations(version) VALUES (?)", name)
	}
	if err := db.Exec("INSERT INTO users(name,username,password_hash,role) VALUES ('Legacy','legacy','unchanged','gudang')").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var user identity.User
	db.Where("username = ?", "legacy").First(&user)
	if user.PasswordHash != "unchanged" {
		t.Fatal("migration reset password")
	}
	principal, err := identity.Resolve(db, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !principal.Can("loads.add") || principal.Can("access.manage") {
		t.Fatal("legacy role mapping incorrect")
	}
	if db.Migrator().HasColumn("users", "role") {
		t.Fatal("static role column still exists")
	}
}

func TestDriverContactUpgradePreservesExistingData(t *testing.T) {
	db := testutil.Database(t)
	if err := db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	entries, err := migrations.Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() >= "009_driver_contact_sessions.sql" {
			continue
		}
		sql, err := migrations.Files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if err = db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Exec("INSERT INTO schema_migrations(version) VALUES (?)", entry.Name()).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err = seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	// Simulate a deployed version without the new default. Upgrade must initialize
	// it without rerunning seeders or altering existing user credentials.
	if err = db.Exec("DELETE FROM auth_defaults WHERE method='driver_contact'").Error; err != nil {
		t.Fatal(err)
	}
	var oldDefault identity.AuthDefault
	if err = db.First(&oldDefault, "method = ?", "otp").Error; err != nil {
		t.Fatal(err)
	}
	var before identity.User
	if err = db.First(&before, "username = ?", "admin").Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("INSERT INTO expeditions(name) VALUES ('Legacy'); INSERT INTO vehicles(plate) VALUES ('B123OLD'); INSERT INTO visits(id,vehicle_id,driver_name,phone,expedition_id,status) VALUES ('00000000-0000-4000-8000-000000000001',1,'Legacy driver','+6281234567890',1,'queued')").Error; err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var newDefault identity.AuthDefault
	if err = db.First(&newDefault, "method = ?", "driver_contact").Error; err != nil {
		t.Fatal(err)
	}
	if newDefault.RoleID != oldDefault.RoleID {
		t.Fatal("upgrade changed the configured default role")
	}
	var after identity.User
	if err = db.First(&after, before.ID).Error; err != nil {
		t.Fatal(err)
	}
	if before.PasswordHash != after.PasswordHash || before.AuthVersion != after.AuthVersion {
		t.Fatal("upgrade changed existing credentials")
	}
	var count int64
	if err = db.Table("visits").Where("phone = ? AND driver_session_id IS NULL", "+6281234567890").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("upgrade reassigned or lost historical visits")
	}
}

func TestVehicleIdentityUpgradeBackfillsWithoutInventingGateEntry(t *testing.T) {
	db := testutil.Database(t)
	if err := db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	entries, _ := migrations.Files.ReadDir(".")
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() >= "010_vehicle_identity_and_cancellation.sql" {
			continue
		}
		sql, err := migrations.Files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if err = db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Exec("INSERT INTO schema_migrations(version) VALUES (?)", entry.Name()).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO expeditions(id,name) VALUES (100,'Legacy expedition'); INSERT INTO vehicles(id,plate) VALUES (100,'B100OLD'); INSERT INTO visits(id,vehicle_id,driver_name,phone,expedition_id,status) VALUES ('00000000-0000-4000-8000-000000000010',100,'Supir lama','+6281234567890',100,'waiting_exit')`).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var vehicle visits.Vehicle
	if err := db.First(&vehicle, 100).Error; err != nil {
		t.Fatal(err)
	}
	if vehicle.QRCode == "" || vehicle.DriverName != "Supir lama" {
		t.Fatal("vehicle identity not backfilled")
	}
	v, err := (visits.Visits{DB: db}).Get("00000000-0000-4000-8000-000000000010")
	if err != nil {
		t.Fatal(err)
	}
	if v.PlateAtEntry != "B100OLD" || v.ExpeditionNameAtEntry != "Legacy expedition" || v.GateEntry != nil || v.Status != visits.WaitingExit {
		t.Fatal("legacy history modified or invented")
	}
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var again visits.Vehicle
	db.First(&again, 100)
	if again.QRCode != vehicle.QRCode {
		t.Fatal("migration rerun changed QR")
	}

	for role, want := range map[string]int64{"admin": 0, "gudang": 0, "timbang": 0, "satpam": 1} {
		var count int64
		if err := db.Table("role_permissions rp").Joins("JOIN roles r ON r.id=rp.role_id").Joins("JOIN permissions p ON p.id=rp.permission_id").Where("r.name=? AND p.key LIKE 'visits.cancel.%'", role).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Fatalf("upgraded role %s has %d cancellation grants, want %d", role, count, want)
		}
	}
}

func TestDirectCancellationUpgradePreservesLegacyDecision(t *testing.T) {
	db := testutil.Database(t)
	if err := db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	entries, err := migrations.Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() >= "012_direct_guard_cancellation.sql" {
			continue
		}
		sql, err := migrations.Files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if err = db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Exec("INSERT INTO schema_migrations(version) VALUES (?)", entry.Name()).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err = db.Exec(`INSERT INTO users(id,name,username,password_hash) VALUES (100,'Satpam lama','legacy-guard','unchanged');
 INSERT INTO expeditions(id,name) VALUES (100,'Legacy');
 INSERT INTO vehicles(id,plate) VALUES (100,'B100OLD'),(101,'B101OLD');
 INSERT INTO visits(id,vehicle_id,driver_name,phone,expedition_id,status) VALUES
 ('00000000-0000-4000-8000-000000000010',100,'Supir','+6281234567890',100,'cancelled_waiting_exit'),
 ('00000000-0000-4000-8000-000000000011',101,'Supir','+6281234567890',100,'cancel_requested');
 INSERT INTO cancellations(visit_id,reason,from_status,requested_by,requester_name,approved_by,approver_name,approved_at) VALUES
 ('00000000-0000-4000-8000-000000000010','Lama','queued',100,'Pengaju',100,'Satpam historis','2026-12-19T01:00:00Z'),
 ('00000000-0000-4000-8000-000000000011','Tertunda','queued',100,'Pengaju',NULL,'',NULL);`).Error; err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var rows []visits.Cancellation
	if err = db.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].CancelledBy == nil || *rows[0].CancelledBy != 100 || rows[0].CancellerName != "Satpam historis" || rows[0].CancelledAt == nil || !rows[0].CancelledAt.Equal(*rows[0].ApprovedAt) {
		t.Fatal("historical cancellation decision lost")
	}
	if rows[1].CancelledAt != nil || rows[1].CancelledBy != nil {
		t.Fatal("migration invented a pending decision")
	}
}

func TestGateToExitFlowUpgrade(t *testing.T) {
	db := testutil.Database(t)
	if err := db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	entries, err := migrations.Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() >= "016_gate_to_exit_flow.sql" {
			continue
		}
		sql, err := migrations.Files.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if err = db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Exec("INSERT INTO schema_migrations(version) VALUES (?)", entry.Name()).Error; err != nil {
			t.Fatal(err)
		}
	}
	// A deployed installation: built-in roles with the previous grants and one finished weighing.
	if err = db.Exec(`INSERT INTO roles(name) VALUES ('admin'),('gudang'),('timbang'),('satpam');
 INSERT INTO permissions(key,name) VALUES ('items.read','a'),('expeditions.read','b'),('visits.read','c'),('loads.complete','d') ON CONFLICT(key) DO NOTHING;
 INSERT INTO role_permissions(role_id,permission_id) SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.name='gudang' AND p.key='loads.complete';
 INSERT INTO users(id,name,username,password_hash) VALUES (100,'Timbang','scale','unchanged');
 INSERT INTO expeditions(id,name) VALUES (100,'Legacy'); INSERT INTO vehicles(id,plate) VALUES (100,'B100OLD');
 INSERT INTO visits(id,vehicle_id,driver_name,phone,expedition_id,status) VALUES ('00000000-0000-4000-8000-000000000016',100,'Supir','+6281234567890',100,'waiting_exit');
 INSERT INTO weighings(visit_id,empty_weight,loaded_weight,net_weight,user_id,created_at) VALUES ('00000000-0000-4000-8000-000000000016',4000,6000,2000,100,'2026-12-20T01:00:00Z')`).Error; err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	v, err := (visits.Visits{DB: db}).Get("00000000-0000-4000-8000-000000000016")
	if err != nil {
		t.Fatal(err)
	}
	w := v.Weighing
	if w == nil || w.NetWeight == nil || *w.NetWeight != 2000 || w.EmptyWeighedBy == nil || *w.EmptyWeighedBy != 100 || w.LoadedWeighedBy == nil || *w.LoadedWeighedBy != 100 || w.EmptyWeighedAt == nil || !w.EmptyWeighedAt.Equal(w.CreatedAt) || w.LoadedWeighedAt == nil || !w.LoadedWeighedAt.Equal(w.CreatedAt) {
		t.Fatalf("weighing not backfilled: %+v", w)
	}
	if v.VehicleTypeID != nil || v.VehicleType != nil {
		t.Fatal("migration invented a vehicle type")
	}
	check := func() {
		t.Helper()
		for role, want := range map[string]map[string]bool{
			"checker": {"loads.complete": true, "visits.read": true, "vehicle_types.read": true, "items.read": true, "vehicle_types.manage": false},
			"gudang":  {"loads.complete": false, "vehicle_types.read": true},
			"admin":   {"vehicle_types.read": true, "vehicle_types.manage": true},
		} {
			for key, granted := range want {
				var n int64
				if err := db.Table("role_permissions rp").Joins("JOIN roles r ON r.id=rp.role_id").Joins("JOIN permissions p ON p.id=rp.permission_id").Where("r.name=? AND p.key=?", role, key).Count(&n).Error; err != nil {
					t.Fatal(err)
				}
				if (n == 1) != granted {
					t.Fatalf("role %s permission %s: granted=%d", role, key, n)
				}
			}
		}
	}
	check()
	if err = seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestFreshInstallSeedsCheckerRole(t *testing.T) {
	db := testutil.Database(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := db.Table("roles").Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("migration created roles on an empty install: %d %v", n, err)
	}
	if err := seeders.Run(db, ""); err != nil {
		t.Fatal(err)
	}
	var keys []string
	if err := db.Table("role_permissions rp").Joins("JOIN roles r ON r.id=rp.role_id").Joins("JOIN permissions p ON p.id=rp.permission_id").Where("r.name='checker'").Order("p.key").Pluck("p.key", &keys).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Join(keys, ",") != "expeditions.read,items.read,loads.complete,vehicle_types.read,vehicles.read,visits.read" {
		t.Fatalf("checker grants: %v", keys)
	}
}
