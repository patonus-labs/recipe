package sites

// LivelyTable ports recipe_scrapers.LivelyTable for livelytable.com.
var livelyTableScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tasty-recipes-ingredients-body h4", ".tasty-recipes-ingredients-body li")
		},
	},
}
