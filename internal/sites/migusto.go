package sites

var migustoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:image']", "content"), true, nil
		},
	},
}
