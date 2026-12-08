package sites

import "strings"

var kennyMcGovernScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div.wprm-recipe-instruction-text"), "\n"), true, nil
		},
	},
}
