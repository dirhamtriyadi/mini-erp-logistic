package visits

import (
	"mini-erp/backend/internal/modules/catalog"
	"time"
)

type Vehicle struct {
	ID    uint   `json:"id"`
	Plate string `json:"plate"`
}

type Visit struct {
	DriverSessionID *string            `json:"driver_session_id,omitempty" gorm:"type:uuid"`
	ID              string             `json:"id" gorm:"type:uuid"`
	QueueNumber     string             `json:"queue_number"`
	VehicleID       uint               `json:"vehicle_id"`
	Vehicle         Vehicle            `json:"vehicle"`
	DriverName      string             `json:"driver_name"`
	Phone           string             `json:"phone"`
	ExpeditionID    uint               `json:"expedition_id"`
	Expedition      catalog.Expedition `json:"expedition"`
	Status          string             `json:"status"`
	CreatedAt       time.Time          `json:"created_at"`
	Loads           []Load             `json:"loads"`
	Weighing        *Weighing          `json:"weighing"`
	GateOut         *GateOut           `json:"gate_out"`
}

type Load struct {
	ID        uint         `json:"id"`
	VisitID   string       `json:"visit_id" gorm:"type:uuid"`
	ItemID    uint         `json:"item_id"`
	Item      catalog.Item `json:"item"`
	Qty       float64      `json:"qty"`
	Unit      string       `json:"unit"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type LoadRevision struct {
	ID        uint      `json:"id"`
	LoadID    uint      `json:"load_id"`
	OldQty    float64   `json:"old_qty"`
	NewQty    float64   `json:"new_qty"`
	UserID    uint      `json:"user_id"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type Weighing struct {
	ID           uint      `json:"id"`
	VisitID      string    `json:"visit_id" gorm:"type:uuid"`
	EmptyWeight  float64   `json:"empty_weight"`
	LoadedWeight float64   `json:"loaded_weight"`
	NetWeight    float64   `json:"net_weight"`
	UserID       uint      `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type GateOut struct {
	ID        uint      `json:"id"`
	VisitID   string    `json:"visit_id" gorm:"type:uuid"`
	UserID    uint      `json:"user_id"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
}

type Audit struct {
	ID        uint      `json:"id"`
	VisitID   string    `json:"visit_id" gorm:"type:uuid"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	Registered  = "registered"
	WaitingExit = "waiting_exit"
	Queued      = "queued"
	Loading     = "loading"
	Loaded      = "loaded"
	Weighed     = "weighed"
	Exited      = "exited"
)

func CanTransition(from, to string) bool {
	return (from == Registered && to == Queued) || (from == Weighed && to == WaitingExit) || (from == Queued && to == Loading) || (from == Loading && to == Loaded) || (from == Loaded && to == Weighed) || (from == WaitingExit && to == Exited)
}
