package visits

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/apperror"
	"regexp"
	"strings"
)

type VehicleInput struct {
	Plate        string `json:"plate" validate:"required,min=3,max=16"`
	DriverName   string `json:"driver_name" validate:"required,min=2,max=100"`
	Phone        string `json:"phone" validate:"omitempty,max=32"`
	ExpeditionID uint   `json:"expedition_id" validate:"required"`
}
type EntryInput struct {
	PreviousVisitID string `json:"previous_visit_id" validate:"omitempty,uuid"`
	DriverName      string `json:"driver_name" validate:"required,min=2,max=100"`
	Phone           string `json:"phone" validate:"required,max=32"`
	ExpeditionID    uint   `json:"expedition_id" validate:"required"`
}
type ActiveVisitSummary struct {
	ID          string `json:"id"`
	QueueNumber string `json:"queue_number"`
	Status      string `json:"status"`
}
type VehicleLookup struct {
	Vehicle     Vehicle             `json:"vehicle"`
	ActiveVisit *ActiveVisitSummary `json:"active_visit"`
	LastVisitID string              `json:"last_visit_id"`
}

var contactPattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func normalizedPhone(s string) string {
	s = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(s))
	if strings.HasPrefix(s, "0") {
		s = "+62" + s[1:]
	} else if strings.HasPrefix(s, "62") {
		s = "+" + s
	}
	return s
}
func (v Visits) RegisterVehicle(in VehicleInput, p *identity.Principal) (Vehicle, error) {
	plate := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(in.Plate), " ", ""))
	phone := normalizedPhone(in.Phone)
	if p.DriverSessionID != "" || !p.Can("vehicles.manage") {
		phone = p.Phone
	}
	result := Vehicle{Plate: plate, DriverName: strings.TrimSpace(in.DriverName), Phone: phone, ExpeditionID: &in.ExpeditionID}
	if !platePattern.MatchString(plate) || result.DriverName == "" || !contactPattern.MatchString(phone) {
		return result, apperror.ErrInvalid
	}
	if p.DriverSessionID != "" {
		result.DriverSessionID = &p.DriverSessionID
	}
	err := v.DB.Transaction(func(tx *gorm.DB) error {
		var expedition catalog.Expedition
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&expedition, in.ExpeditionID).Error; err != nil {
			return err
		}
		// Existing plates must be handled by staff, never claimed by a phone-only session.
		if err := tx.Omit("Expedition").Create(&result).Error; err != nil {
			return err
		}
		result.Expedition = &expedition
		return nil
	})
	return result, err
}
func (v Visits) LookupVehicle(qr string, p *identity.Principal) (VehicleLookup, error) {
	out := VehicleLookup{}
	if _, err := uuid.Parse(qr); err != nil {
		return out, apperror.ErrInvalid
	}
	query := v.DB.Preload("Expedition", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Where("qr_code = ?", qr)
	if !p.Can("vehicles.read") && !p.Can("vehicles.manage") && !p.Can("gate_in.create") {
		if p.DriverSessionID == "" {
			return out, gorm.ErrRecordNotFound
		}
		query = query.Where("driver_session_id = ?", p.DriverSessionID)
	}
	if err := query.First(&out.Vehicle).Error; err != nil {
		return out, err
	}
	var latest Visit
	err := v.DB.Where("vehicle_id = ?", out.Vehicle.ID).Order("created_at desc,id desc").First(&latest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	// Guest sessions may see their own current visit, not past visits from other sessions.
	if p.DriverSessionID != "" && !ownsVisit(p, latest) {
		return out, nil
	}
	out.LastVisitID = latest.ID
	if latest.Status != Exited {
		out.ActiveVisit = &ActiveVisitSummary{ID: latest.ID, QueueNumber: latest.QueueNumber, Status: latest.Status}
	}
	return out, nil
}
func (v Visits) Enter(qr string, in EntryInput, user uint) (Visit, bool, error) {
	var result Visit
	created := false
	if _, err := uuid.Parse(qr); err != nil {
		return result, false, apperror.ErrInvalid
	}
	phone := normalizedPhone(in.Phone)
	if !contactPattern.MatchString(phone) || strings.TrimSpace(in.DriverName) == "" {
		return result, false, apperror.ErrInvalid
	}
	err := v.DB.Transaction(func(tx *gorm.DB) error {
		var vehicle Vehicle
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&vehicle, "qr_code = ?", qr).Error; err != nil {
			return err
		}
		err := tx.Where("vehicle_id = ? AND status <> ?", vehicle.ID, Exited).First(&result).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var previous Visit
		err = tx.Where("vehicle_id = ?", vehicle.ID).Order("created_at desc,id desc").First(&previous).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if previous.ID != in.PreviousVisitID {
			return fmt.Errorf("%w: pindai ulang kendaraan sebelum membuat kunjungan baru", apperror.ErrConflict)
		}
		var expedition catalog.Expedition
		if err = tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&expedition, in.ExpeditionID).Error; err != nil {
			return err
		}
		var guard identity.User
		if err = tx.First(&guard, user).Error; err != nil {
			return err
		}
		owner := vehicle.DriverSessionID
		if vehicle.Phone != phone || vehicle.DriverName != strings.TrimSpace(in.DriverName) {
			owner = nil
		}
		if err = tx.Model(&vehicle).Updates(map[string]any{"driver_name": strings.TrimSpace(in.DriverName), "phone": phone, "expedition_id": in.ExpeditionID, "driver_session_id": owner}).Error; err != nil {
			return err
		}
		result = Visit{ID: uuid.NewString(), VehicleID: vehicle.ID, DriverName: strings.TrimSpace(in.DriverName), Phone: phone, ExpeditionID: in.ExpeditionID, DriverSessionID: owner, Status: Queued, PlateAtEntry: vehicle.Plate, ExpeditionNameAtEntry: expedition.Name}
		if err = tx.Omit("QueueNumber", "Vehicle", "Expedition", "Loads", "Weighing", "GateOut", "GateEntry", "Cancellation").Create(&result).Error; err != nil {
			return err
		}
		if err = tx.Create(&GateEntry{VisitID: result.ID, UserID: user, UserName: guard.Name}).Error; err != nil {
			return err
		}
		if err = tx.Create(&Audit{VisitID: result.ID, Actor: fmt.Sprintf("user:%d", user), Action: "gate_in"}).Error; err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return result, false, err
	}
	result, err = v.Get(result.ID)
	return result, created, err
}
