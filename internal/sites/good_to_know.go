package sites

import "github.com/patonus-labs/recipe/internal/normalize"

// GoodToKnow ports rcpr's GoodToKnow extractor. Recipes are served from
// goodto.com (goodtoknow.co.uk redirects there) and publish full Recipe JSON-LD;
// only recipeCategory needs splitting because the site stores multiple
// categories in a single comma-separated schema string.
var goodToKnowScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": goodToKnowCategory,
	},
}

func goodToKnowCategory(ctx *Context) (any, bool, error) {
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
