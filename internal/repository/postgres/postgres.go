package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/liss-ai/url-shortener/internal/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, link domain.Link) error {
	const query = `
		insert into links (short_code, original_url)
		values ($1, $2)
	`

	_, err := r.db.ExecContext(ctx, query, link.ShortCode, link.OriginalURL)
	return mapSaveError(err)
}

func mapSaveError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "original_url"):
			return domain.ErrOriginalURLConflict
		case strings.Contains(pgErr.ConstraintName, "short_code"), strings.Contains(pgErr.ConstraintName, "pkey"):
			return domain.ErrShortCodeConflict
		}
	}

	return err
}

func (r *Repository) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	const query = `
		select short_code, original_url
		from links
		where short_code = $1
	`

	var link domain.Link
	err := r.db.QueryRowContext(ctx, query, code).Scan(&link.ShortCode, &link.OriginalURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Link{}, domain.ErrLinkNotFound
		}

		return domain.Link{}, err
	}

	return link, nil
}

func (r *Repository) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	const query = `
		select short_code, original_url
		from links
		where original_url = $1
	`

	var link domain.Link
	err := r.db.QueryRowContext(ctx, query, url).Scan(&link.ShortCode, &link.OriginalURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Link{}, domain.ErrLinkNotFound
		}

		return domain.Link{}, err
	}

	return link, nil
}
