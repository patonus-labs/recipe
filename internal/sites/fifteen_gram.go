package sites

// FifteenGram ports recipe_scrapers.FifteenGram for 15gram.be.
var fifteenGramScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "15gram", true, nil
		},
		"canonical_url": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:url']", "content"), true, nil
		},
	},
}
