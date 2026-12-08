package sites

import "strings"

// SavvySavingCouple ports recipe_scrapers.SavvySavingCouple for
// savvysavingcouple.net.
var savvySavingCoupleScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"instructions": func(ctx *Context) (any, bool, error) {
			return savvySavingCoupleInstructions(ctx), true, nil
		},
	},
}

// savvySavingCoupleInstructions joins the raw WPRM instruction texts with
// newlines, preserving upstream whitespace.
func savvySavingCoupleInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.Join(ctx.DOM.Texts("div.wprm-recipe-instruction-text"), "\n")
}
