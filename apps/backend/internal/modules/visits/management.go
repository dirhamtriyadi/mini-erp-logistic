package visits

import (
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/platform/apperror"
	"strings"
	"time"
)

type EditInput struct {
	VehicleInput
	Reason string `json:"reason" validate:"required,min=3,max=500"`
}
type ReasonInput struct {
	Reason string `json:"reason" validate:"required,min=3,max=500"`
}

func editValues(tx *gorm.DB, in EditInput) (map[string]any, error) {
	plate, phone, name := NormalizePlate(in.Plate), normalizedPhone(in.Phone), strings.TrimSpace(in.DriverName)
	if !platePattern.MatchString(plate) || !contactPattern.MatchString(phone) || len(name) < 2 || len(strings.TrimSpace(in.Reason)) < 3 {
		return nil, apperror.ErrInvalid
	}
	var expedition catalog.Expedition
	if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&expedition, in.ExpeditionID).Error; err != nil {
		return nil, err
	}
	return map[string]any{"plate": plate, "driver_name": name, "phone": phone, "expedition_id": in.ExpeditionID, "change_reason": strings.TrimSpace(in.Reason), "expedition_name_at_entry": expedition.Name}, nil
}
func (v Visits) UpdateVehicle(qr string, in EditInput) error {
	if _, err := uuid.Parse(qr); err != nil {
		return apperror.ErrInvalid
	}
	return v.DB.Transaction(func(tx *gorm.DB) error {
		var row Vehicle
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "qr_code = ?", qr).Error; err != nil {
			return err
		}
		values, err := editValues(tx, in)
		if err != nil {
			return err
		}
		delete(values, "expedition_name_at_entry")
		// Corrected contact identity must not transfer ownership of a phone-only session.
		if row.DriverName != values["driver_name"] || row.Phone != values["phone"] {
			values["driver_session_id"] = nil
		}
		return tx.Model(&row).Updates(values).Error
	})
}
func (v Visits) UpdateVisit(id string, user uint, in EditInput) error {
	return v.mutate(id, user, "identity_corrected", func(tx *gorm.DB, row *Visit) error {
		values, err := editValues(tx, in)
		if err != nil {
			return err
		}
		values["plate_at_entry"] = values["plate"]
		delete(values, "plate")
		if row.DriverName != values["driver_name"] || row.Phone != values["phone"] {
			values["driver_session_id"] = nil
		}
		// Correct this visit's snapshot only. Vehicle identity, QR, status, weights,
		// loads, gate timestamps and historical visits are not rewritten.
		return tx.Model(row).Updates(values).Error
	})
}
func (v Visits) DeleteVehicle(qr, reason string) error {
	if _, err := uuid.Parse(qr); err != nil {
		return apperror.ErrInvalid
	}
	if len(strings.TrimSpace(reason)) < 3 {
		return apperror.ErrInvalid
	}
	return v.DB.Transaction(func(tx *gorm.DB) error {
		var row Vehicle
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "qr_code = ?", qr).Error; err != nil {
			return err
		}
		var active int64
		if err := tx.Model(&Visit{}).Where("vehicle_id=? AND status<>?", row.ID, Exited).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return fmt.Errorf("%w: kendaraan masih memiliki operasional aktif; selesaikan atau pindahkan operasional ke Sampah dahulu", apperror.ErrConflict)
		}
		return tx.Model(&row).Updates(map[string]any{"deleted_at": time.Now(), "change_reason": strings.TrimSpace(reason), "driver_session_id": nil}).Error
	})
}
func (v Visits) DeleteVisit(id string, user uint, reason string) error {
	if len(strings.TrimSpace(reason)) < 3 {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "soft_deleted", func(tx *gorm.DB, row *Visit) error {
		return tx.Model(row).Updates(map[string]any{"deleted_at": time.Now(), "change_reason": strings.TrimSpace(reason)}).Error
	})
}
