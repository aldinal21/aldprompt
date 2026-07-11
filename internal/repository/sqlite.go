package repository

import (
	"database/sql"
	"embed"
	"fmt"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
	"aldprompt/internal/models"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type Repository struct {
	db *sql.DB
}

func NewRepository(dbPath string) (*Repository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}

	slog.Info("database connected and migrated", "path", dbPath)
	return &Repository{db: db}, nil
}

func runMigrations(db *sql.DB) error {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	for _, e := range entries {
		sqlBytes, err := migrationFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(sqlBytes)); err != nil {
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
		slog.Debug("migration applied", "file", e.Name())
	}
	return nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

// ---- Category CRUD ----

func (r *Repository) ListCategories() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name, color, icon, created_at, updated_at FROM categories ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.Icon, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *Repository) GetCategory(id int64) (*models.Category, error) {
	row := r.db.QueryRow("SELECT id, name, color, icon, created_at, updated_at FROM categories WHERE id = ?", id)
	var c models.Category
	if err := row.Scan(&c.ID, &c.Name, &c.Color, &c.Icon, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) CreateCategory(c *models.Category) error {
	res, err := r.db.Exec("INSERT INTO categories (name, color, icon) VALUES (?, ?, ?)", c.Name, c.Color, c.Icon)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	c.ID = id
	return nil
}

func (r *Repository) UpdateCategory(c *models.Category) error {
	_, err := r.db.Exec("UPDATE categories SET name = ?, color = ?, icon = ? WHERE id = ?", c.Name, c.Color, c.Icon, c.ID)
	return err
}

func (r *Repository) DeleteCategory(id int64) error {
	_, err := r.db.Exec("DELETE FROM categories WHERE id = ?", id)
	return err
}

// ---- Prompt CRUD ----

type promptRow struct {
	ID         int64
	Title      string
	Content    string
	CategoryID sql.NullInt64
	CreatedAt  time.Time
	UpdatedAt  time.Time
	CatID      sql.NullInt64
	CatName    sql.NullString
	CatColor   sql.NullString
	CatIcon    sql.NullString
	CatCreated sql.NullTime
	CatUpdated sql.NullTime
}

func scanPrompt(s scanner) (promptRow, error) {
	var r promptRow
	err := s.Scan(
		&r.ID, &r.Title, &r.Content, &r.CategoryID, &r.CreatedAt, &r.UpdatedAt,
		&r.CatID, &r.CatName, &r.CatColor, &r.CatIcon, &r.CatCreated, &r.CatUpdated,
	)
	return r, err
}

func promptCatFromRow(r promptRow) models.Prompt {
	p := models.Prompt{
		ID:        r.ID,
		Title:     r.Title,
		Content:   r.Content,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	if r.CategoryID.Valid {
		p.CategoryID = r.CategoryID.Int64
	}
	if r.CatID.Valid {
		p.Category = &models.Category{
			ID:        r.CatID.Int64,
			Name:      r.CatName.String,
			Color:     r.CatColor.String,
			Icon:      r.CatIcon.String,
			CreatedAt: r.CatCreated.Time,
			UpdatedAt: r.CatUpdated.Time,
		}
	}
	return p
}

func (r *Repository) ListPrompts() ([]models.Prompt, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.title, p.content, p.category_id, p.created_at, p.updated_at,
		       c.id, c.name, c.color, c.icon, c.created_at, c.updated_at
		FROM prompts p
		LEFT JOIN categories c ON p.category_id = c.id
		ORDER BY p.updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prompts []models.Prompt
	for rows.Next() {
		pr, err := scanPrompt(rows)
		if err != nil {
			return nil, err
		}
		prompts = append(prompts, promptCatFromRow(pr))
	}
	return prompts, rows.Err()
}

func (r *Repository) GetPrompt(id int64) (*models.Prompt, error) {
	row := r.db.QueryRow(`
		SELECT p.id, p.title, p.content, p.category_id, p.created_at, p.updated_at,
		       c.id, c.name, c.color, c.icon, c.created_at, c.updated_at
		FROM prompts p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = ?`, id)

	pr, err := scanPrompt(row)
	if err != nil {
		return nil, err
	}
	p := promptCatFromRow(pr)
	return &p, nil
}

func (r *Repository) CreatePrompt(p *models.Prompt) error {
	res, err := r.db.Exec("INSERT INTO prompts (title, content, category_id) VALUES (?, ?, ?)", p.Title, p.Content, nullableInt64(p.CategoryID))
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	p.ID = id
	return nil
}

func (r *Repository) UpdatePrompt(p *models.Prompt) error {
	_, err := r.db.Exec("UPDATE prompts SET title = ?, content = ?, category_id = ? WHERE id = ?", p.Title, p.Content, nullableInt64(p.CategoryID), p.ID)
	return err
}

func (r *Repository) DeletePrompt(id int64) error {
	_, err := r.db.Exec("DELETE FROM prompts WHERE id = ?", id)
	return err
}

// scanner matches sql.Row and sql.Rows
type scanner interface {
	Scan(dest ...any) error
}

func nullableInt64(v int64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}