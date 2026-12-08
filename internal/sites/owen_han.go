package sites

import "strings"

// OwenHan ports recipe_scrapers.OwenHan for owen-han.com.
var owenHanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("span.author-name"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return []string{}, true, nil
			}
			return ctx.DOM.Texts("ul > li"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(owenHanInstructionsList(ctx), "\n"), true, nil
		},
		"instructions_list": func(ctx *Context) (any, bool, error) {
			return owenHanInstructionsList(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("h1.entry-title"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
	},
}

func owenHanInstructionsList(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	return ctx.DOM.Texts("ol > li")
}
