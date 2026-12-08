package sites

import "regexp"

var cookWellNutritionPattern = regexp.MustCompile(`\{\\"calories\\":(\d+),\\"carbohydrates\\":(\d+),\\"fat\\":(\d+),\\"protein\\":(\d+)\}`)

var cookWellScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"nutrients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			scripts := ctx.DOM.Selections("script")
			for i := 0; i < scripts.Length(); i++ {
				match := cookWellNutritionPattern.FindStringSubmatch(scripts.Eq(i).Text())
				if match == nil {
					continue
				}
				return map[string]string{
					"calories":            match[1],
					"carbohydrateContent": match[2] + " g",
					"fatContent":          match[3] + " g",
					"proteinContent":      match[4] + " g",
				}, true, nil
			}
			if ctx.Schema == nil {
				return map[string]string{}, true, nil
			}
			return ctx.Schema.Nutrients(), true, nil
		},
	},
}
