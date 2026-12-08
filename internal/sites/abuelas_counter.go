package sites

// AbuelasCounter ports recipe_scrapers.AbuelasCounter for abuelascounter.com.
var abuelasCounterScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredient-item-group-title", ".wpzoom-rcb-ingredient-name")
		},
	},
}
