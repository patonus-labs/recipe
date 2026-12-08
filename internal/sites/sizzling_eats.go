package sites

import "strings"

// SizzlingEats ports recipe_scrapers.SizzlingEats for sizzlingeats.com.
var sizzlingEatsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"instructions": func(ctx *Context) (any, bool, error) {
			return sizzlingEatsInstructions(ctx), true, nil
		},
	},
}

// sizzlingEatsInstructions joins the raw WPRM instruction texts with newlines,
// preserving upstream whitespace.
func sizzlingEatsInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.Join(ctx.DOM.Texts("div.wprm-recipe-instruction-text"), "\n")
}
