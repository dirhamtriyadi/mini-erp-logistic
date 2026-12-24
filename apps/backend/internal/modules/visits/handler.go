package visits

import (
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// list godoc
// @Summary list
// @Tags Visits
// @Produce json
// @Description Required permission: visits.read or visits.read.own Own-read access is restricted to the driver session; verified legacy accounts can only read their historical phone-owned visits.
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,queue_number,driver_name,status,created_at,plate) default(created_at)
// @Param order query string false "Sort direction" Enums(asc,desc) default(desc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Param status query string false "Visit status" Enums(registered,queued,loading,loaded,weighed,waiting_exit,cancel_requested,cancelled_waiting_exit,exited)
// @Param from query string false "YYYY-MM-DD in Asia/Jakarta"
// @Param to query string false "YYYY-MM-DD in Asia/Jakarta"
// @Success 200 {object} response.Envelope{data=[]Visit,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/visits [get]
func (a API) list(c *gin.Context) {
	cols := httpx.Columns("visits", "id", "queue_number", "driver_name", "status", "created_at")
	cols["plate"] = clause.Column{Table: "visits", Name: "plate_at_entry"}
	o, ok := httpx.ParseListQuery(c, cols, "created_at", "desc", "status", "from", "to")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&Visit{}).Joins("JOIN vehicles ON vehicles.id = visits.vehicle_id").Preload("Vehicle", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("Expedition", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Preload("VehicleType", func(db *gorm.DB) *gorm.DB { return db.Unscoped() })
	if !identity.Current(c).Can("visits.read") {
		if identity.Current(c).DriverSessionID != "" {
			q = q.Where("visits.driver_session_id = ?", identity.Current(c).DriverSessionID)
		} else if identity.Current(c).Phone == "" {
			q = q.Where("false")
		} else {
			q = q.Where("visits.driver_session_id IS NULL AND visits.phone = ?", identity.Current(c).Phone)
		}
	}
	if o.Q != "" {
		search := httpx.Like(o.Q)
		plate := httpx.Like(plateSearch(o.Q))
		q = q.Where("visits.plate_at_entry ILIKE ? OR visits.driver_name ILIKE ? OR visits.queue_number ILIKE ?", plate, search, search)
	}
	if o.Query.Has("status") {
		status := o.Query.Get("status")
		valid := false
		for _, s := range []string{Registered, Queued, Loading, Loaded, Weighed, WaitingExit, CancelRequested, CancelWaitingExit, Exited} {
			if status == s {
				valid = true
			}
		}
		if !valid {
			response.Error(c, 400, "Status tidak valid", map[string][]string{"status": {"Status tidak dikenal"}})
			return
		}
		q = q.Where("visits.status = ?", status)
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	dates := map[string]time.Time{}
	for _, key := range []string{"from", "to"} {
		if o.Query.Has(key) {
			day, err := time.ParseInLocation("2006-01-02", o.Query.Get(key), loc)
			if err != nil {
				response.Error(c, 400, "Tanggal tidak valid", map[string][]string{key: {"Gunakan YYYY-MM-DD"}})
				return
			}
			dates[key] = day
		}
	}
	if from, exists := dates["from"]; exists {
		q = q.Where("visits.created_at >= ?", from)
		if to, ok := dates["to"]; ok && to.Before(from) {
			response.Error(c, 400, "Tanggal to harus setelah atau sama dengan from", nil)
			return
		}
	}
	if to, exists := dates["to"]; exists {
		q = q.Where("visits.created_at < ?", to.AddDate(0, 0, 1))
	}
	httpx.PageResult[Visit](c, q, o, clause.Column{Table: "visits", Name: "id"})
}

func (a API) parentVisit(c *gin.Context) bool {
	var row Visit
	if err := a.DB.Select("id").First(&row, "id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// audit godoc
// @Summary audit
// @Tags Audit
// @Produce json
// @Description Required permission: audit.read
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,action,created_at) default(id)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Success 200 {object} response.Envelope{data=[]Audit,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/visits/{id}/audit [get]
func (a API) audit(c *gin.Context) {
	if !a.parentVisit(c) {
		return
	}
	o, ok := httpx.ParseListQuery(c, httpx.Columns("audits", "id", "action", "created_at"), "id", "asc")
	if !ok {
		return
	}
	q := a.DB.Model(&Audit{}).Where("visit_id = ?", c.Param("id"))
	if o.Q != "" {
		q = q.Where("action ILIKE ?", httpx.Like(o.Q))
	}
	httpx.PageResult[Audit](c, q, o, clause.Column{Table: "audits", Name: "id"})
}

// revisions godoc
// @Summary revisions
// @Tags Audit
// @Produce json
// @Description Required permission: audit.read
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,created_at,old_qty,new_qty) default(id)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Success 200 {object} response.Envelope{data=[]LoadRevision,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/visits/{id}/revisions [get]
func (a API) revisions(c *gin.Context) {
	if !a.parentVisit(c) {
		return
	}
	o, ok := httpx.ParseListQuery(c, httpx.Columns("load_revisions", "id", "created_at", "old_qty", "new_qty"), "id", "asc")
	if !ok {
		return
	}
	q := a.DB.Model(&LoadRevision{}).Joins("JOIN loads ON loads.id = load_revisions.load_id").Where("loads.visit_id = ?", c.Param("id"))
	if o.Q != "" {
		q = q.Where("load_revisions.reason ILIKE ?", httpx.Like(o.Q))
	}
	httpx.PageResult[LoadRevision](c, q, o, clause.Column{Table: "load_revisions", Name: "id"})
}

func (a API) readableVisit(c *gin.Context) bool {
	var v Visit
	if err := a.DB.First(&v, "id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, err)
		return false
	}
	p := identity.Current(c)
	if !ownsVisit(p, v) {
		response.Error(c, 404, "Data tidak ditemukan", nil)
		return false
	}
	return true
}

// load godoc
// @Summary load
// @Tags Loading
// @Produce json
// @Description Required permission: visits.read or visits.read.own Own-read access is restricted to the driver session; verified legacy accounts can only read their historical phone-owned visits.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Param load path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=Load}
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
// @Router /api/v1/visits/{id}/loads/{load} [get]
func (a API) load(c *gin.Context) {
	if !a.readableVisit(c) {
		return
	}
	httpx.One[Load](c, a.DB.Preload("Item", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).Where("visit_id = ?", c.Param("id")), "load")
}

// weighing godoc
// @Summary weighing
// @Tags Weighing
// @Produce json
// @Description Required permission: visits.read or visits.read.own Own-read access is restricted to the driver session; verified legacy accounts can only read their historical phone-owned visits.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Success 200 {object} response.Envelope{data=Weighing}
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
// @Router /api/v1/visits/{id}/weighing [get]
func (a API) weighing(c *gin.Context) {
	if !a.readableVisit(c) {
		return
	}
	var row Weighing
	if err := a.DB.First(&row, "visit_id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, row)
}

func validID() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := uuid.Parse(c.Param("id")); err != nil {
			response.Error(c, 400, "QR/ID tidak valid", nil)
			return
		}
		c.Next()
	}
}

// register godoc
// @Summary register
// @Tags Visits
// @Produce json
// @Description Deprecated. Returns 410; register a permanent vehicle and ask the guard to confirm entry.
// @Security BearerAuth
// @Accept json
// @Param body body Register true "Request body"
// @Failure 410 {object} response.Envelope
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
// @Router /api/v1/visits [post]
func (a API) register(c *gin.Context) {
	response.Error(c, 410, "Transaksi dibuat oleh satpam saat konfirmasi masuk. Daftarkan identitas kendaraan melalui /vehicles.", nil)
}

// detail godoc
// @Summary detail
// @Tags Visits
// @Produce json
// @Description Required permission: visits.read or visits.read.own Own-read access is restricted to the driver session; verified legacy accounts can only read their historical phone-owned visits.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id} [get]
func (a API) detail(c *gin.Context) {
	v, err := a.Visits.Get(c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !ownsVisit(identity.Current(c), v) {
		response.Error(c, 404, "Data tidak ditemukan", nil)
		return
	}
	response.Success(c, 200, v)
}

func (a API) mutation(c *gin.Context, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	v, e := a.Visits.Get(c.Param("id"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	response.Success(c, 200, v)
}

// addLoad godoc
// @Summary addLoad
// @Tags Loading
// @Produce json
// @Description Required permission: loads.add
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Accept json
// @Param body body AddLoadInput true "Request body"
// @Success 201 {object} response.Envelope{data=Load}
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
// @Router /api/v1/visits/{id}/loads [post]
func (a API) addLoad(c *gin.Context) {
	var in AddLoadInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.AddLoad(c.Param("id"), identity.Current(c).UserID, in.ItemID, in.Qty); err != nil {
		httpx.Fail(c, err)
		return
	}
	var row Load
	if err := a.DB.Preload("Item", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).First(&row, "visit_id = ? AND item_id = ?", c.Param("id"), in.ItemID).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/visits/"+c.Param("id")+"/loads/"+strconv.FormatUint(uint64(row.ID), 10), row)
}

// revise godoc
// @Summary revise
// @Tags Loading
// @Produce json
// @Description Required permission: loads.revise
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Param load path int true "Resource ID"
// @Accept json
// @Param body body ReviseLoadInput true "Request body"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id}/loads/{load} [patch]
func (a API) revise(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("load"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, 400, "Permintaan tidak valid", nil)
		return
	}
	var in ReviseLoadInput
	if !a.Bind(c, &in) {
		return
	}
	a.mutation(c, a.Visits.Revise(c.Param("id"), identity.Current(c).UserID, uint(id), in.Qty, in.Reason))
}

// weigh godoc
// @Summary weigh
// @Tags Weighing
// @Produce json
// @Description Required permission: weighings.create. Status must be loaded. empty_weight is optional; a value different from the recorded empty weight returns 409. net_weight is null without an empty weight.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Accept json
// @Param body body WeighInput true "Request body"
// @Success 201 {object} response.Envelope{data=Weighing}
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
// @Router /api/v1/visits/{id}/weigh [post]
func (a API) weigh(c *gin.Context) {
	var in WeighInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.Weigh(c.Param("id"), identity.Current(c).UserID, in.Empty, in.Loaded); err != nil {
		httpx.Fail(c, err)
		return
	}
	var row Weighing
	if err := a.DB.First(&row, "visit_id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/visits/"+c.Param("id")+"/weighing", row)
}

// weighEmpty godoc
// @Summary weighEmpty
// @Tags Weighing
// @Produce json
// @Description Required permission: weighings.create. Optional first weighing while queued or loading; 409 if already recorded.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Accept json
// @Param body body FirstWeighInput true "Request body"
// @Success 201 {object} response.Envelope{data=Weighing}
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
// @Router /api/v1/visits/{id}/weigh-empty [post]
func (a API) weighEmpty(c *gin.Context) {
	var in FirstWeighInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.WeighEmpty(c.Param("id"), identity.Current(c).UserID, in.Empty); err != nil {
		httpx.Fail(c, err)
		return
	}
	var row Weighing
	if err := a.DB.First(&row, "visit_id = ?", c.Param("id")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/visits/"+c.Param("id")+"/weighing", row)
}

// setVehicleType godoc
// @Summary setVehicleType
// @Tags Loading
// @Produce json
// @Description Required permission: loads.add. Status must be loading. Inactive or unknown vehicle types return 404.
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Accept json
// @Param body body VehicleTypeInput true "Request body"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id}/vehicle-type [put]
func (a API) setVehicleType(c *gin.Context) {
	var in VehicleTypeInput
	if !a.Bind(c, &in) {
		return
	}
	a.mutation(c, a.Visits.SetVehicleType(c.Param("id"), identity.Current(c).UserID, in.VehicleTypeID))
}

// start godoc
// @Summary start
// @Tags Visits
// @Produce json
// @Description Required permission: loads.start
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id}/start [post]
func (a API) start(c *gin.Context) {
	a.mutation(c, a.Visits.Transition(c.Param("id"), identity.Current(c).UserID, Loading))
}

// complete godoc
// @Summary complete
// @Tags Visits
// @Produce json
// @Description Required permission: loads.complete. Needs at least one load and a chosen vehicle type (422 otherwise).
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id}/complete [post]
func (a API) complete(c *gin.Context) {
	a.mutation(c, a.Visits.Transition(c.Param("id"), identity.Current(c).UserID, Loaded))
}

// exit godoc
// @Summary exit
// @Tags Visits
// @Produce json
// @Description Required permission: gate_out.create
// @Security BearerAuth
// @Param id path string true "Resource ID"
// @Success 200 {object} response.Envelope{data=Visit}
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
// @Router /api/v1/visits/{id}/exit [post]
func (a API) exit(c *gin.Context) {
	a.mutation(c, a.Visits.Exit(c.Param("id"), identity.Current(c).UserID))
}

func ownsVisit(p *identity.Principal, v Visit) bool {
	if p.Can("visits.read") {
		return true
	}
	if p.DriverSessionID != "" {
		return v.DriverSessionID != nil && *v.DriverSessionID == p.DriverSessionID
	}
	return v.DriverSessionID == nil && p.Phone != "" && p.Phone == v.Phone
}
