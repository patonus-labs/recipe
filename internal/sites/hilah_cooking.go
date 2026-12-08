package sites

import "errors"

// HilahCooking ports recipe_scrapers.HilahCooking for hilahcooking.com.
// Implemented fields: description, host, ingredient_groups
var hilahCookingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || ctx.DOM.Selection(`meta[itemprop="description"]`) == nil {
				return nil, true, errors.New("hilahcooking: description meta missing")
			}
			return Attr(ctx, `meta[itemprop="description"]`, "content"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".tasty-recipes-ingredients-body p",
				".tasty-recipes-ingredients-body ul li",
			)
		},
	},
}
