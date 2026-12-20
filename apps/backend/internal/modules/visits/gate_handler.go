package visits

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
)

// vehicleList godoc
// @Summary List permanent vehicle identities
// @Tags Vehicles
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Page size" default(50)
// @Param q query string false "Plate or driver search"
// @Param sort_by query string false "Sort field" Enums(id,plate,created_at)
// @Param order query string false "Sort order" Enums(asc,desc)
// @Success 200 {object} response.Envelope{data=[]Vehicle,meta=httpx.Pagination,links=httpx.PageLinks}
// @Failure 400,401,403,500 {object} response.Envelope
// @Router /api/v1/vehicles [get]
func (a API) vehicleList(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("vehicles", "id", "plate", "created_at"), "created_at", "desc")
	if !ok {
		return
	}
	q := a.DB.Model(&Vehicle{}).Preload("Expedition", func(db *gorm.DB) *gorm.DB { return db.Unscoped() })
	p := identity.Current(c)
	if !p.Can("vehicles.read") && !p.Can("vehicles.manage") && !p.Can("gate_in.create") {
		if p.DriverSessionID == "" {
			q = q.Where("false")
		} else {
			q = q.Where("driver_session_id = ?", p.DriverSessionID)
		}
	}
	if o.Q != "" {
		s := httpx.Like(o.Q)
		q = q.Where("plate ILIKE ? OR driver_name ILIKE ?", httpx.Like(plateSearch(o.Q)), s)
	}
	httpx.PageResult[Vehicle](c, q, o, clause.Column{Table: "vehicles", Name: "id"})
}

// createVehicle godoc
// @Summary Register permanent vehicle identity and QR (does not create a visit)
// @Tags Vehicles
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body VehicleInput true "Vehicle and driver; guest phone comes from session"
// @Success 201 {object} response.Envelope{data=Vehicle}
// @Failure 400,401,403,409,422,500 {object} response.Envelope
// @Router /api/v1/vehicles [post]
func (a API) createVehicle(c *gin.Context) {
	var in VehicleInput
	if !a.Bind(c, &in) {
		return
	}
	vehicle, err := a.Visits.RegisterVehicle(in, identity.Current(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/vehicles/"+vehicle.QRCode, vehicle)
}

// vehicleLookup godoc
// @Summary Resolve permanent QR to vehicle and active visit without changing data
// @Tags Vehicles
// @Security BearerAuth
// @Produce json
// @Param vehicle path string true "Permanent vehicle QR UUID"
// @Success 200 {object} response.Envelope{data=VehicleLookup}
// @Failure 400,401,403,404,500 {object} response.Envelope
// @Router /api/v1/vehicles/{vehicle} [get]
func (a API) vehicleLookup(c *gin.Context) {
	result, err := a.Visits.LookupVehicle(c.Param("vehicle"), identity.Current(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, result)
}

// gateEntry godoc
// @Summary Guard confirms entry; create a visit or return the currently active visit
// @Description Requires gate_in.create. Supply previous_visit_id from the latest vehicle lookup to prevent stale retries after a visit closes. Driver and expedition details are snapshotted.
// @Tags Gate
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param vehicle path string true "Permanent vehicle QR UUID"
// @Param body body EntryInput true "Confirmed identity and previous visit"
// @Success 201 {object} response.Envelope{data=Visit}
// @Success 200 {object} response.Envelope{data=Visit}
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/vehicles/{vehicle}/entry [post]
func (a API) gateEntry(c *gin.Context) {
	var in EntryInput
	if !a.Bind(c, &in) {
		return
	}
	visit, created, err := a.Visits.Enter(c.Param("vehicle"), in, identity.Current(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if created {
		response.Created(c, "/api/v1/visits/"+visit.ID, visit)
	} else {
		response.Success(c, 200, visit)
	}
}

// requestCancellation godoc
// @Summary Cancel loading immediately by guard decision, without approval
// @Description Requires visits.cancel.request. Confirm physical empty vehicle and return all recorded loads in one transaction. Optional weighing waiver requires visits.cancel.waive_weighing and server policy.
// @Tags Cancellation
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Visit ID"
// @Param body body CancelInput true "Reason, physical empty confirmation, full load returns, optional weighing waiver"
// @Success 200 {object} response.Envelope{data=Visit}
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/visits/{id}/cancellation [post]
func (a API) requestCancellation(c *gin.Context) {
	var in CancelInput
	if !a.Bind(c, &in) {
		return
	}
	if in.WaiveWeighing && !identity.Current(c).Can("visits.cancel.waive_weighing") {
		response.Error(c, 403, "Tidak memiliki izin pengecualian timbang", nil)
		return
	}
	a.mutation(c, a.Visits.Cancel(c.Param("id"), identity.Current(c).UserID, in))
}

// confirmEmpty godoc
// @Summary Retired separate empty-confirmation step
// @Description Use POST cancellation with empty_confirmed and full returns. This endpoint no longer mutates data.
// @Tags Cancellation
// @Security BearerAuth
// @Produce json
// @Param id path string true "Visit ID"
// @Failure 401,403,410 {object} response.Envelope
// @Router /api/v1/visits/{id}/cancellation/confirm-empty [post]
func (a API) confirmEmpty(c *gin.Context) {
	response.Error(c, 410, "Pemeriksaan kosong dicatat langsung saat Batalkan muat. Perbarui aplikasi.", nil)
}

// approveCancellation godoc
// @Summary Retired approval endpoint; cancellations no longer require approval
// @Tags Cancellation
// @Security BearerAuth
// @Produce json
// @Param id path string true "Visit ID"
// @Failure 401,403,410 {object} response.Envelope
// @Router /api/v1/visits/{id}/cancellation/approve [post]
func (a API) approveCancellation(c *gin.Context) {
	response.Error(c, 410, "Pembatalan oleh satpam langsung berlaku tanpa persetujuan. Perbarui aplikasi.", nil)
}

// weighCancelled godoc
// @Summary Record empty weight for a cancelled visit
// @Tags Cancellation
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Visit ID"
// @Param body body EmptyWeighInput true "Measured empty vehicle weight in kg"
// @Success 200 {object} response.Envelope{data=Visit}
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/visits/{id}/cancellation/weigh [post]
func (a API) weighCancelled(c *gin.Context) {
	var in EmptyWeighInput
	if !a.Bind(c, &in) {
		return
	}
	a.mutation(c, a.Visits.WeighCancelled(c.Param("id"), identity.Current(c).UserID, in.Weight))
}
