package sites

import (
	"strings"
)

var bakedBreeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return bakedBreeInstructions(ctx), true, nil
		},
	},
}

func bakedBreeInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	instructions := ctx.DOM.Texts("div.wprm-recipe-instruction-text")
	return strings.Join(instructions, "\n")
}
