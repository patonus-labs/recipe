package sites

import "github.com/patonus-labs/recipe/internal/grouping"

// ACoupleCooks ports recipe_scrapers.ACoupleCooks for acouplecooks.com.
var aCoupleCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": aCoupleCooksIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return aCoupleCooksIngredients(ctx), true, nil
		},
	},
}

func aCoupleCooksIngredients(ctx *Context) []string {
	return Texts(ctx, ".tasty-recipes-ingredients-body ul li")
}

// aCoupleCooksIngredientGroups groups the site's own ingredient list with the
// Tasty Recipes bold-heading selector, matching group_ingredients(self.ingredients(), ...).
func aCoupleCooksIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		aCoupleCooksIngredients(ctx),
		ctx.DOM,
		".tasty-recipes-ingredients-body p b",
		".tasty-recipes-ingredients-body ul li",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}
