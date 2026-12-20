package httpapi

import (
	"log/slog"
	"mini-erp/backend/internal/platform/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type HealthData struct {
	Status string `json:"status"`
}

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewString()
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// health godoc
// @Summary health
// @Tags System
// @Produce json
// @Description Public endpoint.
// @Success 200 {object} response.Envelope{data=HealthData}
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
// @Router /healthz [get]
func (a API) health(c *gin.Context) {
	db, err := a.DB.DB()
	if err == nil {
		err = db.PingContext(c.Request.Context())
	}
	if err != nil {
		response.Error(c, 503, "Database tidak tersedia", nil)
		return
	}
	response.Success(c, 200, gin.H{"status": "ok"})
}

// Recovery deliberately avoids dumping request headers/body (cookies may contain sessions).
func recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recover() != nil {
				slog.Error("request panic", "request_id", c.GetString("request_id"))
				response.Error(c, 500, "Terjadi kesalahan server", nil)
			}
		}()
		c.Next()
	}
}
