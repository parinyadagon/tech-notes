package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type projectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) port.ProjectRepository {
	return &projectRepository{db: db}
}

func scanProject(rows interface {
	Scan(...any) error
}, p *domain.Project) error {
	var authorID sql.NullInt64
	var demoHref, status sql.NullString
	if err := rows.Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.Href, &demoHref, &p.Year, &status, &authorID, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return err
	}
	p.DemoHref = demoHref.String
	p.Status = status.String
	if authorID.Valid {
		uid := uint(authorID.Int64)
		p.AuthorID = &uid
	}
	return nil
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
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE status='published'`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count projects: %w", err)
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, slug, name, description, href, demo_href, year, status, author_id, created_at, updated_at FROM projects WHERE status='published' ORDER BY year DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p := &domain.Project{}
		if err := scanProject(rows, p); err != nil {
			return nil, 0, fmt.Errorf("scan project row: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate project rows: %w", err)
	}
	return projects, total, nil
}

func (r *projectRepository) ListSecure(ctx context.Context, page, limit int) ([]*domain.Project, int, error) {
	return r.listSecure(ctx, page, limit, nil)
}

func (r *projectRepository) ListSecureByAuthor(ctx context.Context, page, limit int, authorID uint) ([]*domain.Project, int, error) {
	return r.listSecure(ctx, page, limit, &authorID)
}

func (r *projectRepository) listSecure(ctx context.Context, page, limit int, authorID *uint) ([]*domain.Project, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	where := ""
	args := []interface{}{}
	limitPlaceholder := "$1"
	offsetPlaceholder := "$2"
	if authorID != nil {
		where = ` WHERE author_id=$1`
		args = append(args, *authorID)
		limitPlaceholder = "$2"
		offsetPlaceholder = "$3"
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count projects admin: %w", err)
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := r.db.QueryContext(ctx, `SELECT id, slug, name, description, href, demo_href, year, status, author_id, created_at, updated_at FROM projects`+where+` ORDER BY year DESC LIMIT `+limitPlaceholder+` OFFSET `+offsetPlaceholder, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list projects admin: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p := &domain.Project{}
		if err := scanProject(rows, p); err != nil {
			return nil, 0, fmt.Errorf("scan project row: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate project rows: %w", err)
	}
	return projects, total, nil
}

func (r *projectRepository) FindBySlug(ctx context.Context, slug string) (*domain.Project, error) {
	return r.findBySlug(ctx, slug, "", nil)
}

func (r *projectRepository) FindBySlugForAuthor(ctx context.Context, slug string, authorID uint) (*domain.Project, error) {
	return r.findBySlug(ctx, slug, "", &authorID)
}

func (r *projectRepository) FindPublishedBySlug(ctx context.Context, slug string) (*domain.Project, error) {
	return r.findBySlug(ctx, slug, "published", nil)
}

func (r *projectRepository) findBySlug(ctx context.Context, slug, status string, authorID *uint) (*domain.Project, error) {
	p := &domain.Project{}
	query := `SELECT id, slug, name, description, href, demo_href, year, status, author_id, created_at, updated_at FROM projects WHERE slug=$1`
	args := []interface{}{slug}
	if status != "" {
		query += fmt.Sprintf(` AND status=$%d`, len(args)+1)
		args = append(args, status)
	}
	if authorID != nil {
		query += fmt.Sprintf(` AND author_id=$%d`, len(args)+1)
		args = append(args, *authorID)
	}
	row := r.db.QueryRowContext(ctx, query, args...)
	if err := scanProject(row, p); err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}
	return p, nil
}

func (r *projectRepository) Create(ctx context.Context, project *domain.Project) error {
	err := insertAndAssignID(ctx, r.db, &project.ID,
		`INSERT INTO projects (slug, name, description, href, demo_href, year, status, author_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		project.Slug, project.Name, project.Description, project.Href, project.DemoHref, project.Year, project.Status, project.AuthorID,
	)
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}
	return nil
}

func (r *projectRepository) Update(ctx context.Context, project *domain.Project) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE projects SET name=$1, description=$2, href=$3, demo_href=$4, year=$5, status=$6, updated_at=NOW() WHERE id=$7`,
		project.Name, project.Description, project.Href, project.DemoHref, project.Year, project.Status, project.ID,
	)
	if err != nil {
		return fmt.Errorf("update project: %w", err)
	}
	return nil
}

func (r *projectRepository) Delete(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE slug=$1`, slug)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	return nil
}
