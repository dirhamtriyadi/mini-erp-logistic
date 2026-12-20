package audit

import (
	"mini-erp/backend/internal/platform/audittrail"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// list godoc
// @Summary Browse system activity history
// @Tags Audit
// @Description Requires audit.read. Includes request attempts/results and transactional before/after changes. Append-only; no edit/delete endpoint.
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page" default(1) minimum(1)
// @Param per_page query int false "Page size" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Sort field" Enums(id,created_at,actor_id,status,resource) default(created_at)
// @Param order query string false "Direction" Enums(asc,desc) default(desc)
// @Param q query string false "Search action, actor name, attempted login subject, resource, request ID"
// @Param scope query string false "Important activity or all stored history (including legacy reads)" Enums(important,all) default(important)
// @Param kind query string false "Event kind" Enums(request_started,request_completed,data_change)
// @Param actor_id query int false "Verified user ID"
// @Param request_id query string false "Correlate a request and its changes"
// @Param resource query string false "Database table"
// @Param resource_id query string false "Resource ID"
// @Param status query int false "HTTP status"
// @Param from query string false "YYYY-MM-DD inclusive, Asia/Jakarta"
// @Param to query string false "YYYY-MM-DD inclusive, Asia/Jakarta"
// @Success 200 {object} response.Envelope{data=[]ActivityLog,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 400,401,403,500,503 {object} response.Envelope
// @Router /api/v1/admin/activity-logs [get]
func list(c *gin.Context, db *gorm.DB) {
	opts, ok := httpx.ParseListQuery(c, httpx.Columns("activity_logs", "id", "created_at", "actor_id", "status", "resource"), "created_at", "desc", "scope", "kind", "actor_id", "request_id", "resource", "resource_id", "status", "from", "to")
	if !ok {
		return
	}
	query := db.Model(&ActivityLog{})
	switch c.DefaultQuery("scope", "important") {
	case "important":
		query = query.Where(audittrail.ImportantHistory)
	case "all":
	default:
		response.Error(c, 400, "Scope tidak valid", nil)
		return
	}
	for _, key := range []string{"kind", "request_id", "resource", "resource_id"} {
		if c.Query(key) != "" {
			if len(c.Query(key)) > 128 {
				response.Error(c, 400, "Filter terlalu panjang", nil)
				return
			}
			if key == "kind" && c.Query(key) != "request_started" && c.Query(key) != "request_completed" && c.Query(key) != "data_change" {
				response.Error(c, 400, "Kind tidak valid", nil)
				return
			}
			query = query.Where(key+" = ?", c.Query(key))
		}
	}
	for _, key := range []string{"actor_id", "status"} {
		if c.Request.URL.Query().Has(key) {
			n, err := strconv.ParseUint(c.Query(key), 10, 63)
			if err != nil || n == 0 || (key == "status" && (n < 100 || n > 599)) {
				response.Error(c, 400, "Filter numerik tidak valid", nil)
				return
			}
			query = query.Where(key+" = ?", n)
		}
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	var from time.Time
	for _, key := range []string{"from", "to"} {
		if c.Request.URL.Query().Has(key) {
			day, err := time.ParseInLocation("2006-01-02", c.Query(key), loc)
			if err != nil {
				response.Error(c, 400, "Tanggal wajib YYYY-MM-DD", nil)
				return
			}
			if key == "from" {
				from = day
				query = query.Where("created_at >= ?", day)
			} else {
				if !from.IsZero() && day.Before(from) {
					response.Error(c, 400, "Rentang tanggal tidak valid", nil)
					return
				}
				query = query.Where("created_at < ?", day.AddDate(0, 0, 1))
			}
		}
	}
	if opts.Q != "" {
		q := httpx.Like(opts.Q)
		query = query.Where("action ILIKE ? OR actor_name ILIKE ? OR resource ILIKE ? OR request_id ILIKE ? OR attempted_subject ILIKE ?", q, q, q, q, q)
	}
	httpx.PageResult[ActivityLog](c, query, opts, clause.Column{Table: "activity_logs", Name: "id"})
}

// detail godoc
// @Summary Show one activity event
// @Tags Audit
// @Security BearerAuth
// @Produce json
// @Param log path int true "Log ID"
// @Success 200 {object} response.Envelope{data=ActivityLog}
// @Failure 400,401,403,404,500 {object} response.Envelope
// @Router /api/v1/admin/activity-logs/{log} [get]
func detail(c *gin.Context, db *gorm.DB) { httpx.One[ActivityLog](c, db, "log") }
