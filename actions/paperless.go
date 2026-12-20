package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type PaperlessDocument struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	Content          string    `json:"content"`
	MimeType         string    `json:"mime_type"`
	Checksum         string    `json:"checksum"`
	Created          string    `json:"created"`
	Added            time.Time `json:"added"`
	Filename         string    `json:"filename"`
	OriginalFilename string    `json:"original_filename"`
	DocumentType     string    `json:"document_type"`
	Correspondent    string    `json:"correspondent"`
	Tags             []string  `json:"tags"`
}

type PaperlessImporter struct {
	originals  *os.Root
	people     []string
	profiles   map[string]int64
	fallbackID int64
}

func NewPaperlessImporter(ctx context.Context, originals, people, fallback string) (*PaperlessImporter, error) {
	root, err := os.OpenRoot(originals)
	if err != nil {
		return nil, err
	}

	p := &PaperlessImporter{originals: root, profiles: map[string]int64{}}
	for name := range strings.SplitSeq(people, ",") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		id, err := ensureProfile(ctx, name, models.ProfileTypePerson)
		if err != nil {
			return nil, err
		}
		p.people = append(p.people, name)
		p.profiles[name] = id
	}
	p.fallbackID, err = ensureProfile(ctx, fallback, models.ProfileTypeOther)
	return p, err
}

// Import copies one document, reporting false when an earlier run already did.
func (p *PaperlessImporter) Import(ctx context.Context, doc PaperlessDocument) (bool, error) {
	done, err := db.Table("paperless_imports").WhereEq("paperless_id", doc.ID).Count(ctx)
	if err != nil || done > 0 {
		return false, err
	}

	var relPath string
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var profileIDs []int64
		for _, name := range p.people {
			if slices.Contains(doc.Tags, name) {
				profileIDs = append(profileIDs, p.profiles[name])
			}
		}
		if len(profileIDs) == 0 {
			profileIDs = []int64{p.fallbackID}
		}

		categoryID, err := ensureCategory(ctx, doc.DocumentType)
		if err != nil {
			return err
		}

		entity := models.DocumentEntity{
			PrimaryProfileID: profileIDs[0],
			CategoryID:       categoryID,
			Title:            doc.Title,
			Slug:             models.Slugify(doc.Title),
			CreatedAt:        doc.Added,
		}
		if err := model.Create(ctx, &entity); err != nil {
			return err
		}
		if len(profileIDs) > 1 {
			if _, err := model.Sync(ctx, &entity, "secondary_profiles", profileIDs[1:]); err != nil {
				return err
			}
		}

		var tagIDs []int64
		for _, name := range doc.Tags {
			if slices.Contains(p.people, name) {
				continue
			}
			id, err := ensureTag(ctx, name)
			if err != nil {
				return err
			}
			if !slices.Contains(tagIDs, id) {
				tagIDs = append(tagIDs, id)
			}
		}
		if len(tagIDs) > 0 {
			if _, err := model.Sync(ctx, &entity, "tags", tagIDs); err != nil {
				return err
			}
		}

		rel, err := BuildStorageRelPath(ctx, &entity, doc.OriginalFilename)
		if err != nil {
			return err
		}
		relPath = rel
		size, err := p.copyOriginal(doc, relPath)
		if err != nil {
			return err
		}

		notes := fmt.Sprintf("Imported from Paperless #%d", doc.ID)
		if doc.Correspondent != "" {
			notes = "Correspondent: " + doc.Correspondent + "\n" + notes
		}
		version := models.DocumentVersion{
			DocumentEntityID: entity.ID,
			Status:           models.VersionStatusCurrent,
			OriginalFilename: doc.OriginalFilename,
			StoragePath:      relPath,
			MimeType:         doc.MimeType,
			FileSize:         size,
			IssuedOn:         &doc.Created,
			Notes:            &notes,
			OCRStatus:        models.OCRStatusSkipped,
			CreatedAt:        doc.Added,
		}
		if text := strings.TrimSpace(doc.Content); text != "" {
			version.OCRText = &text
			version.OCRStatus = models.OCRStatusCompleted
		}
		if err := model.Create(ctx, &version); err != nil {
			return err
		}

		now := date.Now(ctx)
		if err := db.Table("paperless_imports").Insert(ctx, db.Values{
			"paperless_id":       doc.ID,
			"document_entity_id": entity.ID,
			"checksum":           doc.Checksum,
			"created_at":         now,
			"updated_at":         now,
		}); err != nil {
			return err
		}
		return ReindexEntity(ctx, entity.ID)
	})
	if err != nil {
		_ = DeleteDocumentFile(relPath)
		return false, err
	}
	return true, nil
}

func (p *PaperlessImporter) copyOriginal(doc PaperlessDocument, relPath string) (int64, error) {
	src, err := p.originals.Open(doc.Filename)
	if err != nil {
		return 0, err
	}
	defer src.Close()

	sum := sha256.New()
	size, err := SaveUploadedReader(relPath, io.TeeReader(src, sum))
	if err != nil {
		return 0, err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != doc.Checksum {
		return 0, fmt.Errorf("checksum mismatch: Paperless has %s, file is %s", doc.Checksum, got)
	}
	return size, nil
}

func ensureProfile(ctx context.Context, name, profileType string) (int64, error) {
	slug := models.Slugify(name)
	profile, err := model.Query[models.Profile]().WhereEq("slug", slug).First(ctx)
	if db.IsNotFound(err) {
		profile = models.Profile{Name: name, Slug: slug, Type: profileType}
		err = model.Create(ctx, &profile)
	}
	return profile.ID, err
}

func ensureCategory(ctx context.Context, name string) (*int64, error) {
	if strings.TrimSpace(name) == "" {
		return nil, nil
	}
	slug := models.Slugify(name)
	category, err := model.Query[models.Category]().WhereEq("slug", slug).WhereNull("parent_id").First(ctx)
	if db.IsNotFound(err) {
		category = models.Category{Name: name, Slug: slug}
		err = model.Create(ctx, &category)
	}
	return &category.ID, err
}

func ensureTag(ctx context.Context, name string) (int64, error) {
	slug := models.Slugify(name)
	tag, err := model.Query[models.Tag]().WhereEq("slug", slug).First(ctx)
	if db.IsNotFound(err) {
		tag = models.Tag{Name: name, Slug: slug}
		err = model.Create(ctx, &tag)
	}
	return tag.ID, err
}
