package core

import (
	"fmt"
	"sync"
	"time"

	"github.com/Keshav7x/shortLy/internal/errors"
)

type URLDB struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"originalUrl"`
	ShortenCode  string    `json:"shortenCode"`
	CreationDate time.Time `json:"creationDate"`
}

type URLStore struct {
	mu   sync.RWMutex
	urls map[string]URLDB
}

func NewURLDB(id, originalURL, shortenCode string, creationDate time.Time) (*URLDB, error) {
	if originalURL == "" {
		return nil, fmt.Errorf("empty input: %w", errors.ErrInvalidURL)
	}

	if shortenCode == "" {
		return nil, fmt.Errorf("empty short code")
	}

	newURL := URLDB{
		ID:           id,
		OriginalURL:  originalURL,
		ShortenCode:  shortenCode,
		CreationDate: creationDate,
	}

	return &newURL, nil
}

func NewURLStore() *URLStore {
	return &URLStore{
		urls: make(map[string]URLDB),
	}
}

func (u *URLStore) SaveURL(code string, url URLDB) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if _, exists := u.urls[code]; exists {
		return fmt.Errorf("code %q: %w", code, errors.ErrShortCodeTaken)
	}

	u.urls[code] = url

	return nil
}

func (u *URLStore) RetrieveURL(code string) (URLDB, error) {
	if code == "" {
		return URLDB{}, errors.ErrURLNotFound
	}

	u.mu.RLock()
	defer u.mu.RUnlock()

	entry, exists := u.urls[code]
	if !exists {
		return URLDB{}, fmt.Errorf("code %q: %w", code, errors.ErrURLNotFound)
	}

	return entry, nil
}
