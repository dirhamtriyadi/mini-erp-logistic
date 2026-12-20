package seeders

import (
	"errors"
	"mini-erp/backend/internal/modules/identity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func RoleSeeder(db *gorm.DB) error {
	defaults := []struct {
		Name string
		Keys []string
	}{
		{"admin", []string{"vehicles.read", "vehicles.manage", "gate_in.create", "visits.cancel.request", "visits.cancel.confirm_empty", "visits.cancel.approve", "visits.cancel.waive_weighing", "users.reset_password", "trash.read", "trash.restore", "trash.purge", "whatsapp.manage", "dashboard.read", "reports.export", "items.read", "items.manage", "expeditions.read", "expeditions.manage", "visits.read", "loads.start", "loads.add", "loads.revise", "loads.complete", "weighings.create", "gate_out.create", "audit.read", "access.manage"}},
		{"gudang", []string{"vehicles.read", "visits.cancel.request", "visits.cancel.confirm_empty", "items.read", "expeditions.read", "visits.read", "loads.start", "loads.add", "loads.revise", "loads.complete"}},
		{"timbang", []string{"vehicles.read", "items.read", "expeditions.read", "visits.read", "weighings.create"}},
		{"satpam", []string{"vehicles.read", "vehicles.manage", "gate_in.create", "visits.cancel.request", "items.read", "expeditions.read", "visits.read", "gate_out.create"}},
		{"driver", []string{"items.read", "expeditions.read", "visits.read.own", "visits.create"}},
	}
	for _, entry := range defaults {
		var role identity.Role
		err := db.Unscoped().Where("name = ?", entry.Name).First(&role).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			role = identity.Role{Name: entry.Name}
			if err = db.Create(&role).Error; err != nil {
				return err
			}
			var permissions []identity.Permission
			if err = db.Where("key IN ?", entry.Keys).Find(&permissions).Error; err != nil {
				return err
			}
			if len(permissions) != len(entry.Keys) {
				return errors.New("run PermissionSeeder before RoleSeeder")
			}
			if err = db.Model(&role).Association("Permissions").Append(&permissions); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if entry.Name == "driver" {
			if err = db.Clauses(clause.OnConflict{DoNothing: true}).Create(&identity.AuthDefault{Method: "driver_contact", RoleID: role.ID}).Error; err != nil {
				return err
			}
			if err = db.Clauses(clause.OnConflict{DoNothing: true}).Create(&identity.AuthDefault{Method: "otp", RoleID: role.ID}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
