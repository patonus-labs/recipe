package recipe

import (
	"fmt"
	"io"
	"sort"

	"github.com/patonus-labs/recipe/internal/sites"
)

// Scrape extracts a recipe from UTF-8 HTML. The source URL may be empty; an
// empty URL runs generic schema extraction and skips site-specific lookup.
//
// Inputs are treated as untrusted: the default maximum HTML size is 10 MiB and
// can be changed with WithMaxInputBytes. Scrape does not fetch URLs. The
// returned Recipe and its slices/maps are caller-owned; see Recipe.
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error) {
	cfg := newConfig(opts)
	if cfg.maxInputBytes > 0 && int64(len(html)) > cfg.maxInputBytes {
		return nil, fmt.Errorf("%w: %d bytes exceeds limit %d", ErrInputTooLarge, len(html), cfg.maxInputBytes)
	}
	return extract(html, sourceURL, cfg)
}

// ScrapeReader extracts a recipe from UTF-8 HTML read from r. The source URL
// may be empty. It reads r to EOF, does not close r, and applies the same input
// limit as Scrape; bind the reader yourself if it can block indefinitely.
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error) {
	if r == nil {
		return nil, fmt.Errorf("recipe: nil reader")
	}
	if err := validateSourceURL(sourceURL); err != nil {
		return nil, err
	}
	cfg := newConfig(opts)
	reader := r
	if cfg.maxInputBytes > 0 {
		reader = io.LimitReader(r, cfg.maxInputBytes+1)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("recipe: reading HTML: %w", err)
	}
	if cfg.maxInputBytes > 0 && int64(len(data)) > cfg.maxInputBytes {
		return nil, fmt.Errorf("%w: input exceeds limit %d", ErrInputTooLarge, cfg.maxInputBytes)
	}
	return extract(data, sourceURL, cfg)
}

// SupportedHosts returns the registered hosts in sorted order. The returned
// slice is a fresh copy owned by the caller; mutating it does not affect the
// registry. Every returned host is accepted by the default Scrape path.
func SupportedHosts() []string {
	hosts := sites.Hosts()
	sort.Strings(hosts)
	return hosts
}
