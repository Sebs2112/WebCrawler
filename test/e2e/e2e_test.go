package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"
	"web-crawler/internal/crawler"
	"web-crawler/internal/logger"
	"web-crawler/internal/scraper"
)

func TestE2E_CrawlSite(t *testing.T) {
	mux := http.NewServeMux()

	// Page structure:
	// / -> /page1, /page2
	// /page1 -> /page2, /page3
	// /page2 -> / (cycle)
	// /page3 -> (dead end)
	// /external -> links to external site (should be filtered)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		absoluteLink := fmt.Sprintf("http://%s/absolute", r.Host)

		fmt.Fprintf(w, `<html><body>
			<a href="/page1">Page 1</a>
			<a href="/page2">Page 2</a>
			<a href="/params?id=123">Params</a>
			<a href="/fragment#section1">Fragment</a>
			<a href="%s">Absolute Self</a>
			<a href="/duplicate">Duplicate 1</a>
			<a href="/duplicate">Duplicate 2</a>
			<a href="http://example.com">External</a>
		</body></html>`, absoluteLink)
	})

	mux.HandleFunc("/page1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body>
			<a href="/page2">Page 2</a>
			<a href="/page3">Page 3</a>
		</body></html>`)
	})

	mux.HandleFunc("/page2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body>
			<a href="/">Home</a>
		</body></html>`)
	})

	mux.HandleFunc("/page3", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body>
			<p>No links here</p>
		</body></html>`)
	})

	mux.HandleFunc("/params", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Params Page</p></body></html>`)
	})

	mux.HandleFunc("/fragment", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Fragment Page</p></body></html>`)
	})

	mux.HandleFunc("/absolute", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Absolute Page</p></body></html>`)
	})

	mux.HandleFunc("/duplicate", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Duplicate Page</p></body></html>`)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	scr := scraper.Scraper{
		Client:      &http.Client{Timeout: 2 * time.Second},
		MaxRetries:  2,
		BaseBackoff: 10 * time.Millisecond,
	}
	c := crawler.NewCrawler(5, scr, logger.NewDiscard())

	results, err := c.Crawl(server.URL + "/")
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	expected := map[string][]string{
		server.URL + "/": {
			server.URL + "/page1",
			server.URL + "/page2",
			server.URL + "/params?id=123",
			server.URL + "/fragment",
			server.URL + "/absolute",
			server.URL + "/duplicate",
		},
		server.URL + "/page1": {
			server.URL + "/page2",
			server.URL + "/page3",
		},
		server.URL + "/page2": {
			server.URL + "/",
		},
		server.URL + "/page3":         nil,
		server.URL + "/params?id=123": nil,
		server.URL + "/fragment":      nil,
		server.URL + "/absolute":      nil,
		server.URL + "/duplicate":     nil,
	}

	if len(results) != len(expected) {
		t.Errorf("Expected %d pages, got %d", len(expected), len(results))
		t.Errorf("Got: %v", results)
		t.Errorf("Want: %v", expected)
		return
	}

	for url, links := range expected {
		gotLinks, ok := results[url]
		if !ok {
			t.Errorf("Expected URL %s not found", url)
			continue
		}
		sort.Strings(gotLinks)
		sort.Strings(links)

		if len(gotLinks) != len(links) {
			t.Errorf("For URL %s: expected %d links, got %d", url, len(links), len(gotLinks))
			t.Errorf("Got: %v", gotLinks)
			t.Errorf("Want: %v", links)
			continue
		}

		for i := range links {
			if gotLinks[i] != links[i] {
				t.Errorf("For URL %s: expected link %s, got %s", url, links[i], gotLinks[i])
			}
		}
	}
}
