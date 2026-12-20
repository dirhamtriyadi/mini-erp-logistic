package seeders

import (
	"errors"
	"mini-erp/backend/internal/modules/identity"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Initial credentials belong to initialization data, not environment configuration.
// Change this password through /me/password after project setup.
const InitialAdminUsername = "admin"
const InitialAdminPassword = "SetupAdmin123!"

func AdminSeeder(db *gorm.DB) error {
	var existing identity.User
	err := db.Unscoped().Where("username = ?", InitialAdminUsername).First(&existing).Error
	if err == nil {
		return nil
	} // Never reset passwords or restore revoked grants on rerun.
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	var role identity.Role
	if err = db.Where("name = ?", "admin").First(&role).Error; err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(InitialAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := identity.User{Name: "Administrator", Username: InitialAdminUsername, PasswordHash: string(hash), Active: true, AuthVersion: 1}
	if err = db.Create(&user).Error; err != nil {
		return err
	}
	return db.Create(&identity.UserRole{UserID: user.ID, RoleID: role.ID}).Error
}
