package visits

import (
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/platform/apperror"
	"strconv"
	"strings"
)

// ManageTrash is atomic for selected rows and restore-all. Resource is a closed whitelist.
func (v Visits) ManageTrash(resource, action string, ids []string, all bool, reason string, user uint) (int64, error) {
	if (resource != "vehicles" && resource != "visits") || (action != "restore" && action != "purge") || len(strings.TrimSpace(reason)) < 3 || (all && (len(ids) > 0 || action == "purge")) || (!all && len(ids) == 0) || len(ids) > 100 {
		return 0, apperror.ErrInvalid
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if resource == "vehicles" {
			n, e := strconv.ParseUint(id, 10, 64)
			if e != nil || n == 0 || strconv.FormatUint(n, 10) != id {
				return 0, apperror.ErrInvalid
			}
		} else {
			u, e := uuid.Parse(id)
			if e != nil || u.String() != id {
				return 0, apperror.ErrInvalid
			}
		}
		if seen[id] {
			return 0, apperror.ErrInvalid
		}
		seen[id] = true
	}
	var affected int64
	err := v.DB.Transaction(func(tx *gorm.DB) error {
		// Prevent gate-in/vehicle deletion while restoring a visit. Lock vehicles in
		// consistent order before visits; a concurrent new active visit is still
		// protected by the partial unique index (entire batch rolls back on conflict).
		if resource == "visits" {
			q := tx.Unscoped().Model(&Visit{}).Select("vehicle_id").Where("deleted_at IS NOT NULL")
			if !all {
				q = q.Where("id IN ?", ids)
			}
			var parents []Vehicle
			if err := tx.Unscoped().Where("id IN (?)", q).Order("id").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&parents).Error; err != nil {
				return err
			}
			if action == "restore" {
				for _, p := range parents {
					if p.DeletedAt.Valid {
						return fmt.Errorf("%w: pulihkan kendaraan terlebih dahulu", apperror.ErrConflict)
					}
				}
			}
		}
		q := tx.Table(resource).Where("deleted_at IS NOT NULL")
		if !all {
			q = q.Where("id IN ?", ids)
		}
		var rows []struct{ ID string }
		if err := q.Select("id::text AS id").Order(resource + ".id").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&rows).Error; err != nil {
			return err
		}
		if !all && len(rows) != len(ids) {
			return apperror.ErrConflict
		}
		for _, row := range rows {
			if action == "restore" {
				if err := tx.Table(resource).Where("id=?", row.ID).Updates(map[string]any{"deleted_at": nil, "change_reason": strings.TrimSpace(reason)}).Error; err != nil {
					return err
				}
				if resource == "visits" {
					if err := tx.Create(&Audit{VisitID: row.ID, Actor: fmt.Sprintf("user:%d", user), Action: "restored"}).Error; err != nil {
						return err
					}
				}
			} else {
				if err := tx.Table(resource).Where("id=?", row.ID).Update("change_reason", strings.TrimSpace(reason)).Error; err != nil {
					return err
				}
				if resource == "visits" {
					if err := tx.Create(&Audit{VisitID: row.ID, Actor: fmt.Sprintf("user:%d", user), Action: "purged"}).Error; err != nil {
						return err
					}
					// Audit/revision/return records are immutable evidence and remain retained.
					// The activity trigger captures each deleted operational row's full image.
					for _, table := range []string{"gate_entries", "gate_outs", "weighings", "cancellations", "loads"} {
						if err := tx.Exec("DELETE FROM "+table+" WHERE visit_id=?", row.ID).Error; err != nil {
							return err
						}
					}
				}
				if err := tx.Exec("DELETE FROM "+resource+" WHERE id=? AND deleted_at IS NOT NULL", row.ID).Error; err != nil {
					return err
				}
			}
			affected++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}
