package sites

var atelierDesChefsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"yields": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "option.yield", "value") + " Servings", true, nil
		},
	},
}
