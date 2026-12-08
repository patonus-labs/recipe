package sites

import "strings"

var vegolosiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return strings.TrimSpace(ctx.DOM.Text("h1")), true, nil
		},
	},
}
