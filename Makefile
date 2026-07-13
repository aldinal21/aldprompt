SHELL := /bin/bash
BUN := /home/aldinal21/.bun/bin/bun

# Load environment variables if .env exists
ifneq (,$(wildcard .env))
    include .env
    export $(shell sed 's/=.*//' .env)
endif

# Check environment for Port
ifeq ($(shell echo "$(ENV)" | tr '[:upper:]' '[:lower:]'),dev)
    APP_PORT := 4002
else
    APP_PORT := 5002
endif

.PHONY: dev build db-push seed check-env

check-env:
	@if [ ! -f .env ]; then \
		echo "ERROR: .env file is missing! Application requires .env to run."; \
		exit 1; \
	fi
	@if [ -z "$(DATABASE_URL)" ]; then \
		echo "ERROR: DATABASE_URL is not defined in .env!"; \
		exit 1; \
	fi

dev: check-env
	PORT=$(APP_PORT) DATABASE_URL=$(DATABASE_URL) $(BUN) run dev --port $(APP_PORT) --host 0.0.0.0

build: check-env
	DATABASE_URL=$(DATABASE_URL) $(BUN) run build

db-push: check-env
	DATABASE_URL=$(DATABASE_URL) $(BUN) run db:push

seed: check-env
	DATABASE_URL=$(DATABASE_URL) $(BUN) x tsx seed.js
