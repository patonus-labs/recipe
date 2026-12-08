package sites

import "regexp"

var womensWeeklyFoodStepNumber = regexp.MustCompile(`\d+\.\n`)

// WomensWeeklyFood ports recipe_scrapers.WomensWeeklyFood for
// womensweeklyfood.com.au.
var womensWeeklyFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return womensWeeklyFoodInstructions(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, ".recipe-ingredients__item span[itemprop='ingredients']"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients__title", ".recipe-ingredients__item span[itemprop='ingredients']")
		},
	},
}

func womensWeeklyFoodInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	return womensWeeklyFoodStepNumber.ReplaceAllString(ctx.Schema.Instructions(), "")
}
