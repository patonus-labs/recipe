package recipe

import (
	"fmt"
	"io"
)

// Scrape extracts a recipe from UTF-8 HTML. The source URL may be empty.
//
// This revision contains the public contract only; it currently returns
// ErrNotFound and does not parse html.
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error) {
	return extract(html, sourceURL, newConfig(opts))
}

// ScrapeReader extracts a recipe from UTF-8 HTML read from r. The source URL
// may be empty.
//
// This revision contains the public contract only; it currently returns
// ErrNotFound and does not read r.
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return Scrape(data, sourceURL, opts...)
}

// SupportedHosts returns the registered hosts in sorted order. The registry is
// empty in the skeleton.
func SupportedHosts() []string {
	return []string{}
}
