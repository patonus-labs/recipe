package sites

// CookFastRecipes ports recipe_scrapers.CookFastRecipes for cookfastrecipes.com.
var cookFastRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-list h4", ".ingredients-list .ingredient-item label")
		},
	},
}
