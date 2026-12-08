package sites

// CarlsBadCravings ports recipe_scrapers.CarlsBadCravings.
// Hosts: carlsbadcravings.com
// Implemented fields: host, ingredient_groups
var carlsBadCravingsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".wprm-recipe-group-name.wprm-recipe-ingredient-group-name.wprm-block-text-bold",
				".wprm-recipe-ingredient",
			)
		},
	},
}
