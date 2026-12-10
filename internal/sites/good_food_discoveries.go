package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

// GoodFoodDiscoveries ports recipe_scrapers.GoodFoodDiscoveries for
// goodfooddiscoveries.com.
var goodFoodDiscoveriesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			return ctx.DOM.Text("p.recipe-card-summary"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return goodFoodDiscoveriesIngredients(ctx), true, nil
		},
		"ingredient_groups": goodFoodDiscoveriesIngredientGroups,
	},
}

func goodFoodDiscoveriesIngredients(ctx *Context) []string {
	if ctx == nil || ctx.Schema == nil {
		return nil
	}
	ingredients := ctx.Schema.Ingredients()
	out := make([]string, 0, len(ingredients))
	for _, ingredient := range ingredients {
		out = append(out, strings.ReplaceAll(strings.ReplaceAll(ingredient, "u003cbu003e", ""), "u003c/bu003e", ""))
	}
	return out
}

func goodFoodDiscoveriesIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	ingredients := goodFoodDiscoveriesIngredients(ctx)
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		".ingredient-item-group-title",
		".ingredient-item:not(.ingredient-item-group)",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}
