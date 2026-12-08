package sites

var foodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Food.com", true, nil
		},
	},
}
