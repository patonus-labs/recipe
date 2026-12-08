package sites

var postPunkKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}
