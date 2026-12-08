package sites

import "regexp"

var moulinexScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": moulinexIngredients,
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Moulinex", true, nil
		},
	},
}

var moulinexSpacing = regexp.MustCompile(`([0-9])([^ .0-9])`)

func moulinexIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return []string{}, true, nil
	}
	ingredients := ctx.Schema.Ingredients()
	out := make([]string, 0, len(ingredients))
	for _, ingredient := range ingredients {
		out = append(out, moulinexSpacing.ReplaceAllString(ingredient, `${1} ${2}`))
	}
	return out, true, nil
}
