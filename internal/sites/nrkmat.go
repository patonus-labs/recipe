package sites

import "strings"

// NRKMat ports recipe_scrapers.NRKMat for nrk.no.
// Implemented fields: author, host, ingredient_groups, yields
var nRKMatScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			caption := ctx.DOM.Selection("span.caption-cite")
			if caption == nil {
				return "", true, nil
			}
			return strings.ReplaceAll(caption.Text(), "Kilde: ", ""), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return "", true, nil
			}
			value, err := ctx.Schema.Yields()
			if err != nil {
				// Upstream swallows SchemaOrgException and returns None.
				return "", true, nil
			}
			return value, true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"h4.recipe-meta-title",
				"ul.recipe-list:not(.recipe-list-meta) > li",
			)
		},
	},
}
