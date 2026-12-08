package sites

import "strings"

// BigOven ports recipe_scrapers.BigOven for bigoven.com.
var bigOvenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "div.yield")
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "span.ingredient.ingHeading", "span.ingredient:not(.ingHeading)")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div.instructions p"), "\n"), true, nil
		},
	},
}
