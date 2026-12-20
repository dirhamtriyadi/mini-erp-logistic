package httpx

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type Handler struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func New(db *gorm.DB) Handler { return Handler{DB: db, Validate: ValidatorEngine()} }
func DB(c *gin.Context, fallback *gorm.DB) *gorm.DB {
	if db, ok := c.Get("request_db"); ok {
		return db.(*gorm.DB).WithContext(c.Request.Context())
	}
	return fallback.WithContext(c.Request.Context())
}
