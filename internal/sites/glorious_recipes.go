package sites

// GloriousRecipes ports recipe_scrapers.GloriousRecipes for
// gloriousrecipes.com.
var gloriousRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients ul li")
		},
	},
}
