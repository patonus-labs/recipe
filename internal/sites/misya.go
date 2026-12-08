package sites

var misyaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Ricette di Misya", true, nil
		},
	},
}
