package sites

// TheCleverCarrot ports recipe_scrapers.TheCleverCarrot for
// theclevercarrot.com.
var theCleverCarrotScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tasty-recipes-ingredients-body h4", ".tasty-recipes-ingredients-body li")
		},
	},
}
