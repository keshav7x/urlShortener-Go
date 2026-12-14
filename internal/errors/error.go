package errors

import "errors"

var (
	ErrURLNotFound    = errors.New("short URL not found")
	ErrInvalidURL     = errors.New("invalid URL format")
	ErrShortCodeTaken = errors.New("short code already exists")
)
