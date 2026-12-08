package sites

var cookPadScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Cookpad", true, nil
		},
	},
}
