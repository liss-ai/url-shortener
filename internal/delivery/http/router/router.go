package router

import (
	"net/http"

	"github.com/liss-ai/url-shortener/internal/delivery/http/handler"

	"github.com/gorilla/mux"
)

func NewRouter(linkHandler *handler.LinkHandler) http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/links", linkHandler.CreateLink).Methods(http.MethodPost)
	r.HandleFunc("/{code}", linkHandler.GetLink).Methods(http.MethodGet)

	return r
}
