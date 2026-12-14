# shortLy

A small URL shortener written in Go. It exposes an HTTP API that accepts a long URL and returns a short code backed by an in-memory store.

> Status: work in progress. URLs are kept in memory, so all data is lost when the server restarts.

## Features

- `POST /shorten` — shorten a URL and generate a short code
- `GET /` — welcome endpoint
- Cryptographically random short codes and IDs
- Thread-safe in-memory URL store
- Structured error values for not-found, invalid-URL, and duplicate-code cases

## Project structure

```
cmd/main.go                  HTTP server and route registration
internal/core/core.go        HTTP handlers / request orchestration
internal/core/inMemoryDb.go  URL model and in-memory store
internal/errors/error.go     Sentinel error values
internal/service/            Input parsing and code/ID generation
```

## Getting started

### Prerequisites

- Go 1.27 or newer

### Run locally

```bash
git clone https://github.com/keshav7x/urlShortener-Go.git
cd urlShortener-Go
go run ./cmd
```

The server listens on port `8080`.

## Usage

Shorten a URL:

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/a/very/long/path"}'
```

Welcome endpoint:

```bash
curl http://localhost:8080/
```

## License

MIT
