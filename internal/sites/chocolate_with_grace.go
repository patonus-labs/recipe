package sites

var chocolateWithGraceScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Chocolate with Grace", true, nil
		},
	},
}
