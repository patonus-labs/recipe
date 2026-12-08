package sites

var directoAlPaladarScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Directo al Paladar", true, nil
		},
	},
}
