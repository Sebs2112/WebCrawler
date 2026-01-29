package scraper

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
	"web-crawler/internal/logger"
)

type Scraper struct {
	Client      *http.Client
	MaxRetries  int
	BaseBackoff time.Duration
	Logger      *logger.Logger
}

var retryableStatus = map[int]bool{
	http.StatusRequestTimeout:      true, // 408
	http.StatusInternalServerError: true, // 500
	http.StatusBadGateway:          true, // 502
	http.StatusServiceUnavailable:  true, // 503
	http.StatusGatewayTimeout:      true, // 504
	http.StatusTooManyRequests:     true, // 429
}

func (s Scraper) GetHTML(rawURL string) ([]byte, error) {
	log := s.Logger
	if log == nil {
		log = logger.New("scraper")
	}

	var lastErr error

	for attempt := 0; attempt <= s.MaxRetries; attempt++ {
		htmlBytes, err := s.tryOnceHTML(rawURL)
		if err == nil {
			return htmlBytes, nil
		}
		lastErr = err

		if isPermanentError(err) {
			log.Warn("permanent error fetching URL", "url", rawURL, "error", err)
			return nil, err
		}

		if attempt < s.MaxRetries {
			base := float64(s.BaseBackoff * (1 << attempt))
			// Jitter: random between 0.5x and 1.5x
			jitter := base * (0.5 + rand.Float64())

			log.Info("retrying fetch", "url", rawURL, "attempt", attempt+1, "backoff", time.Duration(jitter))
			time.Sleep(time.Duration(jitter))
		}
	}

	log.Error("failed to fetch HTML after retries", "url", rawURL, "error", lastErr)
	return nil, lastErr
}

func (s Scraper) tryOnceHTML(rawURL string) ([]byte, error) {
	resp, err := s.Client.Get(rawURL)
	if err != nil {
		return nil, err //
	}
	defer resp.Body.Close()

	if retryableStatus[resp.StatusCode] {
		return nil, fmt.Errorf("temporary HTTP error %d", resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &permanentError{fmt.Errorf("HTTP error %d", resp.StatusCode)}
	}

	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "text/html") {
		return nil, &permanentError{fmt.Errorf("non-HTML content type: %s", ct)}
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &permanentError{fmt.Errorf("failed to read body: %v", err)}
	}
	return bodyBytes, nil
}

type permanentError struct {
	err error
}

func (e *permanentError) Error() string {
	return e.err.Error()
}

func isPermanentError(err error) bool {
	_, ok := err.(*permanentError)
	return ok
}
