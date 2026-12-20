package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"
)

type Category struct {
	model.Model

	ID           int64     `json:"id"`
	ParentID     *int64    `json:"parent_id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ProfileTypes *string   `json:"profile_types"`
	SortOrder    int64     `json:"sort_order" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Parent   *Category  `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Children []Category `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
}

func (c Category) VisibleForProfileType(profileType string) bool {
	if c.ProfileTypes == nil || strings.TrimSpace(*c.ProfileTypes) == "" {
		return true
	}
	for part := range strings.SplitSeq(*c.ProfileTypes, ",") {
		if strings.TrimSpace(part) == profileType {
			return true
		}
	}
	return false
}

func CategoryPathNames(catID *int64, byID map[int64]Category) []string {
	if catID == nil {
		return nil
	}
	var names []string
	seen := map[int64]bool{}
	cur := *catID
	for !seen[cur] {
		c, ok := byID[cur]
		if !ok {
			break
		}
		seen[cur] = true
		names = append(names, c.Name)
		if c.ParentID == nil {
			break
		}
		cur = *c.ParentID
	}
	slices.Reverse(names)
	return names
}

func CategoryPathSlugs(catID *int64, byID map[int64]Category) []string {
	if catID == nil {
		return nil
	}
	var slugs []string
	seen := map[int64]bool{}
	cur := *catID
	for !seen[cur] {
		c, ok := byID[cur]
		if !ok {
			break
		}
		seen[cur] = true
		slugs = append(slugs, c.Slug)
		if c.ParentID == nil {
			break
		}
		cur = *c.ParentID
	}
	slices.Reverse(slugs)
	return slugs
}

func CategoryDescendantIDs(rootID int64, categories []Category) []int64 {
	childrenByParent := map[int64][]int64{}
	for _, c := range categories {
		if c.ParentID != nil {
			childrenByParent[*c.ParentID] = append(childrenByParent[*c.ParentID], c.ID)
		}
	}
	ids := []int64{rootID}
	queue := []int64{rootID}
	seen := map[int64]bool{rootID: true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, childID := range childrenByParent[cur] {
			if !seen[childID] {
				seen[childID] = true
				ids = append(ids, childID)
				queue = append(queue, childID)
			}
		}
	}
	return ids
}
