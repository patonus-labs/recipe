package sites

// GoodStuffRecipes ports recipe_scrapers.goodstuffrecipes for goodstuff.recipes.
var goodStuffRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
