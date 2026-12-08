package sites

var purpleCarrotScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "a[href='/'][title]", "title"), true, nil
		},
	},
}
