export GOPATH := $(shell go env GOPATH)
export PATH := $(GOPATH)/bin:$(PATH)

.PHONY: dev build clean templ tailwind swag

# === Development ===
dev:
	@make tailwind-once
	@air

templ:
	@templ generate

tailwind:
	@./tailwindcss -i ./static/css/input.css -o ./static/css/style.css --watch

tailwind-once:
	@./tailwindcss -i ./static/css/input.css -o ./static/css/style.css

# === Build ===
build: templ tailwind-once swag
	@go build -o bin/aldprompt ./cmd/web/

run: templ tailwind-once swag
	@go run ./cmd/web/

# === Swagger ===
swag:
	@swag init -g cmd/web/main.go -o ./docs

# === Clean ===
clean:
	@rm -rf bin/ docs/ static/css/style.css
	@rm -f **/*_templ.go

# === Dependencies ===
deps:
	@go install github.com/a-h/templ/cmd/templ@latest
	@go install github.com/air-verse/air@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@go mod tidy
	@go mod download

# === Data directory ===
data:
	@mkdir -p data

# === First-time setup ===
setup: data deps
	@cp -n .env.example .env 2>/dev/null || true
	@echo "Setup complete. Run 'make dev' to start."