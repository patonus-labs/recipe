package sites

var motherThymeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "a[rel~='home'][aria-label]", "aria-label"), true, nil
		},
	},
}
