package identity

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/platform/apperror"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"strings"
)

type ResetPasswordInput struct {
	Password string `json:"new_password" validate:"required,min=8,max=72"`
}

// resetPassword godoc
// @Summary Reset password user dan akhiri semua sesi lama
// @Tags Users
// @Security BearerAuth
// @Description Requires access.manage AND users.reset_password. OTP-only accounts cannot be reset. Password is never returned or audited.
// @Accept json
// @Produce json
// @Param user path int true "User ID"
// @Param body body ResetPasswordInput true "Password baru"
// @Success 204 "No Content"
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Router /api/v1/admin/users/{user}/reset-password [post]
func (a API) resetPassword(c *gin.Context) {
	id, ok := httpx.NumericID(c, "user")
	if !ok {
		return
	}
	var in ResetPasswordInput
	if !a.Bind(c, &in) {
		return
	}
	if len(in.Password) > 72 {
		response.Error(c, 422, "Password maksimal 72 byte", nil)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
			return err
		}
		if strings.HasPrefix(user.Username, "otp:") || user.PasswordHash == "" {
			return apperror.ErrConflict
		}
		return tx.Model(&user).Updates(map[string]any{"password_hash": string(hash), "auth_version": gorm.Expr("auth_version + 1")}).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(204)
}
