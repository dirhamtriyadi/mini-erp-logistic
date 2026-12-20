package trash

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"mini-erp/backend/internal/modules/identity"
	"mini-erp/backend/internal/modules/visits"
	"mini-erp/backend/internal/platform/httpx"
	"mini-erp/backend/internal/platform/response"
	"time"
)

type OperationEntry struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	DeletedAt time.Time `json:"deleted_at"`
}
type OperationBatchInput struct {
	IDs    []string `json:"ids" validate:"max=100,unique,dive,required"`
	All    bool     `json:"all"`
	Reason string   `json:"reason" validate:"required,min=3,max=500"`
}

func (a API) operationList(c *gin.Context) {
	name := "plate"
	if a.Resource == "visits" {
		name = "queue_number"
	}
	columns := httpx.Columns(a.Resource, "id", "deleted_at")
	columns["name"] = clause.Column{Table: a.Resource, Name: name}
	opts, ok := httpx.ParseListQuery(c, columns, "deleted_at", "desc")
	if !ok {
		return
	}
	q := a.DB.Table(a.Resource).Select("id::text AS id," + name + " || ' · ' || driver_name AS name,deleted_at").Where("deleted_at IS NOT NULL")
	if opts.Q != "" {
		q = q.Where(name+" ILIKE ? OR driver_name ILIKE ?", httpx.Like(opts.Q), httpx.Like(opts.Q))
	}
	httpx.PageResult[OperationEntry](c, q, opts, clause.Column{Table: a.Resource, Name: "id"})
}
func (a API) operationMutate(c *gin.Context, action string) {
	var in OperationBatchInput
	if !a.Bind(c, &in) {
		return
	}
	n, err := (visits.Visits{DB: a.DB}).ManageTrash(a.Resource, action, in.IDs, in.All, in.Reason, identity.Current(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	response.Success(c, 200, BatchResult{Affected: n})
}
