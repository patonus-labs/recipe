package sites

import "strings"

// TheModernProper ports recipe_scrapers.TheModernProper for
// themodernproper.com.
var theModernProperScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients__list-title", ".recipe-ingredients__item")
		},
		"nutrients": themodernProperNutrients,
	},
}

func themodernProperNutrients(ctx *Context) (any, bool, error) {
	results := map[string]string{}
	if ctx == nil || ctx.Schema == nil {
		return results, true, nil
	}
	container := ctx.Schema.Nutrients()
	if len(container) == 0 {
		return results, true, nil
	}

	suffixes := map[string]string{
		"calories":            "calories",
		"fatContent":          "fat",
		"saturatedFatContent": "saturated fat",
		"carbohydrateContent": "carbohydrates",
		"sugarContent":        "sugar",
		"proteinContent":      "protein",
		"sodiumContent":       "sodium",
		"fiberContent":        "fiber",
		"cholesterolContent":  "cholesterol",
	}
	for key, value := range container {
		suffix, ok := suffixes[key]
		if !ok {
			continue
		}
		if strings.HasSuffix(value, suffix) {
			results[key] = strings.TrimSpace(strings.TrimSuffix(value, suffix))
		}
	}
	return results, true, nil
}
