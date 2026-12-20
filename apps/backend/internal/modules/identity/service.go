package identity

import (
	"mini-erp/backend/internal/platform/apperror"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ResolveIDs validates the entire replacement before any association is changed.
func ResolveIDs(tx *gorm.DB, roleIDs, permissionIDs []uint) ([]Role, []Permission, error) {
	roles := []Role{}
	permissions := []Permission{}
	if len(roleIDs) > 0 {
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
			return nil, nil, err
		}
		if len(roles) != len(roleIDs) {
			return nil, nil, apperror.ErrInvalid
		}
	}
	if len(permissionIDs) > 0 {
		if err := tx.Where("id IN ?", permissionIDs).Find(&permissions).Error; err != nil {
			return nil, nil, err
		}
		if len(permissions) != len(permissionIDs) {
			return nil, nil, apperror.ErrInvalid
		}
	}
	return roles, permissions, nil
}

func ReplaceUserAccess(tx *gorm.DB, id uint, roleIDs, permissionIDs []uint) error {
	var user User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
		return err
	}
	roles, permissions, err := ResolveIDs(tx, roleIDs, permissionIDs)
	if err != nil {
		return err
	}
	if err = tx.Model(&user).Association("Roles").Replace(&roles); err != nil {
		return err
	}
	return tx.Model(&user).Association("Permissions").Replace(&permissions)
}
