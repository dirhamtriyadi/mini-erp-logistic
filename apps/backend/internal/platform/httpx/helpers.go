package httpx

import (
	"errors"
	"log"
	"mini-erp/backend/internal/platform/apperror"
	"mini-erp/backend/internal/platform/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NumericID(c *gin.Context, key string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(key), 10, 64)
	if err != nil || v == 0 {
		response.Error(c, 400, "ID tidak valid", nil)
		return 0, false
	}
	return uint(v), true
}

func One[T any](c *gin.Context, db *gorm.DB, param string) {
	id, ok := NumericID(c, param)
	if !ok {
		return
	}
	var row T
	if err := db.First(&row, id).Error; err != nil {
		Fail(c, err)
		return
	}
	response.Success(c, 200, row)
}

func Patch(c *gin.Context, db *gorm.DB, values map[string]any) bool {
	if len(values) == 0 {
		response.Error(c, 422, "Minimal satu field perlu diubah", nil)
		return false
	}
	result := db.Updates(values)
	if result.Error != nil {
		Fail(c, result.Error)
		return false
	}
	if result.RowsAffected == 0 {
		Fail(c, gorm.ErrRecordNotFound)
		return false
	}
	return true
}

func Remove[T any](c *gin.Context, db *gorm.DB, param string) {
	id, ok := NumericID(c, param)
	if !ok {
		return
	}
	var row T
	result := db.Delete(&row, id)
	if result.Error != nil {
		Fail(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		Fail(c, gorm.ErrRecordNotFound)
		return
	}
	c.Status(204)
}

func Fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Error(c, 404, "Data tidak ditemukan", nil)
	case errors.Is(err, apperror.ErrInvalid):
		response.Error(c, 422, "Data tidak valid atau belum lengkap", nil)
	case errors.Is(err, apperror.ErrConflict), errors.Is(err, gorm.ErrDuplicatedKey), errors.Is(err, gorm.ErrForeignKeyViolated):
		response.Error(c, 409, "Transaksi sudah ada atau status tidak sesuai", nil)
	default:
		log.Printf("request failed: %v", err)
		response.Error(c, 500, "Terjadi kesalahan server", nil)
	}
}
