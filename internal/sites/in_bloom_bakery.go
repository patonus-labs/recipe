package sites

var inBloomBakeryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "In Bloom Bakery", true, nil
		},
	},
}
