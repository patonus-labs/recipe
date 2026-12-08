package sites

import "strings"

var primalEdgeHealthScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return primalEdgeHealthIngredients(ctx), true, nil
		},
	},
}

func primalEdgeHealthIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.Schema == nil {
		return out
	}
	for _, ingredient := range ctx.Schema.Ingredients() {
		out = append(out, strings.ReplaceAll(ingredient, "\u00c2", ""))
	}
	return out
}
