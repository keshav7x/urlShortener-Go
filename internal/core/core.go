package core

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Keshav7x/shortLy/internal/service"
)

type URLHandlers struct {
	store *URLStore
}

func NewURLHandlers(store *URLStore) *URLHandlers {
	return &URLHandlers{
		store: store,
	}
}

func (h *URLHandlers) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("SHORTEN HANDLER:", r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	originalURL, err := service.CreateUrlHandler(w, r)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if originalURL == "" {
		http.Error(w, "Original URL not found", http.StatusBadRequest)
		return
	}

	code, err := service.GenerateCode(6)
	if err != nil || code == "" {
		http.Error(w, "Failed to generate short code", http.StatusInternalServerError)
		return
	}

	id, err := service.GenerateID()
	if err != nil {
		http.Error(w, "Failed to generate ID", http.StatusInternalServerError)
		return
	}

	newURL, err := NewURLDB(id, originalURL, code, time.Now())
	if err != nil {
		http.Error(w, "Failed to create URL", http.StatusBadRequest)
		return
	}

	if err := h.store.SaveURL(code, *newURL); err != nil {
		http.Error(w, "Failed to save URL", http.StatusInternalServerError)
		return
	}

	resp := struct {
		ShortenCode string `json:"shorten_code"`
		OriginalURL string `json:"original_url"`
	}{
		ShortenCode: newURL.ShortenCode,
		OriginalURL: newURL.OriginalURL,
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("Response encoding error:", err)
		return
	}
}

func (h *URLHandlers) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	entry, err := h.store.RetrieveURL(code)
	if err != nil {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(
		w,
		r,
		entry.OriginalURL,
		http.StatusFound,
	)
}
