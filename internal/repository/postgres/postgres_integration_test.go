//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/liss-ai/url-shortener/internal/domain"
)

func TestRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/urlshorter?sslmode=disable"
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open returned error: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping returned error: %v", err)
	}

	repo := NewRepository(db)
	ctx := context.Background()

	uniqueSuffix := time.Now().UnixNano()
	link := domain.Link{
		ShortCode:   "ItgAbc123_",
		OriginalURL: "https://example.com/integration/" + time.Unix(0, uniqueSuffix).UTC().Format(time.RFC3339Nano),
	}

	if _, err := db.ExecContext(ctx, "delete from links where short_code = $1 or original_url = $2", link.ShortCode, link.OriginalURL); err != nil {
		t.Fatalf("cleanup before test failed: %v", err)
	}
	defer func() {
		_, _ = db.ExecContext(ctx, "delete from links where short_code = $1 or original_url = $2", link.ShortCode, link.OriginalURL)
	}()

	if err := repo.Save(ctx, link); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	gotByCode, err := repo.GetByCode(ctx, link.ShortCode)
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}
	if gotByCode != link {
		t.Fatalf("unexpected link from GetByCode: %+v", gotByCode)
	}

	gotByURL, err := repo.GetByURL(ctx, link.OriginalURL)
	if err != nil {
		t.Fatalf("GetByURL returned error: %v", err)
	}
	if gotByURL != link {
		t.Fatalf("unexpected link from GetByURL: %+v", gotByURL)
	}

	_, err = repo.GetByCode(ctx, "missing-code")
	if !errors.Is(err, domain.ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound, got %v", err)
	}
}
