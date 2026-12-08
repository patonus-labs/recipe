package sites

// Whole30 ports recipe_scrapers.Whole30 for whole30.com.
var whole30Scraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-group-name.wprm-recipe-ingredient-group-name", ".wprm-recipe-ingredient")
		},
	},
}
