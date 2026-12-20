package models

import (
	"strings"
	"time"

	"go.laravel.com/model"
)

const (
	ProfileTypePerson   = "person"
	ProfileTypeProperty = "property"
	ProfileTypeVehicle  = "vehicle"
	ProfileTypePet      = "pet"
	ProfileTypeOther    = "other"
)

var ValidProfileTypes = []string{
	ProfileTypePerson,
	ProfileTypeProperty,
	ProfileTypeVehicle,
	ProfileTypePet,
	ProfileTypeOther,
}

type Profile struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type" db:",default"`
	Color     *string   `json:"color"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	PrimaryEntities []DocumentEntity `json:"primary_entities,omitzero" model:"has_many,foreign_key=primary_profile_id"`
	LinkedEntities  []DocumentEntity `json:"linked_entities,omitzero" model:"belongs_to_many,table=document_entity_profile,parent_column=profile_id,related_column=document_entity_id"`
}

func Slugify(input string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(input)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	res := strings.TrimRight(b.String(), "-")
	if res == "" {
		return "item"
	}
	return res
}
