package actions

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const embedBatchSize = 32

// Loading a model can take a while, but a reply may stream for as long as it needs.
var ollamaStreamClient = func() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 3 * time.Minute
	return &http.Client{Transport: transport}
}()

const defaultSystemPrompt = `You are FamilyManager AI, a private household document assistant.
Answer questions accurately and concisely using ONLY the retrieved household document context provided below.
Always mention which document title(s) and family member/asset profile(s) your answer comes from.
If the retrieved documents do not contain enough information to answer, say so clearly instead of guessing.`

type OllamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func LoadAISettings(ctx context.Context) (models.AISetting, error) {
	setting, err := model.Query[models.AISetting]().OrderBy("id").First(ctx)
	if err == nil {
		return setting, nil
	}
	if !db.IsNotFound(err) {
		return models.AISetting{}, err
	}

	ollamaURL := strings.TrimSpace(os.Getenv("OLLAMA_URL"))
	if ollamaURL == "" {
		ollamaURL = "http://127.0.0.1:11434"
	}
	chatModel := strings.TrimSpace(os.Getenv("OLLAMA_CHAT_MODEL"))
	if chatModel == "" {
		chatModel = "llama3.2"
	}
	embedModel := strings.TrimSpace(os.Getenv("OLLAMA_EMBED_MODEL"))
	if embedModel == "" {
		embedModel = "nomic-embed-text"
	}

	setting = models.AISetting{
		OllamaURL:  strings.TrimRight(ollamaURL, "/"),
		ChatModel:  chatModel,
		EmbedModel: embedModel,
	}
	if err := model.Create(ctx, &setting); err != nil {
		return models.AISetting{}, err
	}
	return setting, nil
}

func ListOllamaModels(ctx context.Context, baseURL string) ([]string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("ollama URL is empty")
	}

	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connect to Ollama at %s: %w", baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("Ollama returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode Ollama models: %w", err)
	}

	names := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		if m.Name != "" {
			names = append(names, m.Name)
		}
	}
	slices.Sort(names)
	return names, nil
}

func EmbedTexts(ctx context.Context, baseURL, embedModel string, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	client := &http.Client{Timeout: 60 * time.Second}

	payload, err := json.Marshal(map[string]any{
		"model": embedModel,
		"input": inputs,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/embed", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama /api/embed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return embedTextsLegacy(ctx, client, baseURL, embedModel, inputs)
	}
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("ollama embed returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode ollama embed: %w", err)
	}
	if len(parsed.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(inputs), len(parsed.Embeddings))
	}
	return parsed.Embeddings, nil
}

func embedTextsLegacy(ctx context.Context, client *http.Client, baseURL, embedModel string, inputs []string) ([][]float32, error) {
	out := make([][]float32, 0, len(inputs))
	for _, text := range inputs {
		payload, _ := json.Marshal(map[string]any{
			"model":  embedModel,
			"prompt": text,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/embeddings", bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var parsed struct {
			Embedding []float32 `json:"embedding"`
		}
		err = json.NewDecoder(resp.Body).Decode(&parsed)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, parsed.Embedding)
	}
	return out, nil
}

// ChatWithOllama streams a reply, passing each piece to onDelta as it arrives. When
// the stream breaks it returns the text received so far along with the error.
func ChatWithOllama(ctx context.Context, baseURL, chatModel string, messages []OllamaMessage, onDelta func(thinking, content string) error) (string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	payload, err := json.Marshal(map[string]any{
		"model":    chatModel,
		"messages": messages,
		"stream":   true,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/chat", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := ollamaStreamClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("connect to Ollama at %s: %w", baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("Ollama chat returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var answer strings.Builder
	decoder := json.NewDecoder(resp.Body)
	for {
		var part struct {
			Message struct {
				Content  string `json:"content"`
				Thinking string `json:"thinking"`
			} `json:"message"`
			Done  bool   `json:"done"`
			Error string `json:"error"`
		}
		if err := decoder.Decode(&part); err != nil {
			return strings.TrimSpace(answer.String()), fmt.Errorf("read Ollama reply: %w", err)
		}
		if part.Error != "" {
			return strings.TrimSpace(answer.String()), fmt.Errorf("Ollama stopped: %s", part.Error)
		}
		answer.WriteString(part.Message.Content)
		if part.Message.Content != "" || part.Message.Thinking != "" {
			if err := onDelta(part.Message.Thinking, part.Message.Content); err != nil {
				return strings.TrimSpace(answer.String()), err
			}
		}
		if part.Done {
			return strings.TrimSpace(answer.String()), nil
		}
	}
}

func IndexEntityChunks(ctx context.Context, entityID int64) (int, error) {
	entity, err := model.Query[models.DocumentEntity]().
		WhereEq("id", entityID).
		With("primary_profile", "secondary_profiles", "tags", "versions", "versions.tags").
		First(ctx)
	if err != nil {
		return 0, fmt.Errorf("load entity for chunks: %w", err)
	}

	settings, err := LoadAISettings(ctx)
	if err != nil {
		return 0, err
	}

	var categoryPath string
	if entity.CategoryID != nil {
		cats, err := model.Query[models.Category]().Get(ctx)
		if err == nil {
			byID := make(map[int64]models.Category, len(cats))
			for _, c := range cats {
				byID[c.ID] = c
			}
			categoryPath = strings.Join(models.CategoryPathNames(entity.CategoryID, byID), " / ")
		}
	}

	var header strings.Builder
	fmt.Fprintf(&header, "Document: %s\n", entity.Title)
	if entity.PrimaryProfile != nil {
		fmt.Fprintf(&header, "Primary Profile: %s (%s)\n", entity.PrimaryProfile.Name, entity.PrimaryProfile.Type)
	}
	if len(entity.SecondaryProfiles) > 0 {
		names := make([]string, 0, len(entity.SecondaryProfiles))
		for _, p := range entity.SecondaryProfiles {
			names = append(names, p.Name)
		}
		fmt.Fprintf(&header, "Shared Profiles: %s\n", strings.Join(names, ", "))
	}
	if categoryPath != "" {
		fmt.Fprintf(&header, "Category: %s\n", categoryPath)
	}
	if len(entity.Tags) > 0 {
		names := make([]string, 0, len(entity.Tags))
		for _, t := range entity.Tags {
			names = append(names, "#"+t.Name)
		}
		fmt.Fprintf(&header, "Tags: %s\n", strings.Join(names, ", "))
	}
	if entity.Description != nil && strings.TrimSpace(*entity.Description) != "" {
		fmt.Fprintf(&header, "Description: %s\n", strings.TrimSpace(*entity.Description))
	}

	type rawChunk struct {
		versionID *int64
		content   string
	}
	var chunks []rawChunk

	if len(entity.Versions) == 0 {
		chunks = append(chunks, rawChunk{content: header.String()})
	} else {
		for _, v := range entity.Versions {
			var vb strings.Builder
			vb.WriteString(header.String())
			label := v.OriginalFilename
			if v.Label != nil && strings.TrimSpace(*v.Label) != "" {
				label = *v.Label
			}
			fmt.Fprintf(&vb, "Version: %s (Status: %s)\n", label, v.Status)
			if v.IssuedOn != nil && *v.IssuedOn != "" {
				fmt.Fprintf(&vb, "Issued On: %s\n", *v.IssuedOn)
			}
			if v.ExpiresOn != nil && *v.ExpiresOn != "" {
				fmt.Fprintf(&vb, "Expires On: %s\n", *v.ExpiresOn)
			}
			if v.InvoiceVendor != nil || v.InvoiceAmount != nil {
				fmt.Fprintf(&vb, "Invoice: Vendor=%s, Number=%s, Amount=%s %s, Due=%s, Status=%s\n",
					derefStr(v.InvoiceVendor), derefStr(v.InvoiceNumber),
					derefStr(v.InvoiceAmount), derefStr(v.InvoiceCurrency),
					derefStr(v.InvoiceDueDate), derefStr(v.InvoiceStatus))
			}
			if v.Notes != nil && strings.TrimSpace(*v.Notes) != "" {
				fmt.Fprintf(&vb, "Notes: %s\n", strings.TrimSpace(*v.Notes))
			}
			if v.OCRText != nil && strings.TrimSpace(*v.OCRText) != "" {
				for _, piece := range splitText(strings.TrimSpace(*v.OCRText), 800, 120) {
					vID := v.ID
					chunks = append(chunks, rawChunk{
						versionID: &vID,
						content:   vb.String() + "Content:\n" + piece,
					})
				}
			} else {
				vID := v.ID
				chunks = append(chunks, rawChunk{
					versionID: &vID,
					content:   vb.String(),
				})
			}
		}
	}

	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.content
	}

	var vectors [][]float32
	var embedErr error
	if settings.OllamaURL != "" && settings.EmbedModel != "" {
		for batch := range slices.Chunk(texts, embedBatchSize) {
			var vecs [][]float32
			vecs, embedErr = EmbedTexts(ctx, settings.OllamaURL, settings.EmbedModel, batch)
			if embedErr != nil {
				break
			}
			vectors = append(vectors, vecs...)
		}
	}

	embeddedCount := 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "DELETE FROM document_chunks WHERE document_entity_id = ?", entity.ID); err != nil {
			return fmt.Errorf("clear old chunks: %w", err)
		}
		for i, c := range chunks {
			row := models.DocumentChunk{
				DocumentEntityID:  entity.ID,
				DocumentVersionID: c.versionID,
				ChunkIndex:        int64(i),
				Content:           c.content,
			}
			if embedErr == nil && i < len(vectors) && len(vectors[i]) > 0 {
				encoded := encodeEmbedding(vectors[i])
				embedModel := settings.EmbedModel
				row.EmbeddingJSON = &encoded
				row.EmbeddingModel = &embedModel
				embeddedCount++
			}
			if err := model.Create(ctx, &row); err != nil {
				return fmt.Errorf("save chunk: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return embeddedCount, embedErr
}

// ChatEvent is one line of the streamed chat reply.
type ChatEvent struct {
	Type      string              `json:"type"`
	Text      string              `json:"text,omitempty"`
	Sources   []models.ChatSource `json:"sources,omitempty"`
	MessageID int64               `json:"message_id,omitempty"`
}

const (
	ChatEventSources  = "sources"
	ChatEventThinking = "thinking"
	ChatEventToken    = "token"
	ChatEventDone     = "done"
	ChatEventError    = "error"
)

func AskHouseholdAI(ctx context.Context, question string, profileID *int64, emit func(ChatEvent) error) (models.ChatMessage, error) {
	settings, err := LoadAISettings(ctx)
	if err != nil {
		return models.ChatMessage{}, err
	}

	userMsg := models.ChatMessage{
		Role:    "user",
		Content: strings.TrimSpace(question),
	}
	if err := model.Create(ctx, &userMsg); err != nil {
		return models.ChatMessage{}, err
	}

	retrieved, sources, err := retrieveContext(ctx, settings, question, profileID, 6)
	if err != nil {
		return models.ChatMessage{}, err
	}

	if err := emit(ChatEvent{Type: ChatEventSources, Sources: sources}); err != nil {
		return models.ChatMessage{}, err
	}

	sysPrompt := defaultSystemPrompt
	if settings.SystemPrompt != nil && strings.TrimSpace(*settings.SystemPrompt) != "" {
		sysPrompt = strings.TrimSpace(*settings.SystemPrompt)
	}

	var contextBlock strings.Builder
	if len(retrieved) == 0 {
		contextBlock.WriteString("\n\nNo matching household documents were found in the archive.")
	} else {
		contextBlock.WriteString("\n\nRetrieved Household Documents:\n")
		for i, chunk := range retrieved {
			fmt.Fprintf(&contextBlock, "\n--- Source %d ---\n%s\n", i+1, chunk)
		}
	}

	recentHistory, err := model.Query[models.ChatMessage]().
		OrderByDesc("id").
		Limit(8).
		Get(ctx)
	if err != nil {
		return models.ChatMessage{}, err
	}
	slices.Reverse(recentHistory)

	ollamaMsgs := []OllamaMessage{
		{Role: "system", Content: sysPrompt + contextBlock.String()},
	}
	for _, m := range recentHistory {
		if m.ID == userMsg.ID {
			continue
		}
		ollamaMsgs = append(ollamaMsgs, OllamaMessage{Role: m.Role, Content: m.Content})
	}
	ollamaMsgs = append(ollamaMsgs, OllamaMessage{Role: "user", Content: userMsg.Content})

	answer, chatErr := ChatWithOllama(ctx, settings.OllamaURL, settings.ChatModel, ollamaMsgs, func(thinking, content string) error {
		if thinking != "" {
			if err := emit(ChatEvent{Type: ChatEventThinking, Text: thinking}); err != nil {
				return err
			}
		}
		if content != "" {
			return emit(ChatEvent{Type: ChatEventToken, Text: content})
		}
		return nil
	})
	if chatErr != nil && answer == "" {
		return models.ChatMessage{}, chatErr
	}

	var sourcesJSON *string
	if len(sources) > 0 {
		if b, err := json.Marshal(sources); err == nil {
			s := string(b)
			sourcesJSON = &s
		}
	}
	modelName := settings.ChatModel
	assistantMsg := models.ChatMessage{
		Role:        "assistant",
		Content:     answer,
		SourcesJSON: sourcesJSON,
		ModelName:   &modelName,
	}
	// Pressing Stop cancels ctx, and the part already shown should stay in the history.
	if err := model.Create(context.WithoutCancel(ctx), &assistantMsg); err != nil {
		return models.ChatMessage{}, err
	}
	if chatErr != nil {
		return assistantMsg, chatErr
	}

	return assistantMsg, emit(ChatEvent{Type: ChatEventDone, MessageID: assistantMsg.ID})
}

func retrieveContext(ctx context.Context, settings models.AISetting, question string, profileID *int64, topK int) ([]string, []models.ChatSource, error) {
	allChunks, err := model.Query[models.DocumentChunk]().Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	entities, err := model.Query[models.DocumentEntity]().
		With("primary_profile", "secondary_profiles").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	entityByID := make(map[int64]models.DocumentEntity, len(entities))
	for _, e := range entities {
		entityByID[e.ID] = e
	}

	allowedEntity := func(entityID int64) bool {
		if profileID == nil {
			return true
		}
		e, ok := entityByID[entityID]
		if !ok {
			return false
		}
		if e.PrimaryProfileID == *profileID {
			return true
		}
		for _, sp := range e.SecondaryProfiles {
			if sp.ID == *profileID {
				return true
			}
		}
		return false
	}

	var queryVec []float32
	if settings.OllamaURL != "" && settings.EmbedModel != "" {
		if vecs, err := EmbedTexts(ctx, settings.OllamaURL, settings.EmbedModel, []string{question}); err == nil && len(vecs) == 1 {
			queryVec = vecs[0]
		}
	}

	ftsIDs, _ := SearchEntityIDs(ctx, question)
	ftsRank := map[int64]float64{}
	for i, id := range ftsIDs {
		ftsRank[id] = 0.35 / float64(i+1)
	}

	type scoredChunk struct {
		chunk models.DocumentChunk
		score float64
	}
	var scored []scoredChunk
	for _, c := range allChunks {
		if !allowedEntity(c.DocumentEntityID) {
			continue
		}
		score := ftsRank[c.DocumentEntityID]
		if len(queryVec) > 0 && c.EmbeddingJSON != nil && *c.EmbeddingJSON != "" {
			if vec, err := decodeEmbedding(*c.EmbeddingJSON); err == nil && len(vec) == len(queryVec) {
				score += cosineSimilarity(queryVec, vec)
			}
		}
		// Light keyword overlap boost when embeddings are unavailable
		if len(queryVec) == 0 {
			lower := strings.ToLower(c.Content)
			for _, word := range strings.Fields(strings.ToLower(question)) {
				if len(word) >= 3 && strings.Contains(lower, word) {
					score += 0.1
				}
			}
		}
		scored = append(scored, scoredChunk{chunk: c, score: score})
	}

	slices.SortFunc(scored, func(a, b scoredChunk) int {
		if b.score > a.score {
			return 1
		}
		if b.score < a.score {
			return -1
		}
		return 0
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	var texts []string
	var sources []models.ChatSource
	seenEntity := map[int64]bool{}
	for _, sc := range scored {
		texts = append(texts, sc.chunk.Content)
		if !seenEntity[sc.chunk.DocumentEntityID] {
			seenEntity[sc.chunk.DocumentEntityID] = true
			e := entityByID[sc.chunk.DocumentEntityID]
			profName := ""
			if e.PrimaryProfile != nil {
				profName = e.PrimaryProfile.Name
			}
			sources = append(sources, models.ChatSource{
				EntityID:    e.ID,
				Title:       e.Title,
				ProfileName: profName,
				Score:       math.Round(sc.score*100) / 100,
			})
		}
	}

	return texts, sources, nil
}

// encodeEmbedding packs a vector as base64 float32s, which loads far faster than
// JSON when a question is compared against every chunk in the archive.
func encodeEmbedding(vec []float32) string {
	buf := make([]byte, 0, 4*len(vec))
	for _, f := range vec {
		buf = binary.LittleEndian.AppendUint32(buf, math.Float32bits(f))
	}
	return base64.StdEncoding.EncodeToString(buf)
}

func decodeEmbedding(encoded string) ([]float32, error) {
	var vec []float32
	if strings.HasPrefix(encoded, "[") {
		err := json.Unmarshal([]byte(encoded), &vec)
		return vec, err
	}
	buf, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	vec = make([]float32, len(buf)/4)
	for i := range vec {
		vec[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[4*i:]))
	}
	return vec, nil
}

func cosineSimilarity(a, b []float32) float64 {
	var dot, normA, normB float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		normA += fa * fa
		normB += fb * fb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func splitText(text string, size, overlap int) []string {
	if len(text) <= size {
		return []string{text}
	}
	var out []string
	step := max(size-overlap, 1)
	for start := 0; start < len(text); start += step {
		end := min(start+size, len(text))
		out = append(out, strings.ToValidUTF8(text[start:end], ""))
		if end == len(text) {
			break
		}
	}
	return out
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
