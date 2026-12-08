package sites

// NaturallyElla ports recipe_scrapers.NaturallyElla for naturallyella.com.
var naturallyEllaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-ingredient-group h5", ".wprm-recipe-ingredient-group li")
		},
	},
}
