package sites

var steamyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ratings": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}
