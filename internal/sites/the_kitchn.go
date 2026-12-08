package sites

// TheKitchn ports recipe_scrapers.TheKitchn for thekitchn.com.
var theKitchnScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".Recipe__ingredientsGroupName", ".Recipe__ingredient")
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "The Kitchn", true, nil
		},
	},
}
