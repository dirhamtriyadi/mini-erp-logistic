package visits

import (
	"gorm.io/gorm"
	"mini-erp/backend/internal/modules/catalog"
	"time"
)

type Vehicle struct {
	DeletedAt       gorm.DeletedAt      `json:"deleted_at"`
	ChangeReason    string              `json:"change_reason"`
	QRCode          string              `json:"qr_code" gorm:"type:uuid;default:gen_random_uuid()"`
	DriverName      string              `json:"driver_name"`
	Phone           string              `json:"phone"`
	ExpeditionID    *uint               `json:"expedition_id"`
	Expedition      *catalog.Expedition `json:"expedition,omitempty"`
	DriverSessionID *string             `json:"-" gorm:"type:uuid"`
	CreatedAt       time.Time           `json:"created_at"`

	ID    uint   `json:"id"`
	Plate string `json:"plate"`
}

type Visit struct {
	WeightComparison             *WeightComparison `json:"weight_comparison,omitempty" gorm:"-"`
	DeletedAt                    gorm.DeletedAt    `json:"deleted_at"`
	ChangeReason                 string            `json:"change_reason"`
	PlateAtEntry                 string            `json:"plate_at_entry"`
	ExpeditionNameAtEntry        string            `json:"expedition_name_at_entry"`
	Outcome                      string            `json:"outcome"`
	GateEntry                    *GateEntry        `json:"gate_entry"`
	Cancellation                 *Cancellation     `json:"cancellation"`
	CancellationWeighingRequired bool              `json:"cancellation_weighing_required" gorm:"-"`

	VehicleTypeID         *uint                `json:"vehicle_type_id" extensions:"x-nullable"`
	VehicleTypeNameAtLoad string               `json:"vehicle_type_name_at_load"`
	VehicleType           *catalog.VehicleType `json:"vehicle_type" extensions:"x-nullable"`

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
	UnitWeightKG *float64     `json:"unit_weight_kg"`
	ID           uint         `json:"id"`
	VisitID      string       `json:"visit_id" gorm:"type:uuid"`
	ItemID       uint         `json:"item_id"`
	Item         catalog.Item `json:"item"`
	Qty          float64      `json:"qty"`
	Unit         string       `json:"unit"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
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

// Weighing holds both weighings of a visit. The empty weighing is optional, so
// weights and per-step actors stay null until recorded.
type Weighing struct {
	ID              uint       `json:"id"`
	VisitID         string     `json:"visit_id" gorm:"type:uuid"`
	EmptyWeight     *float64   `json:"empty_weight" extensions:"x-nullable"`
	LoadedWeight    *float64   `json:"loaded_weight" extensions:"x-nullable"`
	NetWeight       *float64   `json:"net_weight" extensions:"x-nullable"`
	EmptyWeighedBy  *uint      `json:"empty_weighed_by" extensions:"x-nullable"`
	EmptyWeighedAt  *time.Time `json:"empty_weighed_at" extensions:"x-nullable"`
	LoadedWeighedBy *uint      `json:"loaded_weighed_by" extensions:"x-nullable"`
	LoadedWeighedAt *time.Time `json:"loaded_weighed_at" extensions:"x-nullable"`
	UserID          uint       `json:"user_id"`
	CreatedAt       time.Time  `json:"created_at"`
}

type GateOut struct {
	Mode      string    `json:"mode" gorm:"default:normal"`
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
	Registered        = "registered"
	CancelRequested   = "cancel_requested"
	CancelWaitingExit = "cancelled_waiting_exit"
	WaitingExit       = "waiting_exit"
	Queued            = "queued"
	Loading           = "loading"
	Loaded            = "loaded"
	Weighed           = "weighed"
	Exited            = "exited"
)

func CanTransition(from, to string) bool {
	return (from == Registered && to == Queued) || (from == Weighed && to == WaitingExit) || (from == Queued && to == Loading) || (from == Loading && to == Loaded) || (from == Loaded && to == Weighed) || (from == WaitingExit && to == Exited)
}

type GateEntry struct {
	ID        uint      `json:"id"`
	VisitID   string    `json:"visit_id" gorm:"type:uuid"`
	UserID    uint      `json:"user_id"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
}
type Cancellation struct {
	CancelledBy        *uint        `json:"cancelled_by"`
	CancellerName      string       `json:"canceller_name"`
	CancelledAt        *time.Time   `json:"cancelled_at"`
	ID                 uint         `json:"id"`
	VisitID            string       `json:"visit_id" gorm:"type:uuid"`
	Reason             string       `json:"reason"`
	FromStatus         string       `json:"from_status"`
	RequestedBy        uint         `json:"requested_by"`
	RequesterName      string       `json:"requester_name"`
	CreatedAt          time.Time    `json:"created_at"`
	EmptyConfirmedBy   *uint        `json:"empty_confirmed_by"`
	EmptyConfirmerName string       `json:"empty_confirmer_name"`
	EmptyConfirmedAt   *time.Time   `json:"empty_confirmed_at"`
	EmptyNote          string       `json:"empty_note"`
	ApprovedBy         *uint        `json:"approved_by"`
	ApproverName       string       `json:"approver_name"`
	ApprovedAt         *time.Time   `json:"approved_at"`
	ApprovalNote       string       `json:"approval_note"`
	WaiveWeighing      bool         `json:"waive_weighing"`
	EmptyWeight        *float64     `json:"empty_weight"`
	WeighedBy          *uint        `json:"weighed_by"`
	WeigherName        string       `json:"weigher_name"`
	WeighedAt          *time.Time   `json:"weighed_at"`
	Returns            []LoadReturn `json:"returns"`
}
type LoadReturn struct {
	ID             uint      `json:"id"`
	CancellationID uint      `json:"cancellation_id"`
	LoadID         uint      `json:"load_id"`
	Qty            float64   `json:"qty"`
	UserID         uint      `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (v *Visit) AfterFind(tx *gorm.DB) error {
	if v.Loads != nil {
		comparison := CompareWeight(*v)
		v.WeightComparison = &comparison
	}
	// Compatibility field: cancelled empty vehicles never require weighing.
	v.CancellationWeighingRequired = false
	if v.Vehicle.ID != 0 && v.PlateAtEntry != "" {
		v.Vehicle.Plate = v.PlateAtEntry
		v.Vehicle.DriverName = v.DriverName
		v.Vehicle.Phone = v.Phone
		v.Vehicle.ExpeditionID = &v.ExpeditionID
		v.Vehicle.Expedition = nil
		v.Vehicle.DriverSessionID = nil
	}
	if v.Expedition.ID != 0 && v.ExpeditionNameAtEntry != "" {
		v.Expedition.Name = v.ExpeditionNameAtEntry
	}
	if v.VehicleType != nil && v.VehicleTypeNameAtLoad != "" {
		v.VehicleType.Name = v.VehicleTypeNameAtLoad
	}
	return nil
}
