package sites

import "errors"

var epicuriousScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			author := ctx.DOM.Selection("a[itemprop='author']")
			if author == nil {
				return nil, true, errors.New("epicurious: author link not found")
			}
			return author.Text(), true, nil
		},
	},
}
