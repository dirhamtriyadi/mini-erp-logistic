package visits

import (
	"fmt"
	"math"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/apperror"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var platePattern = regexp.MustCompile(`^[A-Z0-9]{3,12}$`)

type Visits struct{ DB *gorm.DB }

type Register struct {
	Plate        string `json:"plate" validate:"required,min=3,max=16"`
	DriverName   string `json:"driver_name" validate:"required,min=2,max=100"`
	ExpeditionID uint   `json:"expedition_id" validate:"required"`
}

func (v Visits) Register(in Register, phone string, driverSession ...string) (Visit, error) {
	result := Visit{}
	plate := NormalizePlate(in.Plate)
	if !platePattern.MatchString(plate) || strings.TrimSpace(in.DriverName) == "" {
		return result, apperror.ErrInvalid
	}
	err := v.DB.Transaction(func(tx *gorm.DB) error {
		var expedition catalog.Expedition
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&expedition, in.ExpeditionID).Error; err != nil {
			return err
		}
		vehicle := Vehicle{Plate: plate}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "plate"}}, DoNothing: true}).Create(&vehicle).Error; err != nil {
			return err
		}
		if err := tx.Where("plate = ?", plate).First(&vehicle).Error; err != nil {
			return err
		}
		result = Visit{ID: uuid.NewString(), VehicleID: vehicle.ID, DriverName: strings.TrimSpace(in.DriverName), Phone: phone, ExpeditionID: in.ExpeditionID, Status: Registered, PlateAtEntry: plate, ExpeditionNameAtEntry: expedition.Name}
		if len(driverSession) > 0 && driverSession[0] != "" {
			result.DriverSessionID = &driverSession[0]
		}
		actor := "driver:" + phone
		if result.DriverSessionID != nil {
			actor = "driver-session:" + *result.DriverSessionID
		}
		if err := tx.Omit("QueueNumber", "Vehicle", "Expedition", "Loads", "Weighing", "GateOut", "VehicleType").Create(&result).Error; err != nil {
			return err
		}
		if err := tx.Create(&Audit{VisitID: result.ID, Actor: actor, Action: Registered}).Error; err != nil {
			return err
		}
		if err := tx.Model(&result).Update("status", Queued).Error; err != nil {
			return err
		}
		return tx.Create(&Audit{VisitID: result.ID, Actor: actor, Action: Queued}).Error
	})
	if err != nil {
		return result, err
	}
	return v.Get(result.ID)
}

func (v Visits) Get(id string) (Visit, error) {
	var visit Visit
	err := v.DB.Preload("Vehicle", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Expedition", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Loads.Item", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("VehicleType", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Weighing").Preload("GateOut").Preload("GateEntry").Preload("Cancellation.Returns").First(&visit, "id = ?", id).Error
	return visit, err
}

func (v Visits) mutate(id string, user uint, action string, fn func(*gorm.DB, *Visit) error) error {
	return v.DB.Transaction(func(tx *gorm.DB) error {
		var visit Visit
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&visit, "id = ?", id).Error; err != nil {
			return err
		}
		if err := fn(tx, &visit); err != nil {
			return err
		}
		return tx.Create(&Audit{VisitID: id, Actor: fmt.Sprintf("user:%d", user), Action: action}).Error
	})
}

func (v Visits) Transition(id string, user uint, to string) error {
	return v.mutate(id, user, to, func(tx *gorm.DB, visit *Visit) error {
		if !CanTransition(visit.Status, to) || (to != Loading && to != Loaded) {
			return apperror.ErrConflict
		}
		if to == Loaded {
			var n int64
			if err := tx.Model(&Load{}).Where("visit_id = ?", id).Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				return apperror.ErrInvalid
			}
			if visit.VehicleTypeID == nil {
				return fmt.Errorf("%w: tipe mobil belum dipilih", apperror.ErrInvalid)
			}
		}
		return tx.Model(visit).Update("status", to).Error
	})
}

func validNumber(n float64) bool {
	return n > 0 && n < 1e11 && !math.IsNaN(n) && !math.IsInf(n, 0) && math.Abs(n*1000-math.Round(n*1000)) < 0.01
}

func (v Visits) AddLoad(id string, user, itemID uint, qty float64) error {
	if !validNumber(qty) {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "load_added", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != Loading {
			return apperror.ErrConflict
		}
		var item catalog.Item
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&item, "id = ? AND active = true", itemID).Error; err != nil {
			return err
		}
		return tx.Create(&Load{VisitID: id, ItemID: item.ID, Qty: qty, Unit: item.Unit, UnitWeightKG: item.UnitWeightKG}).Error
	})
}

func (v Visits) Revise(id string, user, loadID uint, qty float64, reason string) error {
	if !validNumber(qty) || strings.TrimSpace(reason) == "" {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "load_revised", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != Loading {
			return apperror.ErrConflict
		}
		var load Load
		if err := tx.First(&load, "id = ? AND visit_id = ?", loadID, id).Error; err != nil {
			return err
		}
		if err := tx.Create(&LoadRevision{LoadID: load.ID, OldQty: load.Qty, NewQty: qty, UserID: user, Reason: strings.TrimSpace(reason)}).Error; err != nil {
			return err
		}
		return tx.Model(&load).Update("qty", qty).Error
	})
}

// SetVehicleType records the vehicle type chosen during loading, with a name snapshot.
func (v Visits) SetVehicleType(id string, user, typeID uint) error {
	return v.mutate(id, user, "vehicle_type_set", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != Loading {
			return apperror.ErrConflict
		}
		var vehicleType catalog.VehicleType
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&vehicleType, "id = ? AND active = true", typeID).Error; err != nil {
			return err
		}
		return tx.Model(visit).Updates(map[string]any{"vehicle_type_id": vehicleType.ID, "vehicle_type_name_at_load": vehicleType.Name}).Error
	})
}

// WeighEmpty records the optional first weighing. It never changes the status.
func (v Visits) WeighEmpty(id string, user uint, empty float64) error {
	if !validNumber(empty) {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "weigh_empty", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != Queued && visit.Status != Loading {
			return apperror.ErrConflict
		}
		var n int64
		if err := tx.Model(&Weighing{}).Where("visit_id = ?", id).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return apperror.ErrConflict
		}
		now := time.Now()
		return tx.Create(&Weighing{VisitID: id, UserID: user, EmptyWeight: &empty, EmptyWeighedBy: &user, EmptyWeighedAt: &now}).Error
	})
}

// Weigh records the loaded weighing. empty may be nil; if an empty weight was
// already recorded, a supplied value must match it.
func (v Visits) Weigh(id string, user uint, empty *float64, loaded float64) error {
	if !validNumber(loaded) || (empty != nil && !validNumber(*empty)) {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "weigh_loaded", func(tx *gorm.DB, visit *Visit) error {
		if !CanTransition(visit.Status, Weighed) {
			return apperror.ErrConflict
		}
		var rows []Weighing
		if err := tx.Where("visit_id = ?", id).Limit(1).Find(&rows).Error; err != nil {
			return err
		}
		row := Weighing{VisitID: id}
		if len(rows) > 0 {
			row = rows[0]
		}
		now := time.Now()
		if empty != nil {
			if row.EmptyWeight == nil {
				row.EmptyWeight, row.EmptyWeighedBy, row.EmptyWeighedAt = empty, &user, &now
			} else if math.Round(*row.EmptyWeight*1000) != math.Round(*empty*1000) {
				return fmt.Errorf("%w: berat kosong berbeda dengan yang sudah tercatat", apperror.ErrConflict)
			}
		}
		if row.EmptyWeight != nil {
			if loaded <= *row.EmptyWeight {
				return apperror.ErrInvalid
			}
			net := math.Round((loaded-*row.EmptyWeight)*1000) / 1000
			row.NetWeight = &net
		}
		row.LoadedWeight, row.LoadedWeighedBy, row.LoadedWeighedAt, row.UserID = &loaded, &user, &now, user
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		for _, status := range []string{Weighed, WaitingExit} {
			if err := tx.Model(visit).Update("status", status).Error; err != nil {
				return err
			}
			if err := tx.Create(&Audit{VisitID: id, Actor: fmt.Sprintf("user:%d", user), Action: status}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (v Visits) Exit(id string, user uint) error {
	return v.mutate(id, user, "exited", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status == CancelWaitingExit {
			return v.exitCancelled(tx, visit, user)
		}
		if visit.Status == Weighed {
			if err := tx.Model(visit).Update("status", WaitingExit).Error; err != nil {
				return err
			}
			if err := tx.Create(&Audit{VisitID: id, Actor: fmt.Sprintf("user:%d", user), Action: WaitingExit}).Error; err != nil {
				return err
			}
		}
		if !CanTransition(visit.Status, Exited) {
			return apperror.ErrConflict
		}
		var weighing Weighing
		if err := tx.First(&weighing, "visit_id = ?", id).Error; err != nil {
			return err
		}
		if weighing.LoadedWeight == nil {
			return apperror.ErrConflict
		}
		var n int64
		if err := tx.Model(&Load{}).Where("visit_id = ?", id).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return apperror.ErrInvalid
		}
		var actor identity.User
		if err := tx.First(&actor, user).Error; err != nil {
			return err
		}
		if err := tx.Create(&GateOut{VisitID: id, UserID: user, UserName: actor.Name}).Error; err != nil {
			return err
		}
		return tx.Model(visit).Updates(map[string]any{"status": Exited, "outcome": "completed"}).Error
	})
}
