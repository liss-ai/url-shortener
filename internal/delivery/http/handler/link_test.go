package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type fakeService struct {
	createShortLinkFn func(ctx context.Context, originalURL string) (domain.Link, error)
	getByCodeFn       func(ctx context.Context, code string) (domain.Link, error)
}

func (f fakeService) CreateShortLink(ctx context.Context, originalURL string) (domain.Link, error) {
	return f.createShortLinkFn(ctx, originalURL)
}

func (f fakeService) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	return f.getByCodeFn(ctx, code)
}

func TestCreateLinkSuccess(t *testing.T) {
	h := NewLinkHandler(fakeService{
		createShortLinkFn: func(ctx context.Context, originalURL string) (domain.Link, error) {
			return domain.Link{ShortCode: "abc123defg", OriginalURL: originalURL}, nil
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateLink(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp createLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.ShortCode) != 10 {
		t.Fatalf("unexpected short code length: %d", len(resp.ShortCode))
	}
}

func TestCreateLinkWithEmptyURLReturnsBadRequest(t *testing.T) {
	h := NewLinkHandler(fakeService{
		createShortLinkFn: func(ctx context.Context, originalURL string) (domain.Link, error) {
			return domain.Link{}, domain.ErrEmptyURL
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"   "}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateLinkWithInvalidURLReturnsBadRequest(t *testing.T) {
	h := NewLinkHandler(fakeService{
		createShortLinkFn: func(ctx context.Context, originalURL string) (domain.Link, error) {
			return domain.Link{}, domain.ErrInvalidURL
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetLinkRedirectsToOriginalURL(t *testing.T) {
	h := NewLinkHandler(fakeService{
		createShortLinkFn: func(ctx context.Context, originalURL string) (domain.Link, error) {
			return domain.Link{}, nil
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{ShortCode: code, OriginalURL: "https://example.com"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	req = mux.SetURLVars(req, map[string]string{"code": "abc123"})
	w := httptest.NewRecorder()

	h.GetLink(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d", http.StatusFound, w.Code)
	}

	if location := w.Header().Get("Location"); location != "https://example.com" {
		t.Fatalf("unexpected redirect location: %s", location)
	}
}

func TestGetLinkWithInvalidShortCodeReturnsBadRequest(t *testing.T) {
	h := NewLinkHandler(fakeService{
		createShortLinkFn: func(ctx context.Context, originalURL string) (domain.Link, error) {
			return domain.Link{}, nil
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrInvalidShortCode
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"code": "invalid"})
	w := httptest.NewRecorder()

	h.GetLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
