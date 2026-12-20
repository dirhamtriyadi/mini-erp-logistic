// Package seeders contains explicit, repeatable initialization data.
package seeders

import (
	"fmt"

	"gorm.io/gorm"
)

type Seeder struct {
	Name string
	Run  func(*gorm.DB) error
}

// Register new seeder files here in dependency order.
func Registry() []Seeder {
	return []Seeder{
		{"PermissionSeeder", PermissionSeeder},
		{"RoleSeeder", RoleSeeder},
		{"AdminSeeder", AdminSeeder},
	}
}

// Run executes all seeders, or a named seeder, in httpx.One transaction. Reruns preserve existing data.
func Run(db *gorm.DB, name string) error {
	if name != "" {
		found := false
		for _, s := range Registry() {
			if s.Name == name {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("unknown seeder %q", name)
		}
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT set_config('aruslog.actor_name','system:seed',true)").Error; err != nil {
			return err
		}
		if err := tx.Exec("SELECT pg_advisory_xact_lock(417803)").Error; err != nil {
			return err
		}
		for _, s := range Registry() {
			if name == "" || name == s.Name {
				if err := s.Run(tx); err != nil {
					return fmt.Errorf("%s: %w", s.Name, err)
				}
			}
		}
		return nil
	})
}
