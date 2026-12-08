package sites

// WilliamsSonoma ports recipe_scrapers.WilliamsSonoma for williams-sonoma.com.
var williamsSonomaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Williams Sonoma", true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".botLeft > h3", ".botLeft > ul > li")
		},
	},
}
