package database_test

import (
	"mini-erp/backend/internal/modules/identity"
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
