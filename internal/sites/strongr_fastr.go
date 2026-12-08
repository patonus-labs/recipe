package sites

var strongrFastrScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Strongr Fastr", true, nil
		},
	},
}
