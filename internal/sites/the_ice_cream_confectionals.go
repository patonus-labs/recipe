package sites

// TheIceCreamConfectionals ports recipe_scrapers.TheIceCreamConfectionals for
// theicecreamconfectionals.com.
var theIceCreamConfectionalsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients h3.dr-title", ".recipe-ingredient")
		},
	},
}
