package catalog

import (
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

// vehicleTypes godoc
// @Summary vehicleTypes
// @Tags VehicleTypes
// @Produce json
// @Description Required permission: vehicle_types.read or vehicle_types.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,name,active) default(name)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Param active query bool false "Filter by active state"
// @Success 200 {object} response.Envelope{data=[]VehicleType,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/vehicle-types [get]
func (a API) vehicleTypes(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("vehicle_types", "id", "name", "active"), "name", "asc", "active")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&VehicleType{})
	q, ok = httpx.BoolFilter(c, q, "vehicle_types.active")
	if !ok {
		return
	}
	if o.Q != "" {
		q = q.Where("vehicle_types.name ILIKE ?", httpx.Like(o.Q))
	}
	httpx.PageResult[VehicleType](c, q, o, clause.Column{Table: "vehicle_types", Name: "id"})
}

// vehicleType godoc
// @Summary vehicleType
// @Tags VehicleTypes
// @Produce json
// @Description Required permission: vehicle_types.read or vehicle_types.manage
// @Security BearerAuth
// @Param vehicle_type path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=VehicleType}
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
// @Router /api/v1/vehicle-types/{vehicle_type} [get]
func (a API) vehicleType(c *gin.Context) { httpx.One[VehicleType](c, a.DB, "vehicle_type") }

// createVehicleType godoc
// @Summary createVehicleType
// @Tags VehicleTypes
// @Produce json
// @Description Required permission: vehicle_types.manage
// @Security BearerAuth
// @Accept json
// @Param body body CreateVehicleTypeInput true "Request body"
// @Success 201 {object} response.Envelope{data=VehicleType}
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
// @Router /api/v1/admin/vehicle-types [post]
func (a API) createVehicleType(c *gin.Context) {
	var in CreateVehicleTypeInput
	if !a.Bind(c, &in) {
		return
	}
	row := VehicleType{Name: in.Name, Active: true}
	if err := a.DB.Create(&row).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/vehicle-types/"+strconv.FormatUint(uint64(row.ID), 10), row)
}

// updateVehicleType godoc
// @Summary updateVehicleType
// @Tags VehicleTypes
// @Produce json
// @Description Required permission: vehicle_types.manage
// @Security BearerAuth
// @Param vehicle_type path int true "Resource ID"
// @Accept json
// @Param body body UpdateVehicleTypeInput true "Request body"
// @Success 200 {object} response.Envelope{data=VehicleType}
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
// @Router /api/v1/admin/vehicle-types/{vehicle_type} [patch]
func (a API) updateVehicleType(c *gin.Context) {
	id, ok := httpx.NumericID(c, "vehicle_type")
	if !ok {
		return
	}
	var in UpdateVehicleTypeInput
	if !a.Bind(c, &in) {
		return
	}
	values := map[string]any{}
	if in.Name != nil {
		values["name"] = *in.Name
	}
	if in.Active != nil {
		values["active"] = *in.Active
	}
	if !httpx.Patch(c, a.DB.Model(&VehicleType{}).Where("id = ?", id), values) {
		return
	}
	a.vehicleType(c)
}

// deleteVehicleType godoc
// @Summary deleteVehicleType
// @Tags VehicleTypes
// @Produce json
// @Description Required permission: vehicle_types.manage
// @Security BearerAuth
// @Param vehicle_type path int true "Resource ID"
// @Success 204 "No Content"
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
// @Router /api/v1/admin/vehicle-types/{vehicle_type} [delete]
func (a API) deleteVehicleType(c *gin.Context) {
	httpx.Remove[VehicleType](c, a.DB, "vehicle_type")
}
