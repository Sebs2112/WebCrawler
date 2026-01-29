package crawler

import (
	"errors"
	"sort"
	"testing"
	"time"
	"web-crawler/internal/logger"
)

type MockScraper struct {
	pages map[string]string
}

func (m *MockScraper) GetHTML(url string) ([]byte, error) {
	if content, ok := m.pages[url]; ok {
		return []byte(content), nil
	}
	return nil, errors.New("404 Not Found")
}

type DelayedScraper struct {
	delegate Scraper
	delay    time.Duration
}

func (d *DelayedScraper) GetHTML(url string) ([]byte, error) {
	time.Sleep(d.delay)
	return d.delegate.GetHTML(url)
}

func TestCrawl_Basic(t *testing.T) {
	scraper := &MockScraper{
		pages: map[string]string{
			"http://example.com":       `<html><body><a href="http://example.com/page1">link</a></body></html>`,
			"http://example.com/page1": `<html><body><p>End</p></body></html>`,
		},
	}

	crawler := NewCrawler(1, scraper, logger.NewDiscard())
	results, err := crawler.Crawl("http://example.com")
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	expected := map[string][]string{
		"http://example.com":       {"http://example.com/page1"},
		"http://example.com/page1": nil,
	}

	if len(results) != len(expected) {
		t.Errorf("Expected %d results, got %d", len(expected), len(results))
	}

	for url, links := range expected {
		gotLinks, ok := results[url]
		if !ok {
			t.Errorf("Expected URL %s not found", url)
			continue
		}
		if len(gotLinks) != len(links) {
			t.Errorf("For URL %s: expected %d links, got %d", url, len(links), len(gotLinks))
		}

		sort.Strings(gotLinks)
		sort.Strings(links)
		for i := range links {
			if gotLinks[i] != links[i] {
				t.Errorf("For URL %s: expected link %s, got %s", url, links[i], gotLinks[i])
			}
		}
	}
}

func TestCrawl_Cycle(t *testing.T) {
	scraper := &MockScraper{
		pages: map[string]string{
			"http://cycle.com":       `<html><body><a href="http://cycle.com/page1">link</a></body></html>`,
			"http://cycle.com/page1": `<html><body><a href="http://cycle.com">back</a></body></html>`,
		},
	}

	crawler := NewCrawler(2, scraper, logger.NewDiscard())
	results, err := crawler.Crawl("http://cycle.com")
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	expected := map[string][]string{
		"http://cycle.com":       {"http://cycle.com/page1"},
		"http://cycle.com/page1": {"http://cycle.com"},
	}

	if len(results) != len(expected) {
		t.Errorf("Expected %d results, got %d", len(expected), len(results))
	}
}

func TestCrawl_ExternalLinks(t *testing.T) {
	scraper := &MockScraper{
		pages: map[string]string{
			"http://local.com": `<html><body>
				<a href="http://local.com/page1">local</a>
				<a href="http://external.com">external</a>
			</body></html>`,
			"http://local.com/page1": `<html><body></body></html>`,
			"http://external.com":    `<html><body></body></html>`,
		},
	}

	crawler := NewCrawler(1, scraper, logger.NewDiscard())
	results, err := crawler.Crawl("http://local.com")
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	expected := map[string][]string{
		"http://local.com":       {"http://local.com/page1"},
		"http://local.com/page1": nil,
	}

	if len(results) != len(expected) {
		t.Errorf("Expected %d results, got %d: %v", len(expected), len(results), results)
	}
}

func TestCrawl_ErrorHandling(t *testing.T) {
	scraper := &MockScraper{
		pages: map[string]string{
			"http://error.com": `<html><body><a href="http://error.com/missing">broken link</a></body></html>`,
		},
	}

	crawler := NewCrawler(1, scraper, logger.NewDiscard())
	results, err := crawler.Crawl("http://error.com")
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	expected := map[string][]string{
		"http://error.com": {"http://error.com/missing"},
	}

	if len(results) != len(expected) {
		t.Errorf("Expected %d results, got %d", len(expected), len(results))
	}
	if _, ok := results["http://error.com"]; !ok {
		t.Errorf("Expected http://error.com in results")
	}
}

func TestCrawl_Concurrency(t *testing.T) {
	pages := map[string]string{
		"http://star.com": `<html><body>
			<a href="http://star.com/p1">p1</a>
			<a href="http://star.com/p2">p2</a>
			<a href="http://star.com/p3">p3</a>
			<a href="http://star.com/p4">p4</a>
			<a href="http://star.com/p5">p5</a>
		</body></html>`,
		"http://star.com/p1": `<html><body></body></html>`,
		"http://star.com/p2": `<html><body></body></html>`,
		"http://star.com/p3": `<html><body></body></html>`,
		"http://star.com/p4": `<html><body></body></html>`,
		"http://star.com/p5": `<html><body></body></html>`,
	}

	baseScraper := &MockScraper{pages: pages}
	delay := 50 * time.Millisecond
	scraper := &DelayedScraper{delegate: baseScraper, delay: delay}

	// Test 1: Sequential (Concurrency = 1)
	// Expected time: ~6 * 50ms = 300ms
	startSeq := time.Now()
	cSeq := NewCrawler(1, scraper, logger.NewDiscard())
	_, err := cSeq.Crawl("http://star.com")
	if err != nil {
		t.Fatalf("Sequential crawl failed: %v", err)
	}
	durationSeq := time.Since(startSeq)

	// Test 2: Parallel (Concurrency = 5)
	// Expected time: 50ms (root) + 50ms (children in parallel) = 100ms
	startPar := time.Now()
	cPar := NewCrawler(5, scraper, logger.NewDiscard())
	_, err = cPar.Crawl("http://star.com")
	if err != nil {
		t.Fatalf("Parallel crawl failed: %v", err)
	}
	durationPar := time.Since(startPar)

	t.Logf("Sequential duration: %v", durationSeq)
	t.Logf("Parallel duration: %v", durationPar)

	// Verify that parallel is significantly faster
	// We expect parallel to be at least 2x faster in this scenario
	if durationSeq < durationPar*2 {
		t.Errorf("Expected parallel execution to be significantly faster. Seq: %v, Par: %v", durationSeq, durationPar)
	}
}
