# Go Web Crawler

A high-performance, concurrent web crawler written in Go.

## Features

- **Concurrent Crawling**: fast crawling using multiple workers.
- **Polite**: Respects per-domain rate limiting and retries on failure.
- **Structured Logging**: JSON logging for easy parsing and analysis.
- **Resource Monitoring**: Optional tracking of memory and CPU usage.
- **CLI Interface**: Simple command-line usage.

## Installation

Ensure you have Go installed (1.24+ recommended).

```bash
cd web-crawler
go mod download
```
## Usage

Run the crawler directly using `go run`:

```bash
# Basic usage
go run ./cmd/crawler/main.go -url https://crawlme.monzo.com

# With custom concurrency (default 10)
go run ./cmd/crawler/main.go -url https://crawlme.monzo.com -concurrency 50

# With resource monitoring enabled
go run ./cmd/crawler/main.go -url https://monzo.com -monitor
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-url` | "" | **Required**. The starting URL to crawl. (Auto-adds `https://` if missing). |
| `-concurrency` | `10` | Maximum number of concurrent requests (Limit: 1-200). |
| `-monitor` | `false` | Enable memory and goroutine monitoring. |

## Testing

Run the full test suite (Unit + E2E):

```bash
go test ./...
```
