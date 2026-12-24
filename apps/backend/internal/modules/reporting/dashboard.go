package reporting

import (
	"database/sql"
	"gorm.io/gorm"
)

// dashboardSnapshot keeps all widgets consistent while operations continue.
func dashboardSnapshot(db *gorm.DB) (DashboardData, error) {
	data := DashboardData{Daily: []DailyTotal{}, StatusDistribution: []StatusTotal{}, ExpeditionTonnage: []ExpeditionTonnage{}}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`SELECT
   count(*) FILTER (WHERE (created_at AT TIME ZONE 'Asia/Jakarta')::date = (now() AT TIME ZONE 'Asia/Jakarta')::date) AS today,
   count(*) FILTER (WHERE status = 'loading') AS loading,
   count(*) FILTER (WHERE status = 'loaded') AS waiting_weigh,
   (SELECT count(*) FROM gate_outs g JOIN visits x ON x.id=g.visit_id AND x.deleted_at IS NULL WHERE (g.created_at AT TIME ZONE 'Asia/Jakarta')::date = (now() AT TIME ZONE 'Asia/Jakarta')::date) AS exited
   FROM visits WHERE deleted_at IS NULL`).Scan(&data.Counts).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT to_char(d, 'YYYY-MM-DD') AS date, count(v.id) AS total
   FROM generate_series((now() AT TIME ZONE 'Asia/Jakarta')::date - 6, (now() AT TIME ZONE 'Asia/Jakarta')::date, interval '1 day') d
   LEFT JOIN visits v ON v.deleted_at IS NULL AND (v.created_at AT TIME ZONE 'Asia/Jakarta')::date = d::date
   GROUP BY d ORDER BY d`).Scan(&data.Daily).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT s.status, count(v.id) AS total FROM
   (VALUES ('registered',1), ('queued',2), ('loading',3), ('loaded',4), ('weighed',5), ('waiting_exit',6), ('exited',7), ('cancel_requested',8), ('cancelled_waiting_exit',9)) AS s(status,position)
   LEFT JOIN visits v ON v.deleted_at IS NULL AND v.status=s.status AND
    (v.created_at AT TIME ZONE 'Asia/Jakarta')::date = (now() AT TIME ZONE 'Asia/Jakarta')::date
   GROUP BY s.status,s.position ORDER BY s.position`).Scan(&data.StatusDistribution).Error; err != nil {
			return err
		}
		return tx.Raw(`SELECT e.id AS expedition_id, e.name AS expedition_name,
   sum(w.net_weight) AS net_weight, count(w.id) AS vehicles
   FROM weighings w JOIN visits v ON v.id=w.visit_id JOIN expeditions e ON e.id=v.expedition_id
   WHERE v.deleted_at IS NULL AND v.status NOT IN ('cancel_requested','cancelled_waiting_exit') AND v.outcome <> 'cancelled' AND w.net_weight IS NOT NULL AND (COALESCE(w.loaded_weighed_at, w.created_at) AT TIME ZONE 'Asia/Jakarta')::date = (now() AT TIME ZONE 'Asia/Jakarta')::date
   GROUP BY e.id,e.name ORDER BY net_weight DESC,e.id`).Scan(&data.ExpeditionTonnage).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return data, err
}
