package sites

import (
	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Context is the parsed input available to a site-specific field function.
type Context struct {
	HTML      []byte
	URL       string
	DOM       *dom.Document
	Schema    *schema.Data
	OpenGraph *opengraph.Data
	// Ingredients is the effective ingredient list after site overrides. It is
	// used by ingredient-group helpers so custom groups match custom ingredients.
	Ingredients []string
}

// FieldFunc returns a site-specific field value. handled is false when the
// site method does not apply to this page and schema fallback should run.
//
// The "instructions" field may return a string, []string, or
// []schema.Instruction. Structured values must be normalized by the site
// function; the extraction layer preserves them without a second HTML pass.
type FieldFunc func(*Context) (value any, handled bool, err error)

// Scraper is the implementation side of a ported site class. The metadata side
// lives in Site.
type Scraper struct {
	Fields map[string]FieldFunc
}
