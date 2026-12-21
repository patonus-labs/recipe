package sites

import (
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GiangisKitchen registers giangiskitchen.com as a supported site. Its Recipe
// schema leaves description empty on older posts, while the page head still
// carries the normal meta description, so description falls back to that tag.
var giangisKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": giangisKitchenDescription,
	},
}

func giangisKitchenDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := normalize.String(Attr(ctx, `meta[name="description"]`, "content"))
	if description == "" {
		description = normalize.String(Attr(ctx, `meta[property="og:description"]`, "content"))
	}
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}
