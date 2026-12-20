package visits

import (
	"fmt"
	"gorm.io/gorm"
	"math"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/apperror"
	"strings"
	"time"
)

type CancelInput struct {
	Reason         string        `json:"reason" validate:"required,min=3,max=500"`
	EmptyConfirmed bool          `json:"empty_confirmed" validate:"eq=true"`
	Returns        []ReturnInput `json:"returns" validate:"max=1000,dive"`
	WaiveWeighing  bool          `json:"waive_weighing"`
}
type ReturnInput struct {
	LoadID uint    `json:"load_id" validate:"required"`
	Qty    float64 `json:"qty" validate:"required,gt=0"`
}
type EmptyWeighInput struct {
	Weight float64 `json:"weight" validate:"required,gt=0"`
}

func staffName(tx *gorm.DB, id uint) (string, error) {
	var u identity.User
	err := tx.First(&u, id).Error
	return u.Name, err
}

// Cancel records the guard's final decision and all load returns atomically.
// cancel_requested is accepted only to finish a pending record from older versions.
func (v Visits) Cancel(id string, user uint, in CancelInput) error {
	return v.mutate(id, user, "cancelled", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status == Exited || visit.Status == CancelWaitingExit {
			return apperror.ErrConflict
		}
		reason := strings.TrimSpace(in.Reason)
		if len(reason) < 3 || !in.EmptyConfirmed {
			return apperror.ErrInvalid
		}
		if in.WaiveWeighing && CancellationRequiresWeighing() {
			return fmt.Errorf("%w: kebijakan server mewajibkan timbang kendaraan batal", apperror.ErrInvalid)
		}
		var loads []Load
		if err := tx.Where("visit_id = ?", id).Find(&loads).Error; err != nil {
			return err
		}
		if len(loads) != len(in.Returns) {
			return fmt.Errorf("%w: seluruh muatan harus dibongkar/dikembalikan", apperror.ErrInvalid)
		}
		quantities := map[uint]float64{}
		for _, row := range in.Returns {
			if _, exists := quantities[row.LoadID]; exists || !validNumber(row.Qty) {
				return apperror.ErrInvalid
			}
			quantities[row.LoadID] = row.Qty
		}
		for _, load := range loads {
			if math.Abs(quantities[load.ID]-load.Qty) > 0.0001 {
				return fmt.Errorf("%w: jumlah pengembalian harus sama dengan seluruh muatan tercatat", apperror.ErrInvalid)
			}
		}
		name, err := staffName(tx, user)
		if err != nil {
			return err
		}
		now := time.Now()
		cancellation := Cancellation{VisitID: id, Reason: reason, FromStatus: visit.Status, RequestedBy: user, RequesterName: name}
		if visit.Status == CancelRequested {
			if err = tx.First(&cancellation, "visit_id = ?", id).Error; err != nil {
				return err
			}
			if cancellation.CancelledAt != nil {
				return apperror.ErrConflict
			}
		}
		recordReturns := cancellation.EmptyConfirmedAt == nil
		if recordReturns {
			cancellation.EmptyConfirmedBy = &user
			cancellation.EmptyConfirmerName = name
			cancellation.EmptyConfirmedAt = &now
			cancellation.EmptyNote = reason
		}
		cancellation.Reason = reason
		cancellation.CancelledBy = &user
		cancellation.CancellerName = name
		cancellation.CancelledAt = &now
		cancellation.WaiveWeighing = in.WaiveWeighing
		if cancellation.ID == 0 {
			err = tx.Omit("Returns").Create(&cancellation).Error
		} else {
			err = tx.Model(&cancellation).Updates(map[string]any{"reason": reason, "cancelled_by": user, "canceller_name": name, "cancelled_at": now, "waive_weighing": in.WaiveWeighing, "empty_confirmed_by": cancellation.EmptyConfirmedBy, "empty_confirmer_name": cancellation.EmptyConfirmerName, "empty_confirmed_at": cancellation.EmptyConfirmedAt, "empty_note": cancellation.EmptyNote}).Error
		}
		if err != nil {
			return err
		}
		if recordReturns {
			for _, load := range loads {
				if err = tx.Create(&LoadReturn{CancellationID: cancellation.ID, LoadID: load.ID, Qty: load.Qty, UserID: user}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Model(visit).Update("status", CancelWaitingExit).Error
	})
}
func (v Visits) WeighCancelled(id string, user uint, weight float64) error {
	if !validNumber(weight) {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "cancellation_empty_weighed", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != CancelWaitingExit {
			return apperror.ErrConflict
		}
		var cancellation Cancellation
		if err := tx.First(&cancellation, "visit_id = ?", id).Error; err != nil {
			return err
		}
		if cancellation.EmptyConfirmedAt == nil || cancellation.WeighedAt != nil {
			return apperror.ErrConflict
		}
		name, err := staffName(tx, user)
		if err != nil {
			return err
		}
		return tx.Model(&cancellation).Updates(map[string]any{"empty_weight": weight, "weighed_by": user, "weigher_name": name, "weighed_at": time.Now()}).Error
	})
}
func (v Visits) exitCancelled(tx *gorm.DB, visit *Visit, user uint) error {
	var cancellation Cancellation
	if err := tx.First(&cancellation, "visit_id = ?", visit.ID).Error; err != nil {
		return err
	}
	if cancellation.CancelledAt == nil || cancellation.EmptyConfirmedAt == nil {
		return apperror.ErrConflict
	}
	if cancellation.WeighedAt == nil && (!cancellation.WaiveWeighing || CancellationRequiresWeighing()) {
		return fmt.Errorf("%w: kendaraan batal belum ditimbang kosong", apperror.ErrConflict)
	}
	name, err := staffName(tx, user)
	if err != nil {
		return err
	}
	if err = tx.Create(&GateOut{VisitID: visit.ID, UserID: user, UserName: name, Mode: "cancelled"}).Error; err != nil {
		return err
	}
	return tx.Model(visit).Updates(map[string]any{"status": Exited, "outcome": "cancelled"}).Error
}
