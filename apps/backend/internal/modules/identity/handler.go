package identity

import (
	"errors"
	"fmt"
	"mini-erp/backend/internal/platform/apperror"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (a API) writeRole(c *gin.Context, id uint) {
	var in RoleInput
	if !a.Bind(c, &in) {
		return
	}
	if len(strings.TrimSpace(in.Name)) < 2 {
		httpx.Fail(c, apperror.ErrInvalid)
		return
	}
	row := Role{ID: id, Name: strings.TrimSpace(in.Name)}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		_, permissions, err := ResolveIDs(tx, nil, in.PermissionIDs)
		if err != nil {
			return err
		}
		if id == 0 {
			if err = tx.Create(&row).Error; err != nil {
				return err
			}
		} else {
			var current Role
			if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, id).Error; err != nil {
				return err
			}
			if err = tx.Model(&current).Update("name", row.Name).Error; err != nil {
				return err
			}
		}
		return tx.Model(&row).Association("Permissions").Replace(&permissions)
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err = a.DB.Preload("Permissions").First(&row, row.ID).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	status := 200
	if id == 0 {
		status = 201
	}
	if status == 201 {
		response.Created(c, "/api/v1/admin/roles/"+strconv.FormatUint(uint64(row.ID), 10), row)
	} else {
		response.Success(c, 200, row)
	}
}

// createRole godoc
// @Summary createRole
// @Tags Roles
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Accept json
// @Param body body RoleInput true "Request body"
// @Success 201 {object} response.Envelope{data=Role}
// @Header 201 {string} Location "Relative URL of the created resource"
// @Header 201 {string} Location "URI of the created resource"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/roles [post]
func (a API) createRole(c *gin.Context) { a.writeRole(c, 0) }

// updateRole godoc
// @Summary updateRole
// @Tags Roles
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param role path int true "Resource ID"
// @Accept json
// @Param body body RoleInput true "Request body"
// @Success 200 {object} response.Envelope{data=Role}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/roles/{role} [put]
func (a API) updateRole(c *gin.Context) {
	id, ok := httpx.NumericID(c, "role")
	if ok {
		a.writeRole(c, id)
	}
}

// deleteRole godoc
// @Summary deleteRole
// @Tags Roles
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param role path int true "Resource ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/roles/{role} [delete]
func (a API) deleteRole(c *gin.Context) {
	id, ok := httpx.NumericID(c, "role")
	if !ok {
		return
	}
	result := a.DB.Transaction(func(tx *gorm.DB) error {
		var role Role
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&role, id).Error; err != nil {
			return err
		}
		var defaults int64
		if err := tx.Model(&AuthDefault{}).Where("role_id = ?", id).Count(&defaults).Error; err != nil {
			return err
		}
		if defaults > 0 {
			return apperror.ErrConflict
		}
		return tx.Delete(&role).Error
	})
	if result != nil {
		httpx.Fail(c, result)
		return
	}
	c.Status(204)
}

// createUser godoc
// @Summary createUser
// @Tags Users
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Accept json
// @Param body body CreateUserInput true "Request body"
// @Success 201 {object} response.Envelope{data=User}
// @Header 201 {string} Location "Relative URL of the created resource"
// @Header 201 {string} Location "URI of the created resource"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users [post]
func (a API) createUser(c *gin.Context) {
	var in CreateUserInput
	if !a.Bind(c, &in) {
		return
	}
	if len(in.Password) > 72 || strings.TrimSpace(in.Name) == "" || !regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`).MatchString(in.Username) {
		httpx.Fail(c, apperror.ErrInvalid)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	row := User{Name: strings.TrimSpace(in.Name), Username: in.Username, PasswordHash: string(hash), Active: true, AuthVersion: 1}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return ReplaceUserAccess(tx, row.ID, in.RoleIDs, in.PermissionIDs)
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err = a.DB.Preload("Roles.Permissions").Preload("Permissions").First(&row, row.ID).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/admin/users/"+strconv.FormatUint(uint64(row.ID), 10), row)
}

// updateUserAccess godoc
// @Summary updateUserAccess
// @Tags Users
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param user path int true "Resource ID"
// @Accept json
// @Param body body UserAccessInput true "Request body"
// @Success 200 {object} response.Envelope{data=User}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users/{user}/access [put]
func (a API) updateUserAccess(c *gin.Context) {
	id, ok := httpx.NumericID(c, "user")
	if !ok {
		return
	}
	var in UserAccessInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.DB.Transaction(func(tx *gorm.DB) error { return ReplaceUserAccess(tx, id, in.RoleIDs, in.PermissionIDs) }); err != nil {
		httpx.Fail(c, err)
		return
	}
	a.user(c)
}

// updateUser godoc
// @Summary updateUser
// @Tags Users
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param user path int true "Resource ID"
// @Accept json
// @Param body body UpdateUserInput true "Request body"
// @Success 200 {object} response.Envelope{data=User}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users/{user} [patch]
func (a API) updateUser(c *gin.Context) {
	id, ok := httpx.NumericID(c, "user")
	if !ok {
		return
	}
	var in UpdateUserInput
	if !a.Bind(c, &in) {
		return
	}
	values := map[string]any{}
	if in.Name != nil {
		values["name"] = *in.Name
	}
	if in.Active != nil {
		values["active"] = *in.Active
	}
	if len(values) == 0 {
		response.Error(c, 422, "Minimal satu field perlu diubah", nil)
		return
	}
	values["auth_version"] = gorm.Expr("auth_version + 1")
	if !httpx.Patch(c, a.DB.Model(&User{}).Where("id = ?", id), values) {
		return
	}
	a.user(c)
}

// changePassword godoc
// @Summary changePassword
// @Tags Authentication
// @Produce json
// @Description Required permission: authenticated
// @Security BearerAuth
// @Accept json
// @Param body body ChangePasswordInput true "Request body"
// @Success 204 "No Content"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/me/password [post]
func (a API) changePassword(c *gin.Context) {
	var in ChangePasswordInput
	if !a.Bind(c, &in) {
		return
	}
	if len(in.New) > 72 {
		response.Error(c, 422, "Password maksimal 72 byte", map[string][]string{"new_password": {"Maksimal 72 byte"}})
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, Current(c).UserID).Error; err != nil {
			return err
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Current)) != nil {
			return fmt.Errorf("%w: password lama salah", apperror.ErrInvalid)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		return tx.Model(&user).Updates(map[string]any{"password_hash": string(hash), "auth_version": gorm.Expr("auth_version + 1")}).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.SetCookie("session", "", -1, "/", "", a.Auth.Production, true)
	c.Status(204)
}

// permissions godoc
// @Summary permissions
// @Tags Permissions
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,key,name) default(key)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Success 200 {object} response.Envelope{data=[]Permission,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/permissions [get]
func (a API) permissions(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("permissions", "id", "key", "name"), "key", "asc")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&Permission{})
	if o.Q != "" {
		q = q.Where("key ILIKE ? OR name ILIKE ?", httpx.Like(o.Q), httpx.Like(o.Q))
	}
	httpx.PageResult[Permission](c, q, o, clause.Column{Table: "permissions", Name: "id"})
}

// roles godoc
// @Summary roles
// @Tags Roles
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,name) default(name)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Success 200 {object} response.Envelope{data=[]Role,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/roles [get]
func (a API) roles(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("roles", "id", "name"), "name", "asc")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&Role{}).Preload("Permissions")
	if o.Q != "" {
		q = q.Where("name ILIKE ?", httpx.Like(o.Q))
	}
	httpx.PageResult[Role](c, q, o, clause.Column{Table: "roles", Name: "id"})
}

// users godoc
// @Summary users
// @Tags Users
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,name,username,active) default(id)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Param active query bool false "Filter by active state"
// @Success 200 {object} response.Envelope{data=[]User,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users [get]
func (a API) users(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("users", "id", "name", "username", "active"), "id", "asc", "active")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&User{}).Preload("Roles.Permissions").Preload("Permissions")
	q, ok = httpx.BoolFilter(c, q, "users.active")
	if !ok {
		return
	}
	if o.Q != "" {
		q = q.Where("username ILIKE ? OR name ILIKE ?", httpx.Like(o.Q), httpx.Like(o.Q))
	}
	httpx.PageResult[User](c, q, o, clause.Column{Table: "users", Name: "id"})
}

// permission godoc
// @Summary permission
// @Tags Permissions
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param permission path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=Permission}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/permissions/{permission} [get]
func (a API) permission(c *gin.Context) { httpx.One[Permission](c, a.DB, "permission") }

// role godoc
// @Summary role
// @Tags Roles
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param role path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=Role}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/roles/{role} [get]
func (a API) role(c *gin.Context) { httpx.One[Role](c, a.DB.Preload("Permissions"), "role") }

// user godoc
// @Summary user
// @Tags Users
// @Produce json
// @Description Required permission: access.manage
// @Security BearerAuth
// @Param user path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=User}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users/{user} [get]
func (a API) user(c *gin.Context) {
	httpx.One[User](c, a.DB.Preload("Roles.Permissions").Preload("Permissions"), "user")
}

// A soft delete preserves historical references; GORM excludes deleted accounts from auth and lists.
// deleteUser godoc
// @Summary deleteUser
// @Tags Users
// @Produce json
// @Description Required permission: access.manage Soft-delete; historical references are preserved.
// @Security BearerAuth
// @Param user path int true "Resource ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/users/{user} [delete]
func (a API) deleteUser(c *gin.Context) {
	id, ok := httpx.NumericID(c, "user")
	if !ok {
		return
	}
	if id == Current(c).UserID {
		response.Error(c, 409, "Tidak dapat menghapus akun sendiri", nil)
		return
	}
	httpx.Remove[User](c, a.DB, "user")
}

// login godoc
// @Summary login
// @Tags Authentication
// @Produce json
// @Description Public endpoint.
// @Accept json
// @Param body body LoginInput true "Request body"
// @Success 200 {object} response.Envelope{data=Session}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/auth/login [post]
func (a API) login(c *gin.Context) {
	var in LoginInput
	if !a.Bind(c, &in) {
		return
	}
	c.Set("audit_subject", "username:"+in.Username)
	var u User
	if a.DB.First(&u, "username = ? AND active = true", in.Username).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		response.Error(c, 401, "Username atau password salah", nil)
		return
	}
	a.Auth.Respond(c, u)
}

// requestOTP godoc
// @Summary requestOTP
// @Tags Authentication
// @Produce json
// @Description Public endpoint.
// @Accept json
// @Param body body OTPRequestInput true "Request body"
// @Success 200 {object} response.Envelope{data=OTPResult}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/auth/otp/request [post]
func (a API) requestOTP(c *gin.Context) {
	var in OTPRequestInput
	if !a.Bind(c, &in) {
		return
	}
	c.Set("audit_subject", "phone:"+in.Phone)
	code, err := a.Auth.RequestOTP(in.Phone)
	if err != nil {
		if errors.Is(err, ErrOTPCooldown) {
			c.Header("Retry-After", "60")
			response.Error(c, 429, "Tunggu 60 detik sebelum meminta OTP lagi", nil)
		} else if errors.Is(err, ErrOTPDelivery) {
			response.Error(c, 503, "Layanan pengiriman OTP tidak tersedia", nil)
		} else {
			httpx.Fail(c, err)
		}
		return
	}
	out := gin.H{"message": "OTP dikirim"}
	if !a.Auth.Production && a.Auth.Sender == nil && code != "" {
		out["dev_code"] = code
	}
	response.Success(c, 200, out)
}

// verifyOTP godoc
// @Summary verifyOTP
// @Tags Authentication
// @Produce json
// @Description Public endpoint.
// @Accept json
// @Param body body OTPVerifyInput true "Request body"
// @Success 200 {object} response.Envelope{data=Session}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/auth/otp/verify [post]
func (a API) verifyOTP(c *gin.Context) {
	var in OTPVerifyInput
	if !a.Bind(c, &in) {
		return
	}
	c.Set("audit_subject", "phone:"+in.Phone)
	if !a.Auth.VerifyOTP(in.Phone, in.Code) {
		response.Error(c, 401, "OTP salah atau kedaluwarsa", nil)
		return
	}
	user, err := a.Auth.OTPUser(in.Phone)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	a.Auth.Respond(c, user)
}

// me godoc
// @Summary me
// @Tags Authentication
// @Produce json
// @Description Required permission: authenticated
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=Principal}
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/me [get]
func (a API) me(c *gin.Context) { response.Success(c, 200, Current(c)) }

// logout godoc
// @Summary logout
// @Tags Authentication
// @Produce json
// @Description Public endpoint.
// @Success 204 "No Content"
// @Failure 400 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 404 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 413 {object} response.Envelope
// @Failure 415 {object} response.Envelope
// @Failure 422 {object} response.Envelope
// @Failure 429 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/auth/logout [post]
func (a API) logout(c *gin.Context) {
	if !a.Auth.OptionalActor(c) {
		return
	}
	c.SetCookie("session", "", -1, "/", "", a.Auth.Production, true)
	c.Status(204)
}
