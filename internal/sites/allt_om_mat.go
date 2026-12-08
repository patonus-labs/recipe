package sites

// AlltOmMat ports recipe_scrapers.AlltOmMat for alltommat.se.
var alltOmMatScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-section h2", ".ingredients-list li")
		},
	},
}
