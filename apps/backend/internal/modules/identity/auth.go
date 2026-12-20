package identity

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"mini-erp/backend/internal/platform/audittrail"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrOTPCooldown = errors.New("otp cooldown")

var ErrOTPDelivery = errors.New("otp delivery failed")

type Session struct {
	Token string     `json:"token"`
	User  *Principal `json:"user"`
}

type Claims struct {
	DriverSessionID string `json:"driver_session_id,omitempty"`
	UserID          uint   `json:"user_id"`
	AuthVersion     uint   `json:"auth_version"`
	jwt.RegisteredClaims
}

type OTPSender interface {
	Ready() bool
	SendOTP(context.Context, string, string) error
}

type Auth struct {
	Sender     OTPSender
	DB         *gorm.DB
	Secret     []byte
	Production bool
}

func (a Auth) Issue(user User) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: user.ID, AuthVersion: user.AuthVersion, RegisteredClaims: jwt.RegisteredClaims{Issuer: "logistics", ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)), IssuedAt: jwt.NewNumericDate(time.Now())}}).SignedString(a.Secret)
}

func (a Auth) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		db := httpx.DB(c, a.DB)
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			token, _ = c.Cookie("session")
		}
		claims := new(Claims)
		_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) { return a.Secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("logistics"), jwt.WithExpirationRequired())
		if err != nil || (claims.UserID == 0 && claims.DriverSessionID == "") {
			response.Error(c, 401, "Silakan login kembali", nil)
			return
		}
		if claims.DriverSessionID != "" {
			if claims.UserID != 0 {
				response.Error(c, 401, "Sesi tidak berlaku", nil)
				return
			}
			principal, err := resolveDriverSession(db, claims.DriverSessionID)
			if err != nil {
				response.Error(c, 401, "Sesi supir berakhir. Isi nomor kontak kembali.", nil)
				return
			}
			c.Set("principal", principal)
			if !audittrail.SetDriverActor(c, principal.DriverSessionID) {
				return
			}
			c.Next()
			return
		}
		var user User
		if err = db.First(&user, "id = ? AND active = true", claims.UserID).Error; err != nil || user.AuthVersion != claims.AuthVersion {
			response.Error(c, 401, "Sesi tidak berlaku", nil)
			return
		}
		principal, err := Resolve(db, user.ID)
		if err != nil {
			response.Error(c, 500, "Gagal memuat akses pengguna", nil)
			return
		}
		c.Set("principal", principal)
		if !audittrail.SetActor(c, user.ID, user.Name) {
			return
		}
		c.Next()
	}
}

func (a Auth) Respond(c *gin.Context, user User) {
	if !audittrail.SetActor(c, user.ID, user.Name) {
		return
	}
	principal, err := Resolve(a.DB, user.ID)
	if err != nil {
		response.Error(c, 500, "Terjadi kesalahan server", nil)
		return
	}
	token, err := a.Issue(user)
	if err != nil {
		response.Error(c, 500, "Terjadi kesalahan server", nil)
		return
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("session", token, 28800, "/", "", a.Production, true)
	response.Success(c, 200, Session{Token: token, User: principal})
}

type challenge struct {
	Phone     string
	CodeHash  string
	ExpiresAt time.Time
	SentAt    time.Time
	Attempts  int
}

func (a Auth) RequestOTP(phone string) (string, error) {
	if (a.Sender != nil && !a.Sender.Ready()) || (a.Production && a.Sender == nil) {
		return "", ErrOTPDelivery
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmtCode(n.Int64())
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	result := a.DB.Exec(`INSERT INTO otp_challenges(phone,code_hash,expires_at,sent_at,attempts) VALUES (?, ?, now()+interval '5 minutes',now(),0) ON CONFLICT(phone) DO UPDATE SET code_hash=excluded.code_hash,expires_at=excluded.expires_at,sent_at=excluded.sent_at,attempts=0 WHERE otp_challenges.sent_at < now()-interval '60 seconds'`, phone, string(hash))
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		return "", ErrOTPCooldown
	}
	if a.Sender != nil {
		if err = a.Sender.SendOTP(a.DB.Statement.Context, phone, code); err != nil {
			// Do not leave a failed/uncertain delivery challenge valid. Match the hash
			// so cleanup cannot erase a newer challenge for the same phone.
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			a.DB.WithContext(cleanup).Exec("DELETE FROM otp_challenges WHERE phone = ? AND code_hash = ?", phone, string(hash))
			return "", ErrOTPDelivery
		}
		return "", nil
	}

	return code, nil
}

func fmtCode(n int64) string {
	out := make([]byte, 6)
	for i := 5; i >= 0; i-- {
		out[i] = byte('0' + n%10)
		n /= 10
	}
	return string(out)
}

func (a Auth) VerifyOTP(phone, code string) bool {
	valid := false
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		var row challenge
		if err := tx.Raw("SELECT * FROM otp_challenges WHERE phone = ? FOR UPDATE", phone).Scan(&row).Error; err != nil {
			return err
		}
		if row.Phone == "" || row.Attempts >= 5 || time.Now().After(row.ExpiresAt) {
			return nil
		}
		if bcrypt.CompareHashAndPassword([]byte(row.CodeHash), []byte(code)) != nil {
			return tx.Exec("UPDATE otp_challenges SET attempts = attempts + 1 WHERE phone = ?", phone).Error
		}
		valid = true
		return tx.Exec("DELETE FROM otp_challenges WHERE phone = ?", phone).Error
	})
	return err == nil && valid
}

// OptionalActor attributes logout when the presented session is still valid.
// Invalid/expired sessions can still clear their browser cookie.
func (a Auth) OptionalActor(c *gin.Context) bool {
	token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	if token == "" {
		token, _ = c.Cookie("session")
	}
	claims := new(Claims)
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) { return a.Secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("logistics"), jwt.WithExpirationRequired())
	if err != nil {
		return true
	}
	if claims.DriverSessionID != "" && claims.UserID == 0 {
		if !audittrail.SetDriverActor(c, claims.DriverSessionID) {
			return false
		}
		if err := a.DB.Model(&DriverSession{}).Where("id = ? AND revoked_at IS NULL", claims.DriverSessionID).Update("revoked_at", time.Now()).Error; err != nil {
			response.Error(c, 500, "Gagal mengakhiri sesi supir", nil)
			return false
		}
		return true
	}
	if claims.UserID == 0 {
		return true
	}
	var user User
	if a.DB.First(&user, "id = ? AND active = true", claims.UserID).Error != nil || user.AuthVersion != claims.AuthVersion {
		return true
	}
	return audittrail.SetActor(c, user.ID, user.Name)
}
