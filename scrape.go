package recipe

import (
	"fmt"
	"io"
	"sort"

	"github.com/patonus-labs/recipe/internal/sites"
)

// Scrape extracts a recipe from UTF-8 HTML. The source URL may be empty; an
// empty URL runs generic schema extraction and skips site-specific lookup.
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error) {
	return extract(html, sourceURL, newConfig(opts))
}

// ScrapeReader extracts a recipe from UTF-8 HTML read from r. The source URL
// may be empty.
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return Scrape(data, sourceURL, opts...)
}

// SupportedHosts returns the registered hosts in sorted order.
func SupportedHosts() []string {
	hosts := make([]string, 0, len(sites.Registry))
	for host := range sites.Registry {
		hosts = append(hosts, host)
	}
	sort.Strings(hosts)
	return hosts
}
