package sites

import "github.com/patonus-labs/recipe/internal/normalize"

// OliveMagazine ports rcpr's olivemagazine.com extractor. The page publishes
// full Recipe JSON-LD; only recipeCategory needs splitting because the site
// stores multiple categories in a single comma-separated schema string.
var oliveMagazineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": oliveMagazineCategory,
	},
}

func oliveMagazineCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	category, err := ctx.Schema.Category()
	if err != nil {
		return nil, false, nil //nolint:nilerr // schema category unavailable; leave fallback unchanged
	}
	if category == "" {
		return nil, false, nil
	}
	out := normalize.CSVTags(category, false)
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}
