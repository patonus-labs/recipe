package sites

// BettyCrocker ports recipe_scrapers.BettyCrocker.
// Hosts: bettycrocker.com
// Implemented fields: host, ingredient_groups
var bettyCrockerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipeIngredients h3", ".recipeIngredients li")
		},
	},
}
