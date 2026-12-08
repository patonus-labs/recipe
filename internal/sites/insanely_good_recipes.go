package sites

// InsanelyGoodRecipes ports recipe_scrapers.InsanelyGoodRecipes.
// Hosts: insanelygoodrecipes.com
// Implemented fields: host, ingredient_groups
var insanelyGoodRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ingredient-item-group-title",
				".ingredient-item:not(.ingredient-item-group)",
			)
		},
	},
}
