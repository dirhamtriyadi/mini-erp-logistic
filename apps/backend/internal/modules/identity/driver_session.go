package identity

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"mini-erp/backend/internal/platform/audittrail"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type DriverSession struct {
	ID        string `gorm:"type:uuid;primaryKey"`
	Phone     string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type DriverContactInput struct {
	Phone string `json:"phone" validate:"required,max=32"`
}

var contactPhonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func normalizeContactPhone(phone string) string {
	phone = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(phone))
	if strings.HasPrefix(phone, "0") {
		return "+62" + phone[1:]
	}
	if strings.HasPrefix(phone, "62") {
		return "+" + phone
	}
	return phone
}

// Public contact entry cannot acquire staff privileges even if its configured
// role later gains administrative permissions. Grants within this ceiling remain
// database-managed and are resolved again on every request.
func driverCapability(key string) bool {
	switch key {
	case "visits.create", "visits.read.own", "expeditions.read":
		return true
	}
	return false
}

func driverPrincipal(db *gorm.DB, session DriverSession) (*Principal, error) {
	var defaults AuthDefault
	if err := db.First(&defaults, "method = ?", "driver_contact").Error; err != nil {
		return nil, err
	}
	var role Role
	if err := db.Preload("Permissions").First(&role, defaults.RoleID).Error; err != nil {
		return nil, err
	}
	permissions := []string{}
	allowed := []Permission{}
	for _, p := range role.Permissions {
		if driverCapability(p.Key) {
			permissions = append(permissions, p.Key)
			allowed = append(allowed, p)
		}
	}
	role.Permissions = allowed
	return &Principal{DriverSessionID: session.ID, Name: "Supir", Phone: session.Phone, Roles: []Role{role}, Permissions: permissions}, nil
}

func resolveDriverSession(db *gorm.DB, id string) (*Principal, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, err
	}
	var session DriverSession
	if err := db.First(&session, "id = ? AND revoked_at IS NULL AND expires_at > now()", id).Error; err != nil {
		return nil, err
	}
	return driverPrincipal(db, session)
}

// driverContact godoc
// @Summary Start a driver session using a contact phone, without OTP
// @Description Phone is unverified contact information, not account authentication. Each session owns only its newly registered visits. Staff permissions cannot be acquired through this endpoint.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param body body DriverContactInput true "Driver contact"
// @Success 200 {object} response.Envelope{data=Session}
// @Failure 400,403,422,429,500,503 {object} response.Envelope
// @Router /api/v1/auth/driver/contact [post]
func (a API) driverContact(c *gin.Context) {
	var in DriverContactInput
	if !a.Bind(c, &in) {
		return
	}
	phone := normalizeContactPhone(in.Phone)
	if !contactPhonePattern.MatchString(phone) {
		response.Error(c, 422, "Nomor HP tidak valid", nil)
		return
	}
	session := DriverSession{ID: uuid.NewString(), Phone: phone, ExpiresAt: time.Now().Add(8 * time.Hour)}
	principal, err := driverPrincipal(a.DB, session)
	if err != nil {
		response.Error(c, 503, "Akses registrasi supir belum tersedia", nil)
		return
	}
	if !principal.Can("visits.create") || !principal.Can("expeditions.read") || !principal.Can("visits.read.own") {
		response.Error(c, 403, "Akses registrasi supir dinonaktifkan oleh administrator", nil)
		return
	}
	c.Set("audit_subject", "contact:"+phone)
	if !audittrail.SetDriverActor(c, session.ID) {
		return
	}
	if err = a.DB.Create(&session).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{DriverSessionID: session.ID, RegisteredClaims: jwt.RegisteredClaims{Issuer: "logistics", ExpiresAt: jwt.NewNumericDate(session.ExpiresAt), IssuedAt: jwt.NewNumericDate(time.Now())}}).SignedString(a.Auth.Secret)
	if err != nil {
		response.Error(c, 500, "Gagal membuat sesi supir", nil)
		return
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("session", token, 28800, "/", "", a.Auth.Production, true)
	response.Success(c, 200, Session{Token: token, User: principal})
}
