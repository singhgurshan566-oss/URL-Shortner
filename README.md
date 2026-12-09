# URL Shortener (Go)

A lightweight, thread-safe in-memory URL shortener built with Go's standard library (
et/http, crypto/rand, sync.RWMutex).

## Features

- **Shorten URLs** (POST /shorten) â€” validates http/https URLs and generates a random 6-character Base62 short code
- **Redirect** (GET /{code}) â€” redirects to the original URL (302 Found) and increments the click counter
- **Click Stats** (GET /stats/{code}) â€” returns the original URL and total click count as JSON
- **Thread-Safe Store** â€” protects concurrent map reads and writes with sync.RWMutex

## Project Structure

```text
.
â”œâ”€â”€ url.go        # HTTP handlers, Base62 code generator, and in-memory store
â”œâ”€â”€ go.mod        # Go module definition
â”œâ”€â”€ .gitignore    # Git ignore rules
â””â”€â”€ README.md     # Project documentation
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.27.0 (or compatible Go toolchain)

## Run Locally

```bash
go run .
```

The server starts on http://localhost:8080.

## API Usage

### 1. Shorten a URL

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

Response (201 Created):

```json
{
  "short_url": "http://localhost:8080/aB3xY9"
}
```

### 2. Redirect to Original URL

```bash
curl -i http://localhost:8080/aB3xY9
```

### 3. Check Link Stats

```bash
curl http://localhost:8080/stats/aB3xY9
```

Response (200 OK):

```json
{
  "original": "https://example.com",
  "clicks": 1
}
```
