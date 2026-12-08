package sites

import "strings"

var leckerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			return strings.Join(Texts(ctx, ".bx-instruction-group__instruction-step + div p"), "\n"), true, nil
		},
	},
}
