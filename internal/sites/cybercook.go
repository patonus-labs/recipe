package sites

var cybercookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "CyberCook", true, nil
		},
	},
}
