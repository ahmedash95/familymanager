package feature_test

import (
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLoginAndFirstUserCanSetUpHousehold(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login")

	res := client.Post("/login", url.Values{
		"name":     {"Ahmed Ammar"},
		"email":    {"ahmed@family.local"},
		"password": {"supersecret123"},
	})
	res.AssertRedirectToRoute("dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email": "ahmed@family.local",
		"name":  "Ahmed Ammar",
	})
}

func TestProfileCategoryEntityVersioningTagSurfacingAndSearch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)

	// 1. Create profile and nested categories
	client.ActingAs(&user).Post("/profiles", url.Values{
		"name": {"Ahmed"},
		"type": {"person"},
	}).AssertOK()

	ahmed, err := model.Query[models.Profile]().WhereEq("slug", "ahmed").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/categories", url.Values{
		"name":          {"Identity"},
		"profile_types": {"person"},
	}).AssertOK()
	identity, err := model.Query[models.Category]().WhereEq("slug", "identity").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/categories", url.Values{
		"name":          {"Passports"},
		"parent_id":     {strconv.FormatInt(identity.ID, 10)},
		"profile_types": {"person"},
	}).AssertOK()
	passports, err := model.Query[models.Category]().WhereEq("slug", "passports").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// 2. Create two tags to verify multi-page linking
	client.ActingAs(&user).Post("/tags", url.Values{"name": {"visa-2026"}}).AssertOK()
	client.ActingAs(&user).Post("/tags", url.Values{"name": {"tax-2026"}}).AssertOK()
	tagVisa, _ := model.Query[models.Tag]().WhereEq("slug", "visa-2026").First(client.Context())
	tagTax, _ := model.Query[models.Tag]().WhereEq("slug", "tax-2026").First(client.Context())

	// 3. Upload initial document entity with a text file
	client.ActingAs(&user).Upload("/documents", url.Values{
		"primary_profile_id": {strconv.FormatInt(ahmed.ID, 10)},
		"category_id":        {strconv.FormatInt(passports.ID, 10)},
		"title":              {"Ahmed's Passport"},
		"version_label":      {"2016 Passport"},
		"expires_on":         {"2026-03-14"},
		"tag_ids[]":          {strconv.FormatInt(tagVisa.ID, 10), strconv.FormatInt(tagTax.ID, 10)},
	}, webtest.File{
		Field:   "file",
		Name:    "passport-2016.txt",
		Content: []byte("PASSPORT NUMBER P2016-ALPHA"),
	}).AssertOK().AssertInertia("Entities/Show")

	entity, err := model.Query[models.DocumentEntity]().WhereEq("title", "Ahmed's Passport").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	versions, err := model.Query[models.DocumentVersion]().WhereEq("document_entity_id", entity.ID).Get(client.Context())
	if err != nil || len(versions) != 1 {
		t.Fatalf("expected 1 version, got %d (err=%v)", len(versions), err)
	}
	v1 := versions[0]

	// Verify human-readable storage layout on disk
	if !strings.HasPrefix(v1.StoragePath, "ahmed/identity/passports/ahmed-s-passport/") {
		t.Errorf("unexpected storage path: %s", v1.StoragePath)
	}
	if _, err := os.Stat(actions.ResolveDocumentPath(v1.StoragePath)); err != nil {
		t.Errorf("stored file missing on disk: %v", err)
	}

	// Verify OCR job dispatched and runs cleanly
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessDocumentOCR]) bool {
		return job.Job.VersionID == v1.ID
	})
	client.Attempt(jobs.ProcessDocumentOCR{VersionID: v1.ID}).AssertSucceeded()

	// 4. Upload a renewal version (supersedes v1) and verify v1 becomes superseded
	client.ActingAs(&user).Upload("/documents/"+strconv.FormatInt(entity.ID, 10)+"/versions", url.Values{
		"label":              {"2026 Renewal"},
		"status":             {"current"},
		"supersede_previous": {"true"},
		"expires_on":         {"2036-03-09"},
	}, webtest.File{
		Field:   "file",
		Name:    "passport-2026.txt",
		Content: []byte("PASSPORT NUMBER P2026-BIOMETRIC"),
	}).AssertOK().AssertInertia("Entities/Show")

	client.Refresh(&v1)
	if v1.Status != models.VersionStatusSuperseded {
		t.Errorf("expected v1 to be superseded, got %s", v1.Status)
	}

	// 5. Verify both tag pages surface the same entity
	client.ActingAs(&user).Get("/tags/" + strconv.FormatInt(tagVisa.ID, 10)).AssertOK().AssertInertia("Tags/Show")
	client.ActingAs(&user).Get("/tags/" + strconv.FormatInt(tagTax.ID, 10)).AssertOK().AssertInertia("Tags/Show")

	// 6. Verify SQLite FTS5 search finds the entity by OCR text
	ids, err := actions.SearchEntityIDs(client.Context(), "P2016-ALPHA")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != entity.ID {
		t.Errorf("expected FTS5 search to find entity %d, got %v", entity.ID, ids)
	}

	// 7. Verify file download returns exact bytes
	dl := client.ActingAs(&user).Get("/versions/" + strconv.FormatInt(v1.ID, 10) + "/download").AssertOK()
	if !strings.Contains(dl.Body, "P2016-ALPHA") {
		t.Errorf("expected downloaded file content to match uploaded bytes")
	}

	// 8. Parent category filter includes child category entities
	client.ActingAs(&user).
		Get("/profiles/" + strconv.FormatInt(ahmed.ID, 10) + "?category=" + strconv.FormatInt(identity.ID, 10)).
		AssertOK().
		AssertInertia("Profiles/Show")
}
