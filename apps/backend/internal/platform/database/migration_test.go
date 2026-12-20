package database_test

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"mini-erp/backend/migrations"
	"mini-erp/backend/seeders"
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

	for role, want := range map[string]int64{"admin": 0, "gudang": 0, "timbang": 0, "satpam": 2} {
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
