package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type projectRepository struct{ db *sql.DB }

func NewProjectRepository(db *sql.DB) port.ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) List(ctx context.Context, page, limit int) ([]*domain.Project, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, description, href, year, author_id, created_at, updated_at FROM projects ORDER BY year DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p := &domain.Project{}
		var authorID sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Href, &p.Year, &authorID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		if authorID.Valid {
			uid := uint(authorID.Int64)
			p.AuthorID = &uid
		}
		projects = append(projects, p)
	}
	return projects, total, rows.Err()
}

func (r *projectRepository) FindByName(ctx context.Context, name string) (*domain.Project, error) {
	p := &domain.Project{}
	var authorID sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, description, href, year, author_id, created_at, updated_at FROM projects WHERE name=?`, name,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Href, &p.Year, &authorID, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}
	if authorID.Valid {
		uid := uint(authorID.Int64)
		p.AuthorID = &uid
	}
	return p, nil
}

func (r *projectRepository) Create(ctx context.Context, project *domain.Project) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO projects (name, description, href, year, author_id) VALUES (?, ?, ?, ?, ?)`,
		project.Name, project.Description, project.Href, project.Year, project.AuthorID,
	)
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}
	id, _ := res.LastInsertId()
	project.ID = uint(id)
	return nil
}

func (r *projectRepository) Update(ctx context.Context, project *domain.Project) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE projects SET description=?, href=?, year=?, updated_at=NOW() WHERE id=?`,
		project.Description, project.Href, project.Year, project.ID,
	)
	return err
}

func (r *projectRepository) Delete(ctx context.Context, name string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE name=?`, name)
	return err
}
