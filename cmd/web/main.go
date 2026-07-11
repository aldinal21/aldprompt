// ALD Prompt — Dynamic Prompt Manager & Engine
// @title ALD Prompt API
// @version 1.0.0
// @description Lightweight prompt management and merging engine.
// @BasePath /api/v1
// @schemes http
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "aldprompt/docs"
	"aldprompt/internal/handlers/api"
	"aldprompt/internal/handlers/web"
	"aldprompt/internal/repository"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "4002"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/aldprompt.db"
	}

	repo, err := repository.NewRepository(dbPath)
	if err != nil {
		slog.Error("failed to initialize database", "err", err)
		os.Exit(1)
	}
	defer repo.Close()

	dashHandler := web.NewDashboardHandler(repo)
	promptAPI := api.NewPromptAPI(repo)

	r := chi.NewRouter()

	// Middleware
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)

	// Static files
	fileServer := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// Web routes
	r.Get("/", dashHandler.Index)
	r.Get("/prompts/new", dashHandler.PromptNew)
	r.Get("/prompts/{id}", dashHandler.ViewPrompt)
	r.Get("/prompts/{id}/edit", dashHandler.PromptEdit)
	r.Get("/categories", dashHandler.Categories)

	// HTMX form actions
	r.Post("/prompts", dashHandler.PromptCreate)
	r.Put("/prompts/{id}", dashHandler.PromptUpdate)
	r.Delete("/prompts/{id}", dashHandler.PromptDelete)
	r.Post("/categories", dashHandler.CategoryCreate)
	r.Put("/categories/{id}", dashHandler.CategoryUpdate)
	r.Delete("/categories/{id}", dashHandler.CategoryDelete)
	r.Get("/search", dashHandler.SearchPrompt)

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/prompts", promptAPI.ListPrompts)
		r.Get("/prompts/{id}", promptAPI.GetPrompt)
		r.Post("/prompts/{id}/merge", promptAPI.MergePrompt)
	})

	// Swagger docs
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	slog.Info("ALD Prompt starting", "port", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		slog.Error("server error", "err", err)
		os.Exit(1)
	}
}