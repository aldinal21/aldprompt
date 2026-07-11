package web

import (
	"net/http"
	"strconv"

	"aldprompt/internal/models"
)

func (h *DashboardHandler) CategoryCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cat := &models.Category{Name: r.FormValue("name"), Color: r.FormValue("color"), Icon: r.FormValue("icon")}
	if cat.Color == "" { cat.Color = "#6366f1" }
	if cat.Icon == "" { cat.Icon = "📁" }
	if err := h.repo.CreateCategory(cat); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Category created")
	w.WriteHeader(http.StatusCreated)
}

func (h *DashboardHandler) CategoryUpdate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := r.ParseForm(); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	cat, err := h.repo.GetCategory(id)
	if err != nil { http.Error(w, "not found", http.StatusNotFound); return }
	cat.Name = r.FormValue("name"); cat.Color = r.FormValue("color"); cat.Icon = r.FormValue("icon")
	if err := h.repo.UpdateCategory(cat); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Category updated")
	w.WriteHeader(http.StatusOK)
}

func (h *DashboardHandler) CategoryDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := h.repo.DeleteCategory(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Category deleted")
	w.WriteHeader(http.StatusOK)
}

func (h *DashboardHandler) PromptCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var catID int64
	if v := r.FormValue("category_id"); v != "" { catID, _ = strconv.ParseInt(v, 10, 64) }
	p := &models.Prompt{Title: r.FormValue("title"), Content: r.FormValue("content"), CategoryID: catID}
	if err := h.repo.CreatePrompt(p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Prompt created")
	w.Header().Set("HX-Redirect", "/"); w.WriteHeader(http.StatusCreated)
}

func (h *DashboardHandler) PromptUpdate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	_ = r.ParseForm()
	p, err := h.repo.GetPrompt(id)
	if err != nil { http.Error(w, "not found", http.StatusNotFound); return }
	p.Title = r.FormValue("title"); p.Content = r.FormValue("content")
	if v := r.FormValue("category_id"); v != "" { p.CategoryID, _ = strconv.ParseInt(v, 10, 64) } else { p.CategoryID = 0 }
	if err := h.repo.UpdatePrompt(p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Prompt updated")
	w.WriteHeader(http.StatusOK)
}

func (h *DashboardHandler) PromptDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := h.repo.DeletePrompt(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Trigger", "showToast"); w.Header().Set("X-Message", "Prompt deleted")
	w.WriteHeader(http.StatusOK)
}