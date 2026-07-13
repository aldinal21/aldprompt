# Aldprompt

A prompt library and playground application designed for developers and technical writers to manage, organize, and compile static prompts dynamically.

Built with **SvelteKit**, **Tailwind CSS v4**, **Drizzle ORM**, **SQLite**, and **Bun**.

## Tech Stack
- **Framework:** SvelteKit (Svelte 5)
- **Styling:** Tailwind CSS (v4)
- **Database:** Drizzle ORM + SQLite (`local.db`)
- **Package Manager & Runtime:** Bun

## Getting Started

### 1. Prerequisites
Ensure you have [Bun](https://bun.sh) installed.

### 2. Configuration
Create a `.env` file from the example:
```bash
cp .env.example .env
```
Ensure `.env` contains the required variables:
```env
PORT=4002
DATABASE_URL=local.db
ENV=dev
```

### 3. Setup and Database Push
Install dependencies, generate the SQLite database schema, and apply updates:
```bash
bun install
make db-push
```

### 4. Seed Data (Optional)
Insert default categories and templates into the database:
```bash
make seed
```

### 5. Running the App

#### Development Server
Start the development server. The port is dynamically resolved depending on `ENV` (port `4002` for `dev`, `5002` for production):
```bash
make dev
```

#### Production Build
Build and compile the SvelteKit application:
```bash
make build
```

## Features
- **Prompt Library Management:** Create, edit, and delete templates.
- **Dynamic Variable Injection:** Fill prompt variables directly from the UI.
- **Category Organization:** Categorize templates with distinct tags, emojis, and colors.
- **VS Code Dark+ Aesthetic:** Tailored dark mode layouts with green accents based on the project's styling requirements.
