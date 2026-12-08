package sites

import "errors"

// Gourmandize ports recipe_scrapers.Gourmandize for gourmandize.com.
var gourmandizeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:title']", "content"), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("gourmandize: yields not provided by website")
		},
	},
}
