package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOllamaRAGChatIndexesEmbeddingsAndCitesMatchingDocument(t *testing.T) {
	var lastChatPrompt string

	// Mock network Ollama server supporting /api/tags, /api/embed, and /api/chat
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{
					{"name": "llama3.2"},
					{"name": "nomic-embed-text"},
				},
			})
		case "/api/embed":
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			vecs := make([][]float32, len(req.Input))
			for i, text := range req.Input {
				lower := strings.ToLower(text)
				if strings.Contains(lower, "passport") {
					vecs[i] = []float32{1, 0, 0}
				} else {
					vecs[i] = []float32{0, 1, 0}
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vecs})
		case "/api/chat":
			var req struct {
				Messages []actions.OllamaMessage `json:"messages"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if len(req.Messages) > 0 {
				lastChatPrompt = req.Messages[0].Content
			}
			for _, part := range []string{
				`{"message":{"role":"assistant","thinking":"Checking the passport."},"done":false}`,
				`{"message":{"role":"assistant","content":"P2026-994812 expires"},"done":false}`,
				`{"message":{"role":"assistant","content":" on 2036-03-09."},"done":false}`,
				`{"message":{"role":"assistant","content":""},"done":true}`,
			} {
				_, _ = w.Write([]byte(part + "\n"))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer ollama.Close()

	client := tests.New(t)
	user := client.Create(factories.User)

	// Seed a profile and two distinct documents
	ahmed := models.Profile{Name: "Ahmed", Slug: "ahmed", Type: models.ProfileTypePerson}
	if err := model.Create(client.Context(), &ahmed); err != nil {
		t.Fatal(err)
	}

	passport := models.DocumentEntity{PrimaryProfileID: ahmed.ID, Title: "Ahmed's Passport", Slug: "ahmeds-passport"}
	_ = model.Create(client.Context(), &passport)
	exp := "2036-03-09"
	ocr1 := "PASSPORT P2026-994812 Expires 2036-03-09"
	_ = model.Create(client.Context(), &models.DocumentVersion{
		DocumentEntityID: passport.ID,
		Status:           models.VersionStatusCurrent,
		OriginalFilename: "passport.txt",
		StoragePath:      "ahmed/passport.txt",
		ExpiresOn:        &exp,
		OCRText:          &ocr1,
	})

	dental := models.DocumentEntity{PrimaryProfileID: ahmed.ID, Title: "Dental Invoice", Slug: "dental-invoice"}
	_ = model.Create(client.Context(), &dental)
	ocr2 := "Zahnarztpraxis Mitte Invoice 185 EUR"
	_ = model.Create(client.Context(), &models.DocumentVersion{
		DocumentEntityID: dental.ID,
		Status:           models.VersionStatusCurrent,
		OriginalFilename: "dental.txt",
		StoragePath:      "ahmed/dental.txt",
		OCRText:          &ocr2,
	})

	// 1. Save network Ollama URL & test connection
	client.ActingAs(&user).Patch("/chat/settings", url.Values{
		"ollama_url":  {ollama.URL},
		"chat_model":  {"llama3.2"},
		"embed_model": {"nomic-embed-text"},
	}).AssertOK()

	testRes := client.ActingAs(&user).PostJSON("/chat/test", map[string]string{
		"ollama_url": ollama.URL,
	}).AssertOK()
	if !strings.Contains(testRes.Body, "nomic-embed-text") {
		t.Fatalf("expected /chat/test to list nomic-embed-text, got: %s", testRes.Body)
	}

	// 2. Reindex embeddings against mock Ollama
	client.ActingAs(&user).Post("/chat/reindex", nil).AssertOK()

	chunks, err := model.Query[models.DocumentChunk]().Get(client.Context())
	if err != nil || len(chunks) != 2 {
		t.Fatalf("expected 2 embedded chunks, got %d (err=%v)", len(chunks), err)
	}

	// 3. Ask a question and verify RAG retrieves Ahmed's Passport and cites it
	reply := client.ActingAs(&user).Post("/chat/messages", url.Values{
		"question": {"When does Ahmed's passport expire?"},
	}).AssertOK()
	var kinds []string
	for line := range strings.Lines(reply.Body) {
		var event actions.ChatEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("bad stream line %q: %v", line, err)
		}
		kinds = append(kinds, event.Type)
	}
	if got := strings.Join(kinds, " "); got != "sources thinking token token done" {
		t.Errorf("streamed events = %q", got)
	}

	if !strings.Contains(lastChatPrompt, "P2026-994812") {
		t.Errorf("expected system prompt sent to Ollama to contain retrieved passport OCR, got: %s", lastChatPrompt)
	}

	msgs, err := model.Query[models.ChatMessage]().OrderBy("id").Get(client.Context())
	if err != nil || len(msgs) != 2 {
		t.Fatalf("expected 2 chat messages (user + assistant), got %d", len(msgs))
	}
	if msgs[1].Content != "P2026-994812 expires on 2036-03-09." {
		t.Errorf("saved answer = %q", msgs[1].Content)
	}
	if msgs[1].SourcesJSON == nil || !strings.Contains(*msgs[1].SourcesJSON, "Ahmed's Passport") {
		t.Errorf("expected assistant message to cite Ahmed's Passport, got %v", msgs[1].SourcesJSON)
	}
}

func TestLongDocumentsAreEmbeddedInSmallBatches(t *testing.T) {
	var batches []int
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		batches = append(batches, len(req.Input))
		vecs := make([][]float32, len(req.Input))
		for i := range vecs {
			vecs[i] = []float32{0.5, -1}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vecs})
	}))
	defer ollama.Close()
	t.Setenv("OLLAMA_URL", ollama.URL)

	client := tests.New(t)
	profile := models.Profile{Name: "Household", Slug: "household", Type: models.ProfileTypeOther}
	if err := model.Create(client.Context(), &profile); err != nil {
		t.Fatal(err)
	}
	entity := models.DocumentEntity{PrimaryProfileID: profile.ID, Title: "Terms", Slug: "terms"}
	if err := model.Create(client.Context(), &entity); err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat("Gebühren für Österreich ", 1500)
	if err := model.Create(client.Context(), &models.DocumentVersion{
		DocumentEntityID: entity.ID, OriginalFilename: "terms.pdf", StoragePath: "terms.pdf", OCRText: &text,
	}); err != nil {
		t.Fatal(err)
	}

	embedded, err := actions.IndexEntityChunks(client.Context(), entity.ID)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, n := range batches {
		if n > 32 {
			t.Errorf("batch of %d chunks sent to Ollama", n)
		}
		total += n
	}
	if len(batches) < 2 || total != embedded {
		t.Fatalf("batches = %v, embedded = %d", batches, embedded)
	}
}

func TestAnInterruptedReplyKeepsItsPartialTextAndReportsTheError(t *testing.T) {
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.Error(w, "no embeddings", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"message":{"content":"Half an"},"done":false}` + "\n" + `{"error":"model crashed"}` + "\n"))
	}))
	defer ollama.Close()
	t.Setenv("OLLAMA_URL", ollama.URL)

	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/chat/messages", url.Values{"question": {"Hello?"}}).
		AssertOK().AssertSee("model crashed")

	client.AssertDatabaseHas("chat_messages", db.Values{"role": "assistant", "content": "Half an"})
}
