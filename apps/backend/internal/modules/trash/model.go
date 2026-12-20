package trash

import "time"

type Entry struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	DeletedAt time.Time `json:"deleted_at"`
}
type BatchInput struct {
	IDs []uint `json:"ids" validate:"max=100,unique,dive,gt=0"`
	All bool   `json:"all"`
}
type BatchResult struct {
	Affected int64 `json:"affected"`
}

// SelectionDocumentation documents both numeric master IDs and string vehicle/visit IDs.
type SelectionDocumentation struct {
	IDs    []any  `json:"ids"`
	All    bool   `json:"all"`
	Reason string `json:"reason"`
}
