package catalog

import (
	"gorm.io/gorm"
	"math"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

// items godoc
// @Summary items
// @Tags Items
// @Produce json
// @Description Required permission: items.read or items.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,code,name,unit,active,unit_weight_kg) default(name)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Param active query bool false "Filter by active state"
// @Success 200 {object} response.Envelope{data=[]Item,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/items [get]
func (a API) items(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("items", "id", "code", "name", "unit", "active", "unit_weight_kg"), "name", "asc", "active")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&Item{})
	q, ok = httpx.BoolFilter(c, q, "items.active")
	if !ok {
		return
	}
	if o.Q != "" {
		q = q.Where("items.name ILIKE ? OR items.code ILIKE ?", httpx.Like(o.Q), httpx.Like(o.Q))
	}
	httpx.PageResult[Item](c, q, o, clause.Column{Table: "items", Name: "id"})
}

// expeditions godoc
// @Summary expeditions
// @Tags Expeditions
// @Produce json
// @Description Required permission: expeditions.read or expeditions.manage
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param per_page query int false "Records per page" default(50) minimum(1) maximum(100)
// @Param sort_by query string false "Allowed sort field; ID is the stable tie-breaker" Enums(id,name,phone) default(name)
// @Param order query string false "Sort direction" Enums(asc,desc) default(asc)
// @Param q query string false "Literal case-insensitive search; max 100 bytes"
// @Success 200 {object} response.Envelope{data=[]Expedition,meta=httpx.Pagination,links=httpx.PageLinks}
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
// @Router /api/v1/expeditions [get]
func (a API) expeditions(c *gin.Context) {
	o, ok := httpx.ParseListQuery(c, httpx.Columns("expeditions", "id", "name", "phone"), "name", "asc")
	if !ok {
		return
	}
	q := a.DB.WithContext(c.Request.Context()).Model(&Expedition{})
	if o.Q != "" {
		q = q.Where("name ILIKE ? OR phone ILIKE ?", httpx.Like(o.Q), httpx.Like(o.Q))
	}
	httpx.PageResult[Expedition](c, q, o, clause.Column{Table: "expeditions", Name: "id"})
}

// item godoc
// @Summary item
// @Tags Items
// @Produce json
// @Description Required permission: items.read or items.manage
// @Security BearerAuth
// @Param item path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=Item}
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
// @Router /api/v1/items/{item} [get]
func (a API) item(c *gin.Context) { httpx.One[Item](c, a.DB, "item") }

// expedition godoc
// @Summary expedition
// @Tags Expeditions
// @Produce json
// @Description Required permission: expeditions.read or expeditions.manage
// @Security BearerAuth
// @Param expedition path int true "Resource ID"
// @Success 200 {object} response.Envelope{data=Expedition}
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
// @Router /api/v1/expeditions/{expedition} [get]
func (a API) expedition(c *gin.Context) { httpx.One[Expedition](c, a.DB, "expedition") }

// updateItem godoc
// @Summary updateItem
// @Tags Items
// @Produce json
// @Description Required permission: items.manage
// @Security BearerAuth
// @Param item path int true "Resource ID"
// @Accept json
// @Param body body UpdateItemInput true "Request body"
// @Success 200 {object} response.Envelope{data=Item}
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
// @Router /api/v1/admin/items/{item} [patch]
func (a API) updateItem(c *gin.Context) {
	id, ok := httpx.NumericID(c, "item")
	if !ok {
		return
	}
	var in UpdateItemInput
	if !a.Bind(c, &in) {
		return
	}
	if !validUnitWeight(c, in.UnitWeightKG) {
		return
	}
	values := map[string]any{}
	if in.UnitWeightKG != nil {
		values["unit_weight_kg"] = *in.UnitWeightKG
	} else if in.Unit != nil {
		values["unit_weight_kg"] = gorm.Expr("CASE WHEN unit = ? THEN unit_weight_kg ELSE NULL END", *in.Unit)
	}
	if in.Code != nil {
		values["code"] = *in.Code
	}
	if in.Name != nil {
		values["name"] = *in.Name
	}
	if in.Unit != nil {
		values["unit"] = *in.Unit
	}
	if in.Active != nil {
		values["active"] = *in.Active
	}
	if !httpx.Patch(c, a.DB.Model(&Item{}).Where("id = ?", id), values) {
		return
	}
	a.item(c)
}

// updateExpedition godoc
// @Summary updateExpedition
// @Tags Expeditions
// @Produce json
// @Description Required permission: expeditions.manage
// @Security BearerAuth
// @Param expedition path int true "Resource ID"
// @Accept json
// @Param body body UpdateExpeditionInput true "Request body"
// @Success 200 {object} response.Envelope{data=Expedition}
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
// @Router /api/v1/admin/expeditions/{expedition} [patch]
func (a API) updateExpedition(c *gin.Context) {
	id, ok := httpx.NumericID(c, "expedition")
	if !ok {
		return
	}
	var in UpdateExpeditionInput
	if !a.Bind(c, &in) {
		return
	}
	values := map[string]any{}
	if in.Name != nil {
		values["name"] = *in.Name
	}
	if in.Address != nil {
		values["address"] = *in.Address
	}
	if in.Phone != nil {
		values["phone"] = *in.Phone
	}
	if !httpx.Patch(c, a.DB.Model(&Expedition{}).Where("id = ?", id), values) {
		return
	}
	a.expedition(c)
}

// deleteItem godoc
// @Summary deleteItem
// @Tags Items
// @Produce json
// @Description Required permission: items.manage
// @Security BearerAuth
// @Param item path int true "Resource ID"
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
// @Router /api/v1/admin/items/{item} [delete]
func (a API) deleteItem(c *gin.Context) { httpx.Remove[Item](c, a.DB, "item") }

// deleteExpedition godoc
// @Summary deleteExpedition
// @Tags Expeditions
// @Produce json
// @Description Required permission: expeditions.manage
// @Security BearerAuth
// @Param expedition path int true "Resource ID"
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
// @Router /api/v1/admin/expeditions/{expedition} [delete]
func (a API) deleteExpedition(c *gin.Context) { httpx.Remove[Expedition](c, a.DB, "expedition") }

// createItem godoc
// @Summary createItem
// @Tags Items
// @Produce json
// @Description Required permission: items.manage
// @Security BearerAuth
// @Accept json
// @Param body body CreateItemInput true "Request body"
// @Success 201 {object} response.Envelope{data=Item}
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
// @Router /api/v1/admin/items [post]
func (a API) createItem(c *gin.Context) {
	var in CreateItemInput
	if !a.Bind(c, &in) {
		return
	}
	if !validUnitWeight(c, in.UnitWeightKG) {
		return
	}
	row := Item{Code: in.Code, Name: in.Name, Unit: in.Unit, Active: true, UnitWeightKG: in.UnitWeightKG}
	if err := a.DB.Create(&row).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/items/"+strconv.FormatUint(uint64(row.ID), 10), row)
}

// createExpedition godoc
// @Summary createExpedition
// @Tags Expeditions
// @Produce json
// @Description Required permission: expeditions.manage
// @Security BearerAuth
// @Accept json
// @Param body body CreateExpeditionInput true "Request body"
// @Success 201 {object} response.Envelope{data=Expedition}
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
// @Router /api/v1/admin/expeditions [post]
func (a API) createExpedition(c *gin.Context) {
	var in CreateExpeditionInput
	if !a.Bind(c, &in) {
		return
	}
	row := Expedition{Name: in.Name, Address: in.Address, Phone: in.Phone}
	if err := a.DB.Create(&row).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Created(c, "/api/v1/expeditions/"+strconv.FormatUint(uint64(row.ID), 10), row)
}

func validUnitWeight(c *gin.Context, value *float64) bool {
	if value != nil && (math.IsNaN(*value) || math.IsInf(*value, 0) || *value <= 0 || *value >= 1e11 || math.Abs(*value*1000-math.Round(*value*1000)) > 0.0001) {
		response.Error(c, 422, "Berat per satuan harus positif dalam kg, maksimal 3 desimal", nil)
		return false
	}
	return true
}
