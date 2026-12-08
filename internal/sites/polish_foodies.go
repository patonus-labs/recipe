package sites

// PolishFoodies ports recipe_scrapers.PolishFoodies for polishfoodies.com.
var polishFoodiesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients ul li")
		},
	},
}
