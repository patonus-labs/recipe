package sites

// RealFoodTesco ports recipe_scrapers.RealFoodTesco.
// Hosts: realfood.tesco.com
// Implemented fields: host, ingredient_groups
var realFoodTescoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"h3.recipe-detail__subheading",
				"li.recipe-detail__list-item",
			)
		},
	},
}
