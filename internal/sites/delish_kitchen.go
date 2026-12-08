package sites

// DelishKitchen ports recipe_scrapers.DelishKitchen for delishkitchen.tv.
var delishKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredient-group__header", ".ingredient")
		},
	},
}
