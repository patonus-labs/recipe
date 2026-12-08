package sites

// Delish ports recipe_scrapers.Delish.
// Hosts: delish.com
// Implemented fields: host, ingredient_groups
var delishScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-body h3", ".ingredient-lists li")
		},
	},
}
