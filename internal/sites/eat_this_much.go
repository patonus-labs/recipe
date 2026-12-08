package sites

var eatThisMuchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Eat This Much", true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Eat This Much", true, nil
		},
	},
}
