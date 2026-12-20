package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPaperlessImportCopiesDocumentsOnceAndKeepsTheirMetadata(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	dir := t.TempDir()
	body := []byte("%PDF-original")
	sum := sha256.Sum256(body)
	if err := os.WriteFile(filepath.Join(dir, "0000001.pdf"), body, 0o600); err != nil {
		t.Fatal(err)
	}

	good := map[string]any{
		"id": 1, "title": "Family policy", "content": "Versicherungsschein policy", "mime_type": "application/pdf",
		"checksum": hex.EncodeToString(sum[:]), "created": "2024-05-06", "added": "2026-12-12T16:26:59Z",
		"filename": "0000001.pdf", "original_filename": "policy.pdf", "document_type": "Insurance Policy",
		"correspondent": "Example Insurer", "tags": []string{"Nadia", "Ahmed", "Birth certificate", "Birth Certificate"},
	}
	corrupt := map[string]any{}
	for k, v := range good {
		corrupt[k] = v
	}
	corrupt["id"], corrupt["title"], corrupt["checksum"] = 2, "Corrupt", strings.Repeat("0", 64)

	manifest := filepath.Join(t.TempDir(), "manifest.json")
	write := func(docs ...map[string]any) {
		data, err := json.Marshal(docs)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"paperless:import", "--people=Ahmed,Nadia", manifest, dir}

	write(good, corrupt)
	client.CommandArgs(args).AssertFailed().AssertOutputContains("imported=1 skipped=0 failed=1")
	client.AssertDatabaseMissing("document_entities", db.Values{"title": "Corrupt"})

	write(good)
	client.CommandArgs(args).AssertSuccessful().AssertOutputContains("imported=0 skipped=1 failed=0")

	entity, err := model.Query[models.DocumentEntity]().
		With("primary_profile", "secondary_profiles", "category", "tags", "versions").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if entity.PrimaryProfile.Name != "Ahmed" || len(entity.SecondaryProfiles) != 1 || entity.SecondaryProfiles[0].Name != "Nadia" {
		t.Fatalf("unexpected profiles: %+v %+v", entity.PrimaryProfile, entity.SecondaryProfiles)
	}
	if entity.Category.Name != "Insurance Policy" || len(entity.Tags) != 1 || len(entity.Versions) != 1 {
		t.Fatalf("unexpected metadata: %+v", entity)
	}
	version := entity.Versions[0]
	if *version.IssuedOn != "2024-05-06" || !strings.Contains(*version.Notes, "Example Insurer") {
		t.Fatalf("unexpected version: %+v", version)
	}
	copied, err := os.ReadFile(actions.ResolveDocumentPath(version.StoragePath))
	if err != nil || string(copied) != string(body) {
		t.Fatalf("copied file = %q, %v", copied, err)
	}

	client.ActingAs(&user).Get("/search?q=Example").AssertOK().AssertSee("Family policy").AssertDontSee("Versicherungsschein")
	client.ActingAs(&user).Get("/documents/1").AssertOK().AssertSee("Versicherungsschein")
}
