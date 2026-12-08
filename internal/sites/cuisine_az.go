package sites

import "strings"

var cuisineAZScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			ingredients := ctx.Schema.Ingredients()
			if len(ingredients) > 0 && strings.TrimSpace(ingredients[0]) == "" {
				return ingredients[1:], true, nil
			}
			return ingredients, true, nil
		},
	},
}
