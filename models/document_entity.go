package models

import (
	"time"

	"go.laravel.com/model"
)

type DocumentEntity struct {
	model.Model

	ID               int64     `json:"id"`
	PrimaryProfileID int64     `json:"primary_profile_id"`
	CategoryID       *int64    `json:"category_id"`
	Title            string    `json:"title"`
	Slug             string    `json:"slug"`
	Description      *string   `json:"description"`
	IsPinned         bool      `json:"is_pinned" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	PrimaryProfile    *Profile          `json:"primary_profile,omitzero" model:"belongs_to,foreign_key=primary_profile_id"`
	Category          *Category         `json:"category,omitzero" model:"belongs_to,foreign_key=category_id"`
	SecondaryProfiles []Profile         `json:"secondary_profiles,omitzero" model:"belongs_to_many,table=document_entity_profile,parent_column=document_entity_id,related_column=profile_id"`
	Tags              []Tag             `json:"tags,omitzero" model:"belongs_to_many,table=document_entity_tag,parent_column=document_entity_id,related_column=tag_id"`
	Versions          []DocumentVersion `json:"versions,omitzero" model:"has_many,foreign_key=document_entity_id"`
}

// OmitOCRText keeps list pages small; the full text only belongs on a document's own page.
func OmitOCRText(entities []DocumentEntity) {
	for i := range entities {
		for j := range entities[i].Versions {
			entities[i].Versions[j].OCRText = nil
		}
	}
}
