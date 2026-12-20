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
	Reason string `json:"reason" validate:"required,min=3,max=500"`
}
type ReturnInput struct {
	LoadID uint    `json:"load_id" validate:"required"`
	Qty    float64 `json:"qty" validate:"required,gt=0"`
}
type EmptyInput struct {
	Note           string        `json:"note" validate:"required,min=3,max=500"`
	EmptyConfirmed bool          `json:"empty_confirmed" validate:"eq=true"`
	Returns        []ReturnInput `json:"returns" validate:"max=1000,dive"`
}
type ApproveInput struct {
	Note          string `json:"note" validate:"required,min=3,max=500"`
	WaiveWeighing bool   `json:"waive_weighing"`
}
type EmptyWeighInput struct {
	Weight float64 `json:"weight" validate:"required,gt=0"`
}

func staffName(tx *gorm.DB, id uint) (string, error) {
	var u identity.User
	err := tx.First(&u, id).Error
	return u.Name, err
}
func (v Visits) RequestCancellation(id string, user uint, in CancelInput) error {
	return v.mutate(id, user, "cancellation_requested", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status == Exited || visit.Status == CancelRequested || visit.Status == CancelWaitingExit {
			return apperror.ErrConflict
		}
		if strings.TrimSpace(in.Reason) == "" {
			return apperror.ErrInvalid
		}
		name, err := staffName(tx, user)
		if err != nil {
			return err
		}
		if err = tx.Create(&Cancellation{VisitID: id, Reason: strings.TrimSpace(in.Reason), FromStatus: visit.Status, RequestedBy: user, RequesterName: name}).Error; err != nil {
			return err
		}
		return tx.Model(visit).Update("status", CancelRequested).Error
	})
}
func (v Visits) ConfirmEmpty(id string, user uint, in EmptyInput) error {
	return v.mutate(id, user, "cancellation_empty_confirmed", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != CancelRequested {
			return apperror.ErrConflict
		}
		if !in.EmptyConfirmed || strings.TrimSpace(in.Note) == "" {
			return apperror.ErrInvalid
		}
		var cancellation Cancellation
		if err := tx.First(&cancellation, "visit_id = ?", id).Error; err != nil {
			return err
		}
		if cancellation.EmptyConfirmedAt != nil {
			return apperror.ErrConflict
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
			if err := tx.Create(&LoadReturn{CancellationID: cancellation.ID, LoadID: load.ID, Qty: load.Qty, UserID: user}).Error; err != nil {
				return err
			}
		}
		name, err := staffName(tx, user)
		if err != nil {
			return err
		}
		return tx.Model(&cancellation).Updates(map[string]any{"empty_confirmed_by": user, "empty_confirmer_name": name, "empty_confirmed_at": time.Now(), "empty_note": strings.TrimSpace(in.Note)}).Error
	})
}
func (v Visits) ApproveCancellation(id string, user uint, in ApproveInput) error {
	return v.mutate(id, user, "cancellation_approved", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != CancelRequested {
			return apperror.ErrConflict
		}
		if strings.TrimSpace(in.Note) == "" {
			return apperror.ErrInvalid
		}
		if in.WaiveWeighing && CancellationRequiresWeighing() {
			return fmt.Errorf("%w: kebijakan server mewajibkan timbang kendaraan batal", apperror.ErrInvalid)
		}
		var cancellation Cancellation
		if err := tx.First(&cancellation, "visit_id = ?", id).Error; err != nil {
			return err
		}
		if cancellation.EmptyConfirmedAt == nil || cancellation.ApprovedAt != nil {
			return apperror.ErrConflict
		}
		name, err := staffName(tx, user)
		if err != nil {
			return err
		}
		if err = tx.Model(&cancellation).Updates(map[string]any{"approved_by": user, "approver_name": name, "approved_at": time.Now(), "approval_note": strings.TrimSpace(in.Note), "waive_weighing": in.WaiveWeighing}).Error; err != nil {
			return err
		}
		return tx.Model(visit).Update("status", CancelWaitingExit).Error
	})
}
func (v Visits) WeighCancelled(id string, user uint, weight float64) error {
	if !validNumber(weight) {
		return apperror.ErrInvalid
	}
	return v.mutate(id, user, "cancellation_empty_weighed", func(tx *gorm.DB, visit *Visit) error {
		if visit.Status != CancelRequested && visit.Status != CancelWaitingExit {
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
	if cancellation.ApprovedAt == nil || cancellation.EmptyConfirmedAt == nil {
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
