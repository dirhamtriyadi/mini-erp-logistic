package identity

import (
	"errors"
	"mini-erp/backend/internal/platform/response"
	"sort"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Principal struct {
	DriverSessionID string   `json:"driver_session_id,omitempty"`
	UserID          uint     `json:"user_id"`
	Name            string   `json:"name"`
	Phone           string   `json:"phone"`
	Roles           []Role   `json:"roles"`
	Permissions     []string `json:"permissions"`
}

func (p *Principal) Can(key string) bool {
	for _, k := range p.Permissions {
		if k == key {
			return true
		}
	}
	return false
}

func Resolve(db *gorm.DB, id uint) (*Principal, error) {
	var user User
	if err := db.Preload("Roles.Permissions").Preload("Permissions").First(&user, "id = ? AND active = true", id).Error; err != nil {
		return nil, err
	}
	effective := map[string]bool{}
	for _, r := range user.Roles {
		for _, p := range r.Permissions {
			effective[p.Key] = true
		}
	}
	for _, p := range user.Permissions {
		effective[p.Key] = true
	}
	keys := make([]string, 0, len(effective))
	for k := range effective {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if user.Roles == nil {
		user.Roles = []Role{}
	}
	return &Principal{UserID: user.ID, Name: user.Name, Phone: user.Phone, Roles: user.Roles, Permissions: keys}, nil
}

// RequireAny denies by default. Role names never decide access.
func RequireAny(keys ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, key := range keys {
			if Current(c).Can(key) {
				c.Next()
				return
			}
		}
		response.Error(c, 403, "Anda tidak memiliki permission untuk aksi ini", nil)
	}
}

func Current(c *gin.Context) *Principal { return c.MustGet("principal").(*Principal) }

// OTPUser creates a real user account and applies the database-configured initial role only once.
func (a Auth) OTPUser(phone string) (User, error) {
	var user User
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		// Serialize onboarding of the same phone; existing users never regain revoked access.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", phone).Error; err != nil {
			return err
		}
		err := tx.Unscoped().Where("phone = ?", phone).First(&user).Error
		if err == nil {
			if !user.Active || user.DeletedAt.Valid {
				return errors.New("akun tidak aktif")
			}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var defaults AuthDefault
		if err = tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&defaults, "method = ?", "otp").Error; err != nil {
			return err
		}
		user = User{Name: phone, Username: "otp:" + phone, Phone: phone, Active: true, AuthVersion: 1}
		if err = tx.Create(&user).Error; err != nil {
			return err
		}
		return tx.Create(&UserRole{UserID: user.ID, RoleID: defaults.RoleID}).Error
	})
	return user, err
}
