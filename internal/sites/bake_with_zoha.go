package sites

// BakeWithZoha ports recipe_scrapers.BakeWithZoha for bakewithzoha.com.
var bakeWithZohaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tasty-recipes-ingredients p strong", ".tasty-recipes-ingredients li")
		},
	},
}
