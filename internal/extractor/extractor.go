package extractor

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func ExtractLinks(htmlBytes []byte, baseURL string) ([]string, error) {
	doc, err := html.Parse(bytes.NewReader(htmlBytes))
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	baseHost := normalizeHost(base)
	seen := make(map[string]struct{})
	var links []string
	walkLinks(doc, base, baseHost, seen, &links)
	// Remove default port from output URLs
	for i, l := range links {
		u, err := url.Parse(l)
		if err == nil {
			u.Host = normalizeHost(u)
			u.Fragment = "" // Always drop fragments
			links[i] = u.String()
		}
	}
	return links, nil
}

func normalizeHost(u *url.URL) string {
	hostname := u.Hostname()
	port := u.Port()

	if port == "" {
		return hostname
	}

	if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		return hostname
	}

	return u.Host
}

func walkLinks(n *html.Node, base *url.URL, baseHost string, seen map[string]struct{}, links *[]string) {
	if n.Type == html.ElementNode && n.Data == "a" {
		foundHref := false
		for _, a := range n.Attr {
			if a.Key == "href" && a.Val != "" && !foundHref {
				foundHref = true
				href := strings.TrimSpace(a.Val)
				u, err := base.Parse(href)
				if err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "") {
					host := normalizeHost(u)
					if host == baseHost {
						u.Host = host
						u.Fragment = "" // Always drop fragments
						norm := u.String()
						if _, ok := seen[norm]; !ok {
							seen[norm] = struct{}{}
							*links = append(*links, norm)
						}
					}
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkLinks(c, base, baseHost, seen, links)
	}
}
