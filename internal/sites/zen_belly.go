package sites

// ZenBelly ports recipe_scrapers.ZenBelly.
// Hosts: zenbelly.com
// Implemented fields: host, ingredient_groups
var zenBellyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".tasty-recipes-ingredients-body p",
				".tasty-recipes-ingredients-body ul li",
			)
		},
	},
}
