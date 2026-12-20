package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	ScanStatusConnecting = "connecting"
	ScanStatusScanning   = "scanning"
	ScanStatusReview     = "review"
	ScanStatusReading    = "reading"
	ScanStatusSuggesting = "suggesting"
	ScanStatusReady      = "ready"
	ScanStatusSaving     = "saving"
)

type ScannerSetting struct {
	model.Model

	ID         int64     `json:"id"`
	URL        string    `json:"url" db:"url"`
	Source     string    `json:"source"`
	ColorMode  string    `json:"color_mode"`
	Resolution int64     `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Scan is an unsaved scan. It becomes a document version only when the user saves the
// form, and is deleted then, on cancel, or after 24 hours.
type Scan struct {
	model.Model

	ID               int64     `json:"id"`
	ProfileID        *int64    `json:"profile_id"`
	DocumentEntityID *int64    `json:"document_entity_id"`
	Status           string    `json:"status"`
	Source           string    `json:"source"`
	ColorMode        string    `json:"color_mode"`
	Resolution       int64     `json:"resolution"`
	ErrorCode        *string   `json:"error_code"`
	Progress         *string   `json:"progress"`
	OCRText          *string   `json:"-"`
	SuggestionsJSON  *string   `json:"-"`
	Notice           *string   `json:"notice"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Pages []ScanPage `json:"pages,omitzero" model:"has_many,foreign_key=scan_id"`
}

func (s Scan) Working() bool {
	switch s.Status {
	case ScanStatusConnecting, ScanStatusScanning, ScanStatusReading, ScanStatusSuggesting:
		return true
	}
	return false
}

type ScanPage struct {
	model.Model

	ID        int64     `json:"id"`
	ScanID    int64     `json:"scan_id"`
	Position  int64     `json:"position"`
	Filename  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
