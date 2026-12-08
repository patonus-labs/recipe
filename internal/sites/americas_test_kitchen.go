package sites

import "strings"

var americasTestKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			ingredients := ctx.Schema.Ingredients()
			for i, ingredient := range ingredients {
				ingredients[i] = strings.ReplaceAll(ingredient, " ,", ",")
			}
			return ingredients, true, nil
		},
	},
}
