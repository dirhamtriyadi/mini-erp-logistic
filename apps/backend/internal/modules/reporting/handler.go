package reporting

import (
	"database/sql"
	"gorm.io/gorm"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"time"

	"github.com/gin-gonic/gin"
)

// dashboard godoc
// @Summary Dashboard operasional
// @Description Status distribution uses today's registrations; expedition net weight (kg) uses today's weighings. All dates use Asia/Jakarta.
// @Tags Reports
// @Produce json
// @Description Required permission: dashboard.read
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=DashboardData}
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
// @Router /api/v1/admin/dashboard [get]
func (a API) dashboard(c *gin.Context) {
	data, err := dashboardSnapshot(a.DB.WithContext(c.Request.Context()))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, data)
}

// report godoc
// @Summary report
// @Tags Reports
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Description Required permission: reports.export Inclusive registration dates in Asia/Jakarta, maximum 31 days and 10000 visits.
// @Security BearerAuth
// @Param from query string true "YYYY-MM-DD in Asia/Jakarta"
// @Param to query string true "YYYY-MM-DD in Asia/Jakarta"
// @Success 200 {file} file "Excel workbook"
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
// @Router /api/v1/admin/report.xlsx [get]
func (a API) report(c *gin.Context) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	from, err := time.ParseInLocation("2006-01-02", c.Query("from"), loc)
	if err != nil {
		response.Error(c, 400, "from wajib YYYY-MM-DD", nil)
		return
	}
	to, err := time.ParseInLocation("2006-01-02", c.Query("to"), loc)
	if err != nil || to.Before(from) || to.Sub(from) >= 31*24*time.Hour {
		response.Error(c, 400, "Rentang tanggal maksimal 31 hari", nil)
		return
	}
	rows := []visits.Visit{}
	revisions := []ReportRevision{}
	events := []visits.Audit{}
	// Use one snapshot so quantities, revision rows and gate events cannot disagree
	// when staff continue working while the export is being generated.
	err = a.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Vehicle", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Expedition", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Loads.Item", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Weighing").Preload("GateOut").Preload("GateEntry").Preload("Cancellation.Returns").Where("created_at >= ? AND created_at < ?", from, to.AddDate(0, 0, 1)).Order("created_at,id").Limit(10001).Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) > 10000 || len(rows) == 0 {
			return nil
		}
		ids := make([]string, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		if err := tx.Table("load_revisions AS r").Select("r.*, l.visit_id, i.name AS item_name, l.unit, u.name AS user_name").Joins("JOIN loads l ON l.id=r.load_id").Joins("JOIN items i ON i.id=l.item_id").Joins("JOIN users u ON u.id=r.user_id").Where("l.visit_id IN ?", ids).Order("r.created_at,r.id").Scan(&revisions).Error; err != nil {
			return err
		}
		return tx.Where("visit_id IN ?", ids).Order("created_at,id").Find(&events).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if len(rows) > 10000 {
		response.Error(c, 422, "Perkecil rentang laporan", nil)
		return
	}
	content, err := buildWorkbook(rows, revisions, events, loc)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="mini-erp.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", content)
}
