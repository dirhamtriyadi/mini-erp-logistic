package reporting

type DashboardCounts struct {
	Today        int64 `json:"today"`
	Loading      int64 `json:"loading"`
	WaitingWeigh int64 `json:"waiting_weigh"`
	Exited       int64 `json:"exited"`
}

type DailyTotal struct {
	Date  string `json:"date"`
	Total int64  `json:"total"`
}

type DashboardData struct {
	Counts             DashboardCounts     `json:"counts"`
	Daily              []DailyTotal        `json:"daily"`
	StatusDistribution []StatusTotal       `json:"status_distribution"`
	ExpeditionTonnage  []ExpeditionTonnage `json:"expedition_tonnage"`
}

// StatusTotal describes the current status of visits registered today (Asia/Jakarta).
type StatusTotal struct {
	Status string `json:"status"`
	Total  int64  `json:"total"`
}

// ExpeditionTonnage aggregates weighings recorded today, including visits from prior days.
// NetWeight is expressed in kilograms, matching the operational weighing inputs.
// Weighings without a net weight (no empty weighing, or not yet weighed loaded) are excluded.
type ExpeditionTonnage struct {
	ExpeditionID   uint    `json:"expedition_id"`
	ExpeditionName string  `json:"expedition_name"`
	NetWeight      float64 `json:"net_weight"`
	Vehicles       int64   `json:"vehicles"`
}
