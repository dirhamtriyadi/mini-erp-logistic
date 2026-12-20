package whatsapp

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/response"
	"time"
)

type API struct{ Service *Service }

func RegisterRoutes(group *gin.RouterGroup, service *Service) {
	a := API{Service: service}
	group.GET("/admin/whatsapp", identity.RequireAny("whatsapp.manage"), a.status)
	group.POST("/admin/whatsapp/connect", identity.RequireAny("whatsapp.manage"), a.connect)
	group.POST("/admin/whatsapp/logout", identity.RequireAny("whatsapp.manage"), a.logout)
}

// status godoc
// @Summary Status koneksi dan QR pairing WhatsApp
// @Description Required permission: whatsapp.manage. QR is sensitive and expires; never cache or log the response.
// @Tags WhatsApp
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Envelope{data=Status}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/whatsapp [get]
func (a API) status(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if a.Service == nil {
		response.Success(c, 200, Status{Provider: "console", State: "disabled", Message: "OTP simulasi aktif. Pilih OTP_PROVIDER=whatsmeow dan restart backend untuk mengirim WhatsApp."})
		return
	}
	response.Success(c, 200, a.Service.Status())
}

// connect godoc
// @Summary Hubungkan atau mulai pairing WhatsApp
// @Description Required permission: whatsapp.manage. Poll GET /admin/whatsapp for the QR and connection result. This does not send any messages.
// @Tags WhatsApp
// @Security BearerAuth
// @Produce json
// @Success 202 {object} response.Envelope{data=Status}
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/whatsapp/connect [post]
func (a API) connect(c *gin.Context) {
	if a.Service == nil {
		response.Error(c, 503, "Provider Whatsmeow tidak aktif", nil)
		return
	}
	if err := a.Service.Connect(); err != nil {
		fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, 202, a.Service.Status())
}

// logout godoc
// @Summary Lepas sesi WhatsApp pengirim atau batalkan pairing
// @Description Required permission: whatsapp.manage. Requires a connected device to unlink an existing paired session; failed unlink preserves the session.
// @Tags WhatsApp
// @Security BearerAuth
// @Success 204 "No Content"
// @Failure 401 {object} response.Envelope
// @Failure 403 {object} response.Envelope
// @Failure 409 {object} response.Envelope
// @Failure 503 {object} response.Envelope
// @Router /api/v1/admin/whatsapp/logout [post]
func (a API) logout(c *gin.Context) {
	if a.Service == nil {
		response.Error(c, 503, "Provider Whatsmeow tidak aktif", nil)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	if err := a.Service.Logout(ctx); err != nil {
		fail(c, err)
		return
	}
	c.Status(204)
}
func fail(c *gin.Context, err error) {
	if errors.Is(err, ErrBusy) {
		response.Error(c, 409, "Koneksi sedang diproses; tunggu lalu coba kembali", nil)
		return
	}
	response.Error(c, 503, "WhatsApp tidak terhubung atau operasi gagal. Periksa status dan hubungkan kembali.", nil)
}
