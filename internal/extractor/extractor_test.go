package extractor

import (
	"net/url"
	"strings"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	html := []byte(` 
	<html>
	  <body>
	    <a href="/foo">foo</a>
	    <a href="https://example.com/bar">bar</a>
	    <a href="https://other.com/baz">baz</a>
	    <a href="/foo">foo-dup</a>
		<a herf="/foo/">trailing-slash</a>
	    <a href="http://example.com/qux">qux</a>
	    <a href="//example.com/rel">rel</a>
	    <a href="mailto:someone@example.com">mail</a>
	    <a href="javascript:void(0)">js</a>
	  </body>
	</html>
	`)

	base := "https://example.com/base"

	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]struct{}{
		"https://example.com/foo": {},
		"https://example.com/bar": {},
		"http://example.com/qux":  {},
		"https://example.com/rel": {},
	}

	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}

	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_InvalidBaseURL(t *testing.T) {
	html := []byte(`<a href="/foo">foo</a>`)
	_, err := ExtractLinks(html, ":bad-url")
	if err == nil {
		t.Fatal("expected error for invalid baseURL")
	}
}

func TestExtractLinks_InvalidHref(t *testing.T) {
	html := []byte(`<a href=":bad-href">bad</a>`)
	links, err := ExtractLinks(html, "https://example.com/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(links) != 0 {
		t.Fatalf("expected 0 links, got %d: %v", len(links), links)
	}
}

func TestExtractLinks_NonHttpSchemes(t *testing.T) {
	html := []byte(`
	  <a href="mailto:someone@example.com">mail</a>
	  <a href="javascript:void(0)">js</a>
	  <a href="ftp://example.com/file">ftp</a>
	`)
	links, err := ExtractLinks(html, "https://example.com/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(links) != 0 {
		t.Fatalf("expected 0 links, got %d: %v", len(links), links)
	}
}

func TestExtractLinks_PortNormalization(t *testing.T) {
	html := []byte(`
	  <a href="https://example.com:443/foo">foo</a>
	  <a href="https://example.com/foo2">foo2</a>
	  <a href="http://example.com:80/bar">bar</a>
	  <a href="http://example.com/bar2">bar2</a>
	  <a href="https://example.com:444/other">other</a>
	`)

	base := "https://example.com/base"

	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]struct{}{
		"https://example.com/foo":  {},
		"https://example.com/foo2": {},
		"http://example.com/bar":   {},
		"http://example.com/bar2":  {},
		// https://example.com:444/other is excluded because it doesn't match the base host (example.com)
	}

	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}

	for _, l := range links {
		u, err := url.Parse(l)
		if err != nil {
			t.Fatalf("invalid URL: %s", l)
		}

		if strings.Contains(u.Host, ":") {
			t.Errorf("host should not contain port: %s", l)
		}
	}
}

func TestExtractLinks_NonDefaultPort(t *testing.T) {
	html := []byte(`
      <a href="/foo">foo</a>
      <a href="http://example.com:8080/bar">bar</a>
      <a href="http://example.com/baz">baz</a>
    `)

	base := "http://example.com:8080/start"

	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]struct{}{
		"http://example.com:8080/foo": {},
		"http://example.com:8080/bar": {},
		// baz is excluded because example.com != example.com:8080
	}

	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}

	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_BrokenHTML(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a href="/foo">foo</a>
	    <div>
	      <p>This is a paragraph
	    </div>
	    <a href="/bar">bar</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/foo": {},
		"https://example.com/bar": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_EmptyAndMissingHref(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a href="">empty</a>
	    <a>missing</a>
	    <a href>no-value</a>
	    <a href="/foo">foo</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/foo": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_HrefWhitespaceAndNewlines(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a   href="   /foo   ">foo</a>
	    <a href="
   /bar
">bar</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/foo": {},
		"https://example.com/bar": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_Fragments(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a href="/foo#section">foo</a>
	    <a href="/foo#other">foo2</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/foo": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

func TestExtractLinks_QueryStrings(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a href="/page?id=123">q</a>
	    <a href="/page?id=456&sort=asc">q2</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/page?id=123":          {},
		"https://example.com/page?id=456&sort=asc": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}

// Browser picks first
func TestExtractLinks_MultipleHrefAttributes(t *testing.T) {
	html := []byte(`
	<html>
	  <body>
	    <a href="/a" href="/b">weird</a>
	  </body>
	</html>
	`)
	base := "https://example.com/base"
	links, err := ExtractLinks(html, base)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]struct{}{
		"https://example.com/a": {},
	}
	if len(links) != len(want) {
		t.Fatalf("expected %d links, got %d: %v", len(want), len(links), links)
	}
	for _, l := range links {
		if _, ok := want[l]; !ok {
			t.Errorf("unexpected link: %s", l)
		}
	}
}
