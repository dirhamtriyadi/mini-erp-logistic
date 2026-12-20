package identity

import (
	"gorm.io/gorm"
)

type Permission struct {
	ID   uint   `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type Role struct {
	DeletedAt   gorm.DeletedAt `json:"-" swaggerignore:"true"`
	ID          uint           `json:"id"`
	Name        string         `json:"name"`
	Permissions []Permission   `json:"permissions" gorm:"many2many:role_permissions;"`
}

type UserRole struct {
	UserID uint
	RoleID uint
}

type UserPermission struct {
	UserID       uint
	PermissionID uint
}

type RolePermission struct {
	RoleID       uint
	PermissionID uint
}

type AuthDefault struct {
	Method string `gorm:"primaryKey"`
	RoleID uint
}

type User struct {
	DeletedAt    gorm.DeletedAt `json:"-" swaggerignore:"true"`
	ID           uint           `json:"id"`
	Name         string         `json:"name"`
	Username     string         `json:"username" gorm:"uniqueIndex"`
	PasswordHash string         `json:"-"`
	Phone        string         `json:"phone"`
	AuthVersion  uint           `json:"-" gorm:"default:1"`
	Roles        []Role         `json:"roles" gorm:"many2many:user_roles;"`
	Permissions  []Permission   `json:"direct_permissions" gorm:"many2many:user_permissions;"`
	Active       bool           `json:"active"`
}
