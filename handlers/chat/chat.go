package chat

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type AskForm struct {
	Question  string `json:"question"`
	ProfileID *int64 `json:"profile_id"`
}

func (f *AskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Question, rule.Required, rule.Max(2000)),
		rule.Field(&f.ProfileID, model.Exists[models.Profile]()),
	)
}

type SettingsForm struct {
	OllamaURL    string  `json:"ollama_url"`
	ChatModel    string  `json:"chat_model"`
	EmbedModel   string  `json:"embed_model"`
	SystemPrompt *string `json:"system_prompt"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OllamaURL, rule.Required, rule.Max(500)),
		rule.Field(&f.ChatModel, rule.Required, rule.Max(120)),
		rule.Field(&f.EmbedModel, rule.Required, rule.Max(120)),
	)
}

type TestForm struct {
	OllamaURL string `json:"ollama_url"`
}

type ChatMessageDTO struct {
	ID        int64               `json:"id"`
	Role      string              `json:"role"`
	Content   string              `json:"content"`
	Sources   []models.ChatSource `json:"sources"`
	Model     *string             `json:"model"`
	CreatedAt string              `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	settings, err := actions.LoadAISettings(r)
	if err != nil {
		return web.Fail(err)
	}

	rawMessages, err := model.Query[models.ChatMessage]().
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	slices.Reverse(rawMessages)

	messages := make([]ChatMessageDTO, 0, len(rawMessages))
	for _, m := range rawMessages {
		var sources []models.ChatSource
		if m.SourcesJSON != nil && *m.SourcesJSON != "" {
			_ = json.Unmarshal([]byte(*m.SourcesJSON), &sources)
		}
		messages = append(messages, ChatMessageDTO{
			ID:        m.ID,
			Role:      m.Role,
			Content:   m.Content,
			Sources:   sources,
			Model:     m.ModelName,
			CreatedAt: m.CreatedAt.Format("15:04"),
		})
	}

	totalChunks, err := model.Query[models.DocumentChunk]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	embeddedChunks, err := model.Query[models.DocumentChunk]().
		WhereNotNull("embedding_json").
		Where("embedding_json", "!=", "").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	totalEntities, err := model.Query[models.DocumentEntity]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	profiles, err := model.Query[models.Profile]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Chat/Index", inertia.Props{
		"settings": settings,
		"messages": messages,
		"profiles": profiles,
		"indexStats": map[string]int{
			"totalEntities":  totalEntities,
			"totalChunks":    totalChunks,
			"embeddedChunks": embeddedChunks,
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AskForm]()
	if err != nil {
		return web.Fail(err)
	}

	indexed, err := model.Query[models.DocumentChunk]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if indexed == 0 {
		if _, err := jobs.QueueFullIndex(r); err != nil {
			return web.Fail(err)
		}
	}

	return web.Stream(func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		emit := func(event actions.ChatEvent) error { return encoder.Encode(event) }

		_, err := actions.AskHouseholdAI(r, form.Question, form.ProfileID, emit)
		if err != nil && r.Err() == nil {
			return emit(actions.ChatEvent{Type: actions.ChatEventError, Text: err.Error()})
		}
		return nil
	}).WithHeader("Content-Type", "application/x-ndjson")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := db.Exec(r, "DELETE FROM chat_messages"); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Chat history cleared.")
	return web.RedirectRoute("chat.index")
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := actions.LoadAISettings(r)
	if err != nil {
		return web.Fail(err)
	}

	settings.OllamaURL = strings.TrimRight(strings.TrimSpace(form.OllamaURL), "/")
	settings.ChatModel = strings.TrimSpace(form.ChatModel)
	settings.EmbedModel = strings.TrimSpace(form.EmbedModel)
	if form.SystemPrompt != nil && strings.TrimSpace(*form.SystemPrompt) != "" {
		s := strings.TrimSpace(*form.SystemPrompt)
		settings.SystemPrompt = &s
	} else {
		settings.SystemPrompt = nil
	}

	if err := model.Save(r, &settings); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ollama settings saved.")
	return web.RedirectRoute("chat.index")
}

func TestConnection(r *web.Request) *web.Response {
	var form TestForm
	_ = r.BindInto(&form)

	targetURL := strings.TrimSpace(form.OllamaURL)
	if targetURL == "" {
		settings, err := actions.LoadAISettings(r)
		if err != nil {
			return web.Fail(err)
		}
		targetURL = settings.OllamaURL
	}

	modelsList, err := actions.ListOllamaModels(r, targetURL)
	if err != nil {
		return web.JSON(map[string]any{
			"ok":     false,
			"error":  err.Error(),
			"models": []string{},
		})
	}

	return web.JSON(map[string]any{
		"ok":     true,
		"models": modelsList,
	})
}

func Reindex(r *web.Request) *web.Response {
	queued, err := jobs.QueueFullIndex(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Indexing %d document(s) in the background.", queued))
	return web.RedirectRoute("chat.index")
}
