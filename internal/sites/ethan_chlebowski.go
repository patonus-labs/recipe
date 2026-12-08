package sites

// EthanChlebowski ports recipe_scrapers.EthanChlebowski for
// ethanchlebowski.com.
var ethanChlebowskiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cuisine": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "head meta[property='og:description']", "content"), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}
