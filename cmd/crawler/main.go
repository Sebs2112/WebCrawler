package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"web-crawler/internal/crawler"
	"web-crawler/internal/logger"
	"web-crawler/internal/monitor"
	"web-crawler/internal/scraper"
)

func main() {
	if err := run(os.Args, os.Stdout, os.Stdout); err != nil {
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, logWriter io.Writer) error {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stdout)

	urlFlag := flags.String("url", "", "The starting URL to crawl")
	concurrencyFlag := flags.Int("concurrency", 10, "Maximum number of concurrent requests")
	monitorFlag := flags.Bool("monitor", false, "Enable resource monitoring")

	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	startURL := *urlFlag
	if startURL == "" {
		if len(flags.Args()) > 0 {
			startURL = flags.Args()[0]
		} else {
			fmt.Fprintln(stdout, "Error: URL is required")
			fmt.Fprintln(stdout, "Usage: crawler -url <url> [options] or crawler <url>")
			flags.PrintDefaults()
			return fmt.Errorf("URL is required")
		}
	}

	startURL = strings.TrimSpace(startURL)
	parsedURL, err := url.Parse(startURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if parsedURL.Scheme == "" {
		startURL = "https://" + startURL
		if _, err := url.Parse(startURL); err != nil {
			return fmt.Errorf("invalid URL after adding scheme: %w", err)
		}
	} else if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("unsupported protocol scheme: %s", parsedURL.Scheme)
	}

	if *concurrencyFlag < 1 || *concurrencyFlag > 200 {
		return fmt.Errorf("concurrency must be between 1 and 200")
	}

	log := logger.NewWithWriter("cli-crawler", logWriter)

	scr := scraper.Scraper{
		Client:      &http.Client{Timeout: 10 * time.Second},
		MaxRetries:  3,
		BaseBackoff: 100 * time.Millisecond,
		Logger:      log,
	}

	c := crawler.NewCrawler(*concurrencyFlag, scr, log)

	var mon *monitor.Monitor
	if *monitorFlag {
		mon = monitor.New()
		mon.Start(100 * time.Millisecond)
	}

	log.Info("starting crawl", "url", startURL, "concurrency", *concurrencyFlag)
	startTime := time.Now()

	results, err := c.Crawl(startURL)
	if err != nil {
		log.Error("crawl failed", "error", err)
		return err
	}

	if len(results) == 0 {
		return fmt.Errorf("no pages found (check if the URL is reachable)")
	}

	duration := time.Since(startTime)

	fmt.Fprintf(stdout, "\nFound %d unique pages:\n", len(results))
	for url, links := range results {
		fmt.Fprintf(stdout, "- %s\n", url)
		for _, link := range links {
			fmt.Fprintf(stdout, "  -> %s\n", link)
		}
	}

	if *monitorFlag {
		stats := mon.Stop()

		log.Info("crawl completed",
			"pages_found", len(results),
			"duration", duration.String(),
			"max_goroutines", stats.MaxGoroutines,
			"max_heap_mb", monitor.BToMb(stats.MaxHeapAlloc),
			"max_sys_mb", monitor.BToMb(stats.MaxSys),
		)
	} else {
		log.Info("crawl completed",
			"pages_found", len(results),
			"duration", duration.String(),
		)
	}

	return nil
}
