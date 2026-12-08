package sites

// AllTheHealthyThings ports recipe_scrapers.AllTheHealthyThings.
// Hosts: allthehealthythings.com
// Implemented fields: host, ingredient_groups
var allTheHealthyThingsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tasty-recipes-ingredients-body strong", ".tasty-recipes-ingredients-body li")
		},
	},
}
