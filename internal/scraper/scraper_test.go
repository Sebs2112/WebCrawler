package scraper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newScraper() Scraper {
	return Scraper{
		Client:      &http.Client{Timeout: 1 * time.Second},
		MaxRetries:  3,
		BaseBackoff: 10 * time.Millisecond,
	}
}

func TestScraper_ValidHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<a href="/x">test</a>`))
	}))
	defer srv.Close()

	s := newScraper()
	html, err := s.GetHTML(srv.URL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []byte(`<a href="/x">test</a>`)
	if string(html) != string(expected) {
		t.Fatalf("expected HTML %q, got %q", expected, html)
	}
}

func TestScraper_NonHTMLContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"msg":"hi"}`))
	}))
	defer srv.Close()

	s := newScraper()
	_, err := s.GetHTML(srv.URL)
	if err == nil {
		t.Fatal("expected error for non-html content")
	}
}

func TestScraper_RetriesRetryableStatus(t *testing.T) {
	retryableCodes := []int{
		http.StatusRequestTimeout,      // 408
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout,      // 504
		http.StatusTooManyRequests,     // 429
	}
	for _, code := range retryableCodes {
		t.Run(fmt.Sprintf("retryable_%d", code), func(t *testing.T) {
			var callCount int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				callCount++
				if callCount <= 2 {
					w.WriteHeader(code)
					return
				}
				w.Header().Set("Content-Type", "text/html")
				w.Write([]byte(`<a href="/x">test</a>`))
			}))
			defer srv.Close()

			s := newScraper()
			html, err := s.GetHTML(srv.URL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			expected := []byte(`<a href="/x">test</a>`)
			if string(html) != string(expected) {
				t.Fatalf("expected HTML %q, got %q", expected, html)
			}
			if callCount != 3 {
				t.Fatalf("expected 3 calls (2 retries), got %d", callCount)
			}
		})
	}
}

func TestScraper_NoRetryOnPermanentError(t *testing.T) {
	var callCount int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusNotFound) // 404
	}))
	defer srv.Close()

	s := newScraper()
	_, err := s.GetHTML(srv.URL)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	if callCount != 1 {
		t.Fatalf("expected 1 call for permanent error, got %d", callCount)
	}
}

func TestScraper_NetworkFailure(t *testing.T) {
	s := newScraper()
	// Start a server and close it to simulate a network failure
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	srv.Close()
	url := srv.URL
	start := time.Now()
	_, err := s.GetHTML(url)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected error for network failure")
	}
	// Should retry MaxRetries times, so total time should be at least (MaxRetries * BaseBackoff)
	minExpected := s.BaseBackoff * time.Duration(s.MaxRetries)
	if elapsed < minExpected {
		t.Fatalf("expected at least %v of retries, got %v", minExpected, elapsed)
	}
}

func TestScraper_BodyReadError(t *testing.T) {
	// Create a server that sends a Content-Length header but closes the connection early
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Length", "100") // Lie about length
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("short"))
		// Close connection immediately to cause io.UnexpectedEOF or similar
	}))
	defer srv.Close()

	s := newScraper()
	_, err := s.GetHTML(srv.URL)

	if err == nil {
		t.Fatal("expected error when body read fails")
	}

	if !isPermanentError(err) {
		t.Errorf("expected permanent error, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "failed to read body") && !strings.Contains(err.Error(), "unexpected EOF") {
		t.Errorf("expected 'failed to read body' error, got: %v", err)
	}
}
