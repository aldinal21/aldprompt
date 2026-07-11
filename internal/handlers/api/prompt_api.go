package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"aldprompt/internal/repository"
	"aldprompt/internal/service"
	"github.com/go-chi/chi/v5"
)

type PromptAPI struct {
	repo *repository.Repository
}

func NewPromptAPI(repo *repository.Repository) *PromptAPI {
	return &PromptAPI{repo: repo}
}

// ListPrompts handles GET /api/v1/prompts
// @Summary List all prompts
// @Description Returns all prompts with their category details
// @Tags prompts
// @Accept json
// @Produce json
// @Success 200 {array} models.Prompt
// @Router /api/v1/prompts [get]
func (api *PromptAPI) ListPrompts(w http.ResponseWriter, r *http.Request) {
	prompts, err := api.repo.ListPrompts()
	if err != nil {
		slog.Error("list prompts", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, prompts)
}

// GetPrompt handles GET /api/v1/prompts/{id}
// @Summary Get a prompt by ID
// @Description Returns a single prompt with category details
// @Tags prompts
// @Accept json
// @Produce json
// @Param id path int true "Prompt ID"
// @Success 200 {object} models.Prompt
// @Failure 404 {object} map[string]string
// @Router /api/v1/prompts/{id} [get]
func (api *PromptAPI) GetPrompt(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid prompt id"})
		return
	}

	prompt, err := api.repo.GetPrompt(id)
	if err != nil {
		slog.Error("get prompt", "id", id, "err", err)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "prompt not found"})
		return
	}

	writeJSON(w, http.StatusOK, prompt)
}

// MergePrompt handles POST /api/v1/prompts/{id}/merge
// @Summary Merge parameters into a prompt template
// @Description Returns the final merged prompt string with provided parameters
// @Tags prompts
// @Accept json
// @Produce json
// @Param id path int true "Prompt ID"
// @Param body body promptMergeBody true "Parameters map"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/prompts/{id}/merge [post]
func (api *PromptAPI) MergePrompt(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid prompt id"})
		return
	}

	prompt, err := api.repo.GetPrompt(id)
	if err != nil {
		slog.Error("merge prompt: get", "id", id, "err", err)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "prompt not found"})
		return
	}

	var body struct {
		Parameters map[string]string `json:"parameters"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result := service.MergeToString(prompt.Content, body.Parameters)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"merged":    result,
		"prompt_id": id,
		"title":     prompt.Title,
	})
}

type promptMergeBody struct {
	Parameters map[string]string `json:"parameters"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}