package recipe

import "io"

// Scrape extracts a recipe from UTF-8 HTML. The source URL may be empty.
//
// This revision contains the public contract only; it currently returns
// ErrNotFound and does not parse html.
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error) {
	_, _, _ = html, sourceURL, opts
	return nil, ErrNotFound
}

// ScrapeReader extracts a recipe from UTF-8 HTML read from r. The source URL
// may be empty.
//
// This revision contains the public contract only; it currently returns
// ErrNotFound and does not read r.
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error) {
	_, _ = r, sourceURL
	return Scrape(nil, sourceURL, opts...)
}

// SupportedHosts returns the registered hosts in sorted order. The registry is
// empty in the skeleton.
func SupportedHosts() []string {
	return []string{}
}
