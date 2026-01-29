package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRun_BasicOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<html><body><a href="/page1">Page 1</a></body></html>`)
		case "/page1":
			fmt.Fprint(w, `<html><body><p>End</p></body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"crawler", "-url", server.URL}
	err := run(args, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	output := stdout.String()
	expected := []string{
		fmt.Sprintf("- %s/", server.URL),
		fmt.Sprintf("  -> %s/page1", server.URL),
		fmt.Sprintf("- %s/page1", server.URL),
	}

	for _, exp := range expected {
		if !strings.Contains(output, exp) {
			t.Errorf("Output missing expected string: %s", exp)
		}
	}
}

func TestRun_MissingURL(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"crawler"}
	err := run(args, &stdout, &stderr)

	if err == nil {
		t.Error("Expected error when URL is missing, got nil")
	}

	output := stdout.String()
	if !strings.Contains(output, "Error: URL is required") {
		t.Errorf("Expected error message in stdout, got: %s", output)
	}
}

func TestRun_InvalidConcurrency(t *testing.T) {
	tests := []struct {
		name        string
		concurrency string
		wantErr     string
	}{
		{
			name:        "Too Low",
			concurrency: "0",
			wantErr:     "concurrency must be between 1 and 200",
		},
		{
			name:        "Too High",
			concurrency: "201",
			wantErr:     "concurrency must be between 1 and 200",
		},
		{
			name:        "Negative",
			concurrency: "-5",
			wantErr:     "concurrency must be between 1 and 200",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			args := []string{"crawler", "-url", "http://example.com", "-concurrency", tt.concurrency}
			err := run(args, &stdout, &stderr)

			if err == nil {
				t.Error("Expected error, got nil")
			} else if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Error = %v, want substring %v", err, tt.wantErr)
			}
		})
	}
}

func TestRun_InvalidURL(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"crawler", "-url", "ftp://example.com"}
	err := run(args, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "unsupported protocol scheme") {
		t.Errorf("Expected unsupported scheme error, got: %v", err)
	}
}

func TestRun_AddsScheme(t *testing.T) {

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"crawler", "-url", "domain.invalid"}
	err := run(args, &stdout, &stderr)

	if err == nil {
		t.Error("Expected error for unreachable domain, got nil")
	}
	// The error should NOT be about protocol scheme
	if strings.Contains(err.Error(), "unsupported protocol scheme") {
		t.Errorf("URL scheme was not added automatically: %v", err)
	}
}

func TestRun_MonitorFlag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Done</p></body></html>`)
	}))
	defer server.Close()

	t.Run("Enabled", func(t *testing.T) {
		var stdout bytes.Buffer
		var logBuf bytes.Buffer

		args := []string{"crawler", "-url", server.URL, "-monitor"}
		err := run(args, &stdout, &logBuf)
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}

		logs := logBuf.String()
		if !strings.Contains(logs, "max_goroutines") {
			t.Error("Expected logs to contain 'max_goroutines' when monitor is enabled")
		}
		if !strings.Contains(logs, "max_heap_mb") {
			t.Error("Expected logs to contain 'max_heap_mb' when monitor is enabled")
		}
	})

	t.Run("Disabled", func(t *testing.T) {
		var stdout bytes.Buffer
		var logBuf bytes.Buffer

		args := []string{"crawler", "-url", server.URL}
		err := run(args, &stdout, &logBuf)
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}

		logs := logBuf.String()
		if strings.Contains(logs, "max_goroutines") {
			t.Error("Expected logs NOT to contain 'max_goroutines' when monitor is disabled")
		}
	})
}

func TestRun_URLParseFailure(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// URL with control character should fail parsing immediately
	// \x7f is the DEL character, which is invalid in URLs
	args := []string{"crawler", "-url", "http://example.com/\x7f"}
	err := run(args, &stdout, &stderr)

	if err == nil {
		t.Error("Expected error for invalid URL syntax, got nil")
	}
	if !strings.Contains(err.Error(), "invalid URL") {
		t.Errorf("Expected 'invalid URL' error, got: %v", err)
	}
}
