package sites

// BBCGoodFood ports recipe_scrapers.BBCGoodFood for bbcgoodfood.com.
var bBCGoodFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "h3.ingredients-list__heading", "li.ingredients-list__item")
		},
	},
}
