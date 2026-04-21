package memory

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liss-ai/url-shortener/internal/domain"
)

func TestSaveAndGet(t *testing.T) {
	repo := MustNewRepository()
	link := domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com",
	}

	if err := repo.Save(context.Background(), link); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	gotByCode, err := repo.GetByCode(context.Background(), link.ShortCode)
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if gotByCode != link {
		t.Fatalf("unexpected link from GetByCode: %+v", gotByCode)
	}

	gotByURL, err := repo.GetByURL(context.Background(), link.OriginalURL)
	if err != nil {
		t.Fatalf("GetByURL returned error: %v", err)
	}

	if gotByURL != link {
		t.Fatalf("unexpected link from GetByURL: %+v", gotByURL)
	}
}

func TestGetReturnsErrLinkNotFound(t *testing.T) {
	repo := MustNewRepository()

	_, err := repo.GetByCode(context.Background(), "missing")
	if !errors.Is(err, domain.ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound, got %v", err)
	}

	_, err = repo.GetByURL(context.Background(), "https://missing.example")
	if !errors.Is(err, domain.ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound, got %v", err)
	}
}

func TestSaveReturnsErrShortCodeConflict(t *testing.T) {
	repo := MustNewRepository()

	if err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com/1",
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com/2",
	})
	if !errors.Is(err, domain.ErrShortCodeConflict) {
		t.Fatalf("expected ErrShortCodeConflict, got %v", err)
	}
}

func TestSaveReturnsErrOriginalURLConflict(t *testing.T) {
	repo := MustNewRepository()

	if err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com/1",
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "xyz987qwer",
		OriginalURL: "https://example.com/1",
	})
	if !errors.Is(err, domain.ErrOriginalURLConflict) {
		t.Fatalf("expected ErrOriginalURLConflict, got %v", err)
	}
}

func TestDumpAndLoad(t *testing.T) {
	repo := MustNewRepository()
	link := domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com",
	}

	if err := repo.Save(context.Background(), link); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "memory-dump.json")
	if err := repo.DumpToFile(path); err != nil {
		t.Fatalf("DumpToFile returned error: %v", err)
	}

	restored := MustNewRepository()
	if err := restored.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile returned error: %v", err)
	}

	got, err := restored.GetByCode(context.Background(), link.ShortCode)
	if err != nil {
		t.Fatalf("GetByCode returned error after restore: %v", err)
	}

	if got != link {
		t.Fatalf("unexpected restored link: %+v", got)
	}
}

func TestNewRepositoryWithDumpLoadsExistingSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory-dump.json")

	repo := MustNewRepository()
	link := domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com",
	}
	if err := repo.Save(context.Background(), link); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := repo.DumpToFile(path); err != nil {
		t.Fatalf("DumpToFile returned error: %v", err)
	}

	loaded, err := NewRepository(WithDump(path))
	if err != nil {
		t.Fatalf("NewRepository with WithDump returned error: %v", err)
	}

	got, err := loaded.GetByCode(context.Background(), link.ShortCode)
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if got != link {
		t.Fatalf("unexpected loaded link: %+v", got)
	}
}

func TestNewRepositoryWithDumpIgnoresMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	repo, err := NewRepository(WithDump(path))
	if err != nil {
		t.Fatalf("NewRepository with WithDump returned error: %v", err)
	}

	if repo == nil {
		t.Fatal("expected repository instance")
	}
}

func TestStartAutoDumpCreatesDumpFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory-dump.json")

	repo, err := NewRepository(WithDump(path))
	if err != nil {
		t.Fatalf("NewRepository with WithDump returned error: %v", err)
	}

	if err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123def_",
		OriginalURL: "https://example.com",
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo.StartAutoDump(ctx, 10*time.Millisecond, func(err error) {
		t.Fatalf("unexpected auto dump error: %v", err)
	})

	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			cancel()
			time.Sleep(20 * time.Millisecond)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	t.Fatal("expected dump file to be created")
}
