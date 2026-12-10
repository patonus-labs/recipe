package sites

import (
	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Context is the parsed input available to a site-specific field function.
type Context struct {
	// HTML is the original source bytes.
	HTML []byte
	// URL is the caller-supplied source URL.
	URL string
	// DOM is the parsed, filtered document.
	DOM *dom.Document
	// Schema is the generic schema extraction result.
	Schema *schema.Data
	// OpenGraph is the OpenGraph metadata, or nil when absent.
	OpenGraph *opengraph.Data
	// Ingredients is the effective ingredient list after site overrides. It is
	// used by ingredient-group helpers so custom groups match custom ingredients.
	Ingredients []string
	// Cache holds per-scrape scratch values for site helpers. It is internal to
	// the sites package; callers must not rely on its contents.
	Cache map[string]any
}

// FieldFunc returns a site-specific field value. handled is false when the
// site method does not apply to this page and schema fallback should run.
// handled true is authoritative, including a nil or empty value: an empty
// override suppresses schema fallback for that field and is reported through
// Recipe.Missing when the final value is empty.
//
// The "instructions" field may return a string, []string, or
// []schema.Instruction. Structured values must be normalized by the site
// function; the extraction layer preserves them without a second HTML pass.
type FieldFunc func(*Context) (value any, handled bool, err error)

// Scraper is the implementation side of a ported site class. The metadata side
// lives in Site.
type Scraper struct {
	// Fields maps a Recipe field name to its implementation. It is read-only
	// after package initialization.
	Fields map[string]FieldFunc
}
