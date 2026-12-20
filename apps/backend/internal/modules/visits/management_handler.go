package visits

import (
	"github.com/gin-gonic/gin"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
)

// updateVehicle godoc
// @Summary Edit vehicle identity without changing QR or historical visits
// @Tags Vehicles
// @Description Requires vehicles.update; reason is mandatory and recorded in audit.
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param vehicle path string true "UUID"
// @Param body body EditInput true "Data and reason"
// @Success 200 {object} response.Envelope
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/vehicles/{vehicle} [patch]
func (a API) updateVehicle(c *gin.Context) {
	var in EditInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.UpdateVehicle(c.Param("vehicle"), in); err != nil {
		httpx.Fail(c, err)
		return
	}
	var row Vehicle
	if err := a.DB.Preload("Expedition").First(&row, "qr_code=?", c.Param("vehicle")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, row)
}

// deleteVehicle godoc
// @Summary Soft delete a vehicle without an active visit
// @Tags Vehicles
// @Description Requires vehicles.delete; reason is mandatory and recorded in audit.
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param vehicle path string true "UUID"
// @Param body body ReasonInput true "Data and reason"
// @Success 200 {object} response.Envelope
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/vehicles/{vehicle} [delete]
func (a API) deleteVehicle(c *gin.Context) {
	var in ReasonInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.DeleteVehicle(c.Param("vehicle"), in.Reason); err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, gin.H{"deleted": true})
}

// updateVisit godoc
// @Summary Correct visit identity snapshot without changing business status
// @Tags Visits
// @Description Requires visits.update; reason is mandatory and recorded in audit.
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID"
// @Param body body EditInput true "Data and reason"
// @Success 200 {object} response.Envelope
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/visits/{id} [patch]
func (a API) updateVisit(c *gin.Context) {
	var in EditInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.UpdateVisit(c.Param("id"), identity.Current(c).UserID, in); err != nil {
		httpx.Fail(c, err)
		return
	}
	row, err := a.Visits.Get(c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, row)
}

// deleteVisit godoc
// @Summary Move an operational visit to trash
// @Tags Visits
// @Description Requires visits.delete; reason is mandatory and recorded in audit.
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID"
// @Param body body ReasonInput true "Data and reason"
// @Success 200 {object} response.Envelope
// @Failure 400,401,403,404,409,422,500 {object} response.Envelope
// @Router /api/v1/visits/{id} [delete]
func (a API) deleteVisit(c *gin.Context) {
	var in ReasonInput
	if !a.Bind(c, &in) {
		return
	}
	if err := a.Visits.DeleteVisit(c.Param("id"), identity.Current(c).UserID, in.Reason); err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, gin.H{"deleted": true})
}
