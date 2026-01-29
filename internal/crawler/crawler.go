package crawler

import (
	"sync"
	"web-crawler/internal/extractor"
	"web-crawler/internal/logger"
)

type Scraper interface {
	GetHTML(url string) ([]byte, error)
}

type Crawler struct {
	scraper        Scraper
	maxConcurrency int
	logger         *logger.Logger
}

func NewCrawler(maxConcurrency int, s Scraper, l *logger.Logger) *Crawler {
	if l == nil {
		l = logger.New("crawler")
	}
	return &Crawler{
		scraper:        s,
		maxConcurrency: maxConcurrency,
		logger:         l,
	}
}

func (c *Crawler) Crawl(startURL string) (map[string][]string, error) {
	c.logger.Info("starting crawl", "url", startURL)

	var visited sync.Map
	var results sync.Map
	var wg sync.WaitGroup

	sem := make(chan struct{}, c.maxConcurrency)

	visited.Store(startURL, true)

	wg.Add(1)
	go c.crawlRecursive(startURL, &visited, &results, &wg, sem)

	wg.Wait()

	finalResults := make(map[string][]string)
	results.Range(func(key, value interface{}) bool {
		finalResults[key.(string)] = value.([]string)
		return true
	})

	return finalResults, nil
}

func (c *Crawler) crawlRecursive(url string, visited *sync.Map, results *sync.Map, wg *sync.WaitGroup, sem chan struct{}) {
	defer wg.Done()

	sem <- struct{}{}
	defer func() { <-sem }()

	c.logger.Debug("visiting", "url", url)

	htmlBytes, err := c.scraper.GetHTML(url)
	if err != nil {
		c.logger.Error("failed to fetch page", "url", url, "error", err)
		visited.Store(url, false)
		return
	}

	links, err := extractor.ExtractLinks(htmlBytes, url)
	if err != nil {
		return
	}

	results.Store(url, links)

	for _, link := range links {
		if _, loaded := visited.LoadOrStore(link, true); !loaded {
			wg.Add(1)
			go c.crawlRecursive(link, visited, results, wg, sem)
		}
	}
}
