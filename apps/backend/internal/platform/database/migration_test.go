package database_test

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/database"
	"mini-erp/backend/internal/testutil"
	"mini-erp/backend/migrations"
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
