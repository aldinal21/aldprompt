# Graph Report - .  (2026-07-11)

## Corpus Check
- Corpus is ~5,378 words - fits in a single context window. You may not need a graph.

## Summary
- 94 nodes · 151 edges · 16 communities (12 shown, 4 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 11 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- Repository Interface & Models
- SQLite Database Implementation
- Web Dashboard Handlers
- Prompt JSON API Handlers
- Web Form Handlers & Actions
- Prompt Variable Parser
- System Verify Utility
- Prompt Card Component
- Category Form Component
- Prompt Form Component
- Toast Notification Component
- Go Module Definition

## God Nodes (most connected - your core abstractions)
1. `Repository` - 18 edges
2. `DashboardHandler` - 9 edges
3. `Prompt` - 9 edges
4. `RenderDashboard()` - 8 edges
5. `Category` - 7 edges
6. `promptRow` - 7 edges
7. `PromptAPI` - 6 edges
8. `DashboardHandler` - 6 edges
9. `writeJSON()` - 5 edges
10. `scanPrompt()` - 5 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `NewPromptAPI()`  [INFERRED]
  cmd/web/main.go → internal/handlers/api/prompt_api.go
- `main()` --calls--> `NewDashboardHandler()`  [INFERRED]
  cmd/web/main.go → internal/handlers/web/dashboard.go
- `main()` --calls--> `NewRepository()`  [INFERRED]
  cmd/web/main.go → internal/repository/sqlite.go
- `PromptCard()` --references--> `Prompt`  [EXTRACTED]
  views/components/prompt_card_templ.go → internal/models/types.go
- `DynamicPromptForm()` --calls--> `ExtractParams()`  [INFERRED]
  views/components/dynamic_form_templ.go → internal/service/prompt_parser.go

## Import Cycles
- None detected.

## Communities (16 total, 4 thin omitted)

### Community 0 - "Repository Interface & Models"
Cohesion: 0.22
Nodes (5): Time, nullableInt64(), Category, Prompt, Repository

### Community 1 - "SQLite Database Implementation"
Cohesion: 0.18
Nodes (12): main(), DB, Time, NewRepository(), promptCatFromRow(), runMigrations(), scanPrompt(), NullInt64 (+4 more)

### Community 2 - "Web Dashboard Handlers"
Cohesion: 0.29
Nodes (7): Request, ResponseWriter, DashboardHandler, NewDashboardHandler(), RenderDashboard(), sidebarHTML(), Writer

### Community 3 - "Prompt JSON API Handlers"
Cohesion: 0.42
Nodes (6): PromptAPI, promptMergeBody, Request, ResponseWriter, NewPromptAPI(), writeJSON()

### Community 4 - "Web Form Handlers & Actions"
Cohesion: 0.50
Nodes (3): Request, ResponseWriter, DashboardHandler

### Community 5 - "Prompt Variable Parser"
Cohesion: 0.38
Nodes (5): ExtractParams(), Merge(), MergeToString(), DynamicPromptForm(), Component

### Community 6 - "System Verify Utility"
Cohesion: 0.50
Nodes (3): GOPATH, PATH, verify.sh script

### Community 7 - "Prompt Card Component"
Cohesion: 0.67
Nodes (3): Component, PromptCard(), trimContent()

## Knowledge Gaps
- **5 isolated node(s):** `aldprompt`, `promptMergeBody`, `verify.sh script`, `GOPATH`, `PATH`
  These have ≤1 connection - possible missing edges or undocumented components.
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Repository` connect `Repository Interface & Models` to `SQLite Database Implementation`, `Web Dashboard Handlers`, `Prompt JSON API Handlers`?**
  _High betweenness centrality (0.320) - this node is a cross-community bridge._
- **Why does `DashboardHandler` connect `Web Dashboard Handlers` to `Repository Interface & Models`?**
  _High betweenness centrality (0.174) - this node is a cross-community bridge._
- **Why does `PromptAPI` connect `Prompt JSON API Handlers` to `Repository Interface & Models`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **Are the 5 inferred relationships involving `RenderDashboard()` (e.g. with `.Categories()` and `.Index()`) actually correct?**
  _`RenderDashboard()` has 5 INFERRED edges - model-reasoned connections that need verification._
- **What connects `aldprompt`, `promptMergeBody`, `verify.sh script` to the rest of the system?**
  _5 weakly-connected nodes found - possible documentation gaps or missing edges._