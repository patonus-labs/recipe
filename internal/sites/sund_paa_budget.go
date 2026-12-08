package sites

import "errors"

// SundPaaBudget ports recipe_scrapers.SundPaaBudget for sundpaabudget.dk.
var sundPaaBudgetScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:description']", "content"), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("sundpaabudget: nutrients not provided by website")
		},
	},
}
