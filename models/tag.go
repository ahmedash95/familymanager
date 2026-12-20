package models

import (
	"time"

	"go.laravel.com/model"
)

type Tag struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Color     *string   `json:"color"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entities []DocumentEntity  `json:"entities,omitzero" model:"belongs_to_many,table=document_entity_tag,parent_column=tag_id,related_column=document_entity_id"`
	Versions []DocumentVersion `json:"versions,omitzero" model:"belongs_to_many,table=document_version_tag,parent_column=tag_id,related_column=document_version_id"`
}
