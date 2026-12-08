package sites

// BBCFood ports recipe_scrapers.BBCFood.
// Hosts: bbc.co.uk, bbc.com
// Implemented fields: host, ingredient_groups, title
var bBCFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				`.recipe-ingredients__sub-heading, [data-testid="recipe-ingredients"] > h3`,
				`.recipe-ingredients__list-item, [data-testid="recipe-ingredients"] li`,
			)
		},
	},
}
