package sites

import "strings"

var noRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return noRecipesIngredients(ctx), true, nil
		},
	},
}

func noRecipesIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.Schema == nil {
		return out
	}
	for _, ingredient := range ctx.Schema.Ingredients() {
		ingredient = strings.ReplaceAll(ingredient, "((", "(")
		ingredient = strings.ReplaceAll(ingredient, "))", ")")
		out = append(out, ingredient)
	}
	return out
}
