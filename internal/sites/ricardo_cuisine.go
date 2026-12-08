package sites

// RicardoCuisine ports recipe_scrapers.RicardoCuisine for ricardocuisine.com.
var ricardoCuisineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".c-recipe-instructions--ingredients .c-recipe-instructions__subtitle", ".c-recipe-instructions--ingredients .c-recipe-instructions__item")
		},
	},
}
