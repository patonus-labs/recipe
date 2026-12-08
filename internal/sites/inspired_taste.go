package sites

// InspiredTaste ports recipe_scrapers.InspiredTaste for inspiredtaste.net.
var inspiredTasteScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredient_heading", ".itr-ingredients p")
		},
	},
}
