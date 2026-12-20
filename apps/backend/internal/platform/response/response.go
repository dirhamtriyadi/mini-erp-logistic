package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorInfo struct {
	Code    string              `json:"code" example:"VALIDATION_ERROR"`
	Details map[string][]string `json:"details,omitempty"`
}
type Envelope struct {
	Success   bool       `json:"success"`
	Message   string     `json:"message"`
	Data      any        `json:"data,omitempty"`
	Meta      any        `json:"meta,omitempty"`
	Links     any        `json:"links,omitempty"`
	Error     *ErrorInfo `json:"error,omitempty"`
	RequestID string     `json:"request_id"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Success: true, Message: http.StatusText(status), Data: data, RequestID: c.GetString("request_id")})
}
func Created(c *gin.Context, location string, data any) {
	c.Header("Location", location)
	Success(c, 201, data)
}
func List(c *gin.Context, data, meta, links any) {
	c.JSON(200, Envelope{Success: true, Message: "OK", Data: data, Meta: meta, Links: links, RequestID: c.GetString("request_id")})
}
func Code(status int) string {
	switch status {
	case 400:
		return "BAD_REQUEST"
	case 401:
		return "UNAUTHENTICATED"
	case 403:
		return "FORBIDDEN"
	case 404:
		return "NOT_FOUND"
	case 405:
		return "METHOD_NOT_ALLOWED"
	case 409:
		return "CONFLICT"
	case 410:
		return "GONE"
	case 413:
		return "PAYLOAD_TOO_LARGE"
	case 415:
		return "UNSUPPORTED_MEDIA_TYPE"
	case 422:
		return "VALIDATION_ERROR"
	case 429:
		return "RATE_LIMITED"
	case 503:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_ERROR"
	}
}
func Error(c *gin.Context, status int, message string, details map[string][]string) {
	c.Abort()
	c.JSON(status, Envelope{Success: false, Message: message, Error: &ErrorInfo{Code: Code(status), Details: details}, RequestID: c.GetString("request_id")})
}
