package audit

import (
	"encoding/json"
	"time"
)

type ActivityLog struct {
	AttemptedSubject  string          `json:"attempted_subject"`
	ID                uint64          `json:"id"`
	Kind              string          `json:"kind"`
	RequestID         string          `json:"request_id"`
	ActorID           *uint           `json:"actor_id"`
	ActorName         string          `json:"actor_name"`
	DBUser            string          `json:"db_user"`
	Action            string          `json:"action"`
	Resource          string          `json:"resource"`
	ResourceID        string          `json:"resource_id"`
	Method            string          `json:"method"`
	Route             string          `json:"route"`
	Status            *int            `json:"status"`
	IPAddress         string          `json:"ip_address"`
	UserAgent         string          `json:"user_agent"`
	DurationMS        *int64          `json:"duration_ms"`
	BeforeData        json.RawMessage `json:"before_data" gorm:"type:jsonb" swaggertype:"object"`
	AfterData         json.RawMessage `json:"after_data" gorm:"type:jsonb" swaggertype:"object"`
	CredentialChanged bool            `json:"credential_changed"`
	CreatedAt         time.Time       `json:"created_at"`
}
