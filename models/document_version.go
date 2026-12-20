package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	VersionStatusCurrent    = "current"
	VersionStatusExpired    = "expired"
	VersionStatusSuperseded = "superseded"
	VersionStatusArchived   = "archived"
)

const (
	OCRStatusPending   = "pending"
	OCRStatusCompleted = "completed"
	OCRStatusSkipped   = "skipped"
	OCRStatusFailed    = "failed"
)

const (
	InvoiceStatusUnpaid     = "unpaid"
	InvoiceStatusPaid       = "paid"
	InvoiceStatusReimbursed = "reimbursed"
)

type DocumentVersion struct {
	model.Model

	ID               int64     `json:"id"`
	DocumentEntityID int64     `json:"document_entity_id"`
	Label            *string   `json:"label"`
	Status           string    `json:"status" db:",default"`
	IsCompanion      bool      `json:"is_companion" db:",default"`
	OriginalFilename string    `json:"original_filename"`
	StoragePath      string    `json:"storage_path"`
	MimeType         string    `json:"mime_type" db:",default"`
	FileSize         int64     `json:"file_size" db:",default"`
	IssuedOn         *string   `json:"issued_on"`
	ExpiresOn        *string   `json:"expires_on"`
	Notes            *string   `json:"notes"`
	OCRStatus        string    `json:"ocr_status" db:",default"`
	OCRText          *string   `json:"ocr_text"`
	InvoiceVendor    *string   `json:"invoice_vendor"`
	InvoiceNumber    *string   `json:"invoice_number"`
	InvoiceDate      *string   `json:"invoice_date"`
	InvoiceDueDate   *string   `json:"invoice_due_date"`
	InvoiceAmount    *string   `json:"invoice_amount"`
	InvoiceCurrency  *string   `json:"invoice_currency"`
	InvoiceStatus    *string   `json:"invoice_status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Entity *DocumentEntity `json:"entity,omitzero" model:"belongs_to,foreign_key=document_entity_id"`
	Tags   []Tag           `json:"tags,omitzero" model:"belongs_to_many,table=document_version_tag,parent_column=document_version_id,related_column=tag_id"`
}
