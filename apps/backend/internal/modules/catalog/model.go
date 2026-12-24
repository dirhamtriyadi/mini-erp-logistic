package catalog

import (
	"time"

	"gorm.io/gorm"
)

type Expedition struct {
	DeletedAt gorm.DeletedAt `json:"-" swaggerignore:"true"`
	ID        uint           `json:"id"`
	Name      string         `json:"name"`
	Address   string         `json:"address"`
	Phone     string         `json:"phone"`
}

type Item struct {
	UnitWeightKG *float64       `json:"unit_weight_kg"`
	DeletedAt    gorm.DeletedAt `json:"-" swaggerignore:"true"`
	ID           uint           `json:"id"`
	Code         string         `json:"code"`
	Name         string         `json:"name"`
	Unit         string         `json:"unit"`
	Active       bool           `json:"active"`
}

type VehicleType struct {
	DeletedAt gorm.DeletedAt `json:"-" swaggerignore:"true"`
	ID        uint           `json:"id"`
	Name      string         `json:"name"`
	Active    bool           `json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
