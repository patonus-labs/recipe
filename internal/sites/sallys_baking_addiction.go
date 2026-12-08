package sites

// SallysBakingAddiction ports recipe_scrapers.SallysBakingAddiction for
// sallysbakingaddiction.com.
var sallysBakingAddictionScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tasty-recipes-ingredients-body h4", "li[data-tr-ingredient-checkbox]")
		},
	},
}
