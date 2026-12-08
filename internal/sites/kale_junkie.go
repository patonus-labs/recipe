package sites

import "strings"

var kaleJunkieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			return strings.Join(ctx.DOM.Texts("div.wprm-recipe-instruction-text"), "\n"), true, nil
		},
	},
}
