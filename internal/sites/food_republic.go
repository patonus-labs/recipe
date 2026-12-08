package sites

import (
	"errors"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// FoodRepublic ports recipe_scrapers.FoodRepublic for foodrepublic.com.
// Implemented fields: host, ingredient_groups, yields
var foodRepublicScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"yields": foodRepublicYields,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".recipe-ingredients .ingredient-section",
				".recipe-ingredients li:not(.ingredient-section)",
			)
		},
	},
}

func foodRepublicYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	amount := "0"
	servings := ctx.DOM.Selection("div.recipe-card-servings")
	if servings != nil {
		value := servings.Find("div.recipe-card-amount").First()
		if value.Length() == 0 {
			return nil, true, errors.New("foodrepublic: servings amount not found")
		}
		amount = value.Text()
	}
	yield, err := normalize.Yields(amount)
	if err != nil {
		return nil, true, err
	}
	return yield, true, nil
}
