package sites

// NYTimes ports recipe_scrapers.NYTimes.
// Hosts: cooking.nytimes.com
// Implemented fields: host, ingredient_groups
var nYTimesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"h3[class*='ingredientgroup_name']",
				"li[class*='ingredient_ingredient']",
			)
		},
	},
}
