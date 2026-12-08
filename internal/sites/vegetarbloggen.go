package sites

import "strings"

// Vegetarbloggen ports recipe_scrapers.Vegetarbloggen for vegetarbloggen.no.
var vegetarbloggenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return "", true, nil
			}
			return strings.TrimSpace(ctx.Schema.Instructions()), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Vegetarbloggen", true, nil
		},
	},
}
