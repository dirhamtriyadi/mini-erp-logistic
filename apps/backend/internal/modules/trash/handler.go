package trash

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/platform/apperror"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
)

type API struct {
	httpx.Handler
	Resource string
}

// list godoc
// @Summary Daftar sampah
// @Tags Trash
// @Security BearerAuth
// @Description Requires trash.read AND the resource management permission. Vehicles/visits require trash.read and a corresponding delete/restore/purge permission. Only deleted records are returned.
// @Produce json
// @Param resource path string true "Resource" Enums(users,roles,items,expeditions,vehicle_types,vehicles,visits)
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Page size, max 100" default(50)
// @Param q query string false "Nama"
// @Param sort_by query string false "Sort" Enums(id,name,deleted_at)
// @Param order query string false "Order" Enums(asc,desc)
// @Success 200 {object} response.Envelope{data=[]Entry,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 403 {object} response.Envelope
// @Router /api/v1/admin/trash/{resource} [get]
func (a API) list(c *gin.Context) {
	opts, ok := httpx.ParseListQuery(c, httpx.Columns(a.Resource, "id", "name", "deleted_at"), "deleted_at", "desc")
	if !ok {
		return
	}
	q := a.DB.Table(a.Resource).Select("id,name,deleted_at").Where("deleted_at IS NOT NULL")
	if opts.Q != "" {
		q = q.Where("name ILIKE ?", httpx.Like(opts.Q))
	}
	httpx.PageResult[Entry](c, q, opts, clause.Column{Table: a.Resource, Name: "id"})
}

// restore godoc
// @Summary Pulihkan satu, terpilih, atau seluruh data sampah pada jenis yang dipilih
// @Tags Trash
// @Security BearerAuth
// @Description Requires trash.read AND trash.restore AND resource management. For vehicles/visits use string ids and required reason (3-500 characters), with the corresponding resource.restore permission. Use ids (max 100) OR all=true. Atomic operation. Restore all ignores list search and pagination.
// @Accept json
// @Produce json
// @Param resource path string true "Resource" Enums(users,roles,items,expeditions,vehicle_types,vehicles,visits)
// @Param body body SelectionDocumentation true "Selection: numeric IDs for master data; string IDs and required reason for vehicles/visits"
// @Success 200 {object} response.Envelope{data=BatchResult}
// @Failure 403 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Router /api/v1/admin/trash/{resource}/restore [post]
func (a API) restore(c *gin.Context) { a.mutate(c, "restore") }

// purge godoc
// @Summary Hapus permanen satu atau beberapa data sampah
// @Tags Trash
// @Security BearerAuth
// @Description Requires trash.read AND trash.purge AND resource management. For vehicles/visits use string ids and required reason (3-500 characters), with the corresponding resource.purge permission. Explicit ids only (max 100). Operational children are purged but immutable audit/revisions/returns remain. Referenced data cannot be purged. Atomic operation.
// @Accept json
// @Produce json
// @Param resource path string true "Resource" Enums(users,roles,items,expeditions,vehicle_types,vehicles,visits)
// @Param body body SelectionDocumentation true "Selection: numeric IDs for master data; string IDs and required reason for vehicles/visits"
// @Success 200 {object} response.Envelope{data=BatchResult}
// @Failure 403 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Router /api/v1/admin/trash/{resource}/purge [post]
func (a API) purge(c *gin.Context) { a.mutate(c, "purge") }

func (a API) mutate(c *gin.Context, action string) {
	var in BatchInput
	if !a.Bind(c, &in) {
		return
	}
	if (in.All && len(in.IDs) > 0) || (!in.All && len(in.IDs) == 0) || (action == "purge" && in.All) {
		response.Error(c, 422, "Pilih ID data atau gunakan semua khusus pemulihan", nil)
		return
	}
	var affected int64
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		q := tx.Table(a.Resource).Where("deleted_at IS NOT NULL")
		if !in.All {
			q = q.Where("id IN ?", in.IDs)
		}
		var rows []Entry
		if err := q.Select("id,name,deleted_at").Order("id").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&rows).Error; err != nil {
			return err
		}
		if !in.All && len(rows) != len(in.IDs) {
			return apperror.ErrConflict
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		// Do not pass model fields: updates intentionally affect only deletion/session state.
		if action == "restore" {
			values := map[string]any{"deleted_at": nil}
			if a.Resource == "users" {
				values["auth_version"] = gorm.Expr("auth_version + 1")
			}
			// Bound statement size for restore-all; retain one transaction and all locks.
			for start := 0; start < len(ids); start += 1000 {
				end := start + 1000
				if end > len(ids) {
					end = len(ids)
				}
				result := tx.Table(a.Resource).Where("id IN ? AND deleted_at IS NOT NULL", ids[start:end]).Updates(values)
				if result.Error != nil {
					return result.Error
				}
				affected += result.RowsAffected
			}
			return nil
		}
		if a.Resource == "roles" {
			var n int64
			if err := tx.Table("user_roles").Where("role_id IN ?", ids).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%w: role masih dipakai user", apperror.ErrConflict)
			}
		}
		// Table identifiers are exclusively supplied by the closed route whitelist.
		result := tx.Exec("DELETE FROM "+a.Resource+" WHERE deleted_at IS NOT NULL AND id IN ?", ids)
		affected = result.RowsAffected
		return result.Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) || errors.Is(err, apperror.ErrConflict) {
			response.Error(c, 409, "Data masih digunakan atau statusnya sudah berubah. Tidak ada data yang diubah; muat ulang daftar dan periksa pilihan Anda.", nil)
			return
		}
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, BatchResult{Affected: affected})
}
