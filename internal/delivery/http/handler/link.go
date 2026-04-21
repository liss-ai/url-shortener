package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type LinkService interface {
	CreateShortLink(ctx context.Context, originalURL string) (domain.Link, error)
	GetByCode(ctx context.Context, code string) (domain.Link, error)
}

type LinkHandler struct {
	service LinkService
}

func NewLinkHandler(service LinkService) *LinkHandler {
	return &LinkHandler{
		service: service,
	}
}

type createLinkRequest struct {
	URL string `json:"url"`
}

type createLinkResponse struct {
	ShortCode string `json:"short_code"`
}

func (h *LinkHandler) CreateLink(w http.ResponseWriter, r *http.Request) {
	var req createLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	link, err := h.service.CreateShortLink(r.Context(), req.URL)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyURL) || errors.Is(err, domain.ErrInvalidURL) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Error(w, "failed to create short link", http.StatusInternalServerError)
		return
	}

	resp := createLinkResponse{
		ShortCode: link.ShortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *LinkHandler) GetLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	code := vars["code"]

	link, err := h.service.GetByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyShortCode) || errors.Is(err, domain.ErrInvalidShortCode) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if errors.Is(err, domain.ErrLinkNotFound) {
			http.Error(w, "link not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to get link", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}
