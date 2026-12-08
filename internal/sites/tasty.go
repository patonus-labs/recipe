package sites

// Tasty ports recipe_scrapers.Tasty.
// Hosts: tasty.co
// Implemented fields: host, ingredient_groups
var tastyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredient-section-name", ".ingredient")
		},
	},
}
