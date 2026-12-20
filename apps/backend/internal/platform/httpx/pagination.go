package httpx

import (
	"database/sql"
	"fmt"
	"mini-erp/backend/internal/platform/response"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Pagination struct {
	Page        int    `json:"page" example:"1"`
	PerPage     int    `json:"per_page" example:"50"`
	Total       int64  `json:"total" example:"125"`
	TotalPages  int64  `json:"total_pages" example:"3"`
	From        int64  `json:"from"`
	To          int64  `json:"to"`
	HasNext     bool   `json:"has_next"`
	HasPrevious bool   `json:"has_previous"`
	SortBy      string `json:"sort_by"`
	Order       string `json:"order"`
}

type PageLinks struct {
	First    string  `json:"first"`
	Last     string  `json:"last"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
}

type ListQuery struct {
	Page, PerPage    int
	SortBy, Order, Q string
	Column           clause.Column
	Query            url.Values
}

func ParseListQuery(c *gin.Context, Columns map[string]clause.Column, defaultSort, defaultOrder string, filters ...string) (ListQuery, bool) {
	q := c.Request.URL.Query()
	allowed := map[string]bool{"page": true, "per_page": true, "sort_by": true, "order": true, "q": true}
	for _, key := range filters {
		allowed[key] = true
	}
	invalid := func(field, message string) (ListQuery, bool) {
		response.Error(c, 400, "Parameter query tidak valid", map[string][]string{field: {message}})
		return ListQuery{}, false
	}
	for key, values := range q {
		if !allowed[key] {
			return invalid(key, "Parameter tidak dikenal")
		}
		if len(values) != 1 {
			return invalid(key, "Parameter tidak boleh berulang")
		}
	}
	parse := func(key string, def, max int) (int, error) {
		raw, exists := q[key]
		if !exists {
			return def, nil
		}
		v, err := strconv.Atoi(raw[0])
		if err != nil || v < 1 || v > max {
			return 0, fmt.Errorf("harus bilangan bulat 1–%d", max)
		}
		return v, nil
	}
	page, err := parse("page", 1, 1000000)
	if err != nil {
		return invalid("page", err.Error())
	}
	size, err := parse("per_page", 50, 100)
	if err != nil {
		return invalid("per_page", err.Error())
	}
	sort := defaultSort
	if q.Has("sort_by") {
		sort = q.Get("sort_by")
	}
	column, ok := Columns[sort]
	if !ok {
		return invalid("sort_by", "Kolom sorting tidak diizinkan")
	}
	order := defaultOrder
	if q.Has("order") {
		order = strings.ToLower(q.Get("order"))
	}
	if order != "asc" && order != "desc" {
		return invalid("order", "Gunakan asc atau desc")
	}
	search := strings.TrimSpace(q.Get("q"))
	if len(search) > 100 {
		return invalid("q", "Maksimal 100 byte")
	}
	return ListQuery{Page: page, PerPage: size, SortBy: sort, Order: order, Q: search, Column: column, Query: q}, true
}

func Columns(table string, names ...string) map[string]clause.Column {
	out := map[string]clause.Column{}
	for _, n := range names {
		out[n] = clause.Column{Table: table, Name: n}
	}
	return out
}

func Like(value string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value) + "%"
}

func BoolFilter(c *gin.Context, q *gorm.DB, field string) (*gorm.DB, bool) {
	if !c.Request.URL.Query().Has("active") {
		return q, true
	}
	raw := c.Query("active")
	if raw != "true" && raw != "false" {
		response.Error(c, 400, "Filter active tidak valid", map[string][]string{"active": {"Gunakan true atau false"}})
		return q, false
	}
	return q.Where(field+" = ?", raw == "true"), true
}

// Count and rows use one PostgreSQL snapshot so concurrent inserts cannot skew metadata.
func PageResult[T any](c *gin.Context, query *gorm.DB, options ListQuery, idColumn clause.Column) {
	rows := []T{}
	var total int64
	err := query.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return err
		}
		ordered := tx.Session(&gorm.Session{}).Order(clause.OrderByColumn{Column: options.Column, Desc: options.Order == "desc"})
		if options.Column != idColumn {
			ordered = ordered.Order(clause.OrderByColumn{Column: idColumn, Desc: options.Order == "desc"})
		}
		return ordered.Limit(options.PerPage).Offset((options.Page - 1) * options.PerPage).Find(&rows).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		Fail(c, err)
		return
	}
	pages := (total + int64(options.PerPage) - 1) / int64(options.PerPage)
	meta := Pagination{Page: options.Page, PerPage: options.PerPage, Total: total, TotalPages: pages, HasNext: int64(options.Page) < pages, HasPrevious: options.Page > 1 && total > 0, SortBy: options.SortBy, Order: options.Order}
	if len(rows) > 0 {
		meta.From = int64((options.Page-1)*options.PerPage + 1)
		meta.To = meta.From + int64(len(rows)) - 1
	}
	link := func(page int64) string {
		q, _ := url.ParseQuery(options.Query.Encode())
		q.Set("page", strconv.FormatInt(page, 10))
		q.Set("per_page", strconv.Itoa(options.PerPage))
		return c.Request.URL.Path + "?" + q.Encode()
	}
	last := pages
	if last < 1 {
		last = 1
	}
	links := PageLinks{First: link(1), Last: link(last)}
	if meta.HasNext {
		next := link(int64(options.Page + 1))
		links.Next = &next
	}
	if meta.HasPrevious {
		prev := link(int64(options.Page - 1))
		links.Previous = &prev
	}
	response.List(c, rows, meta, links)
}
