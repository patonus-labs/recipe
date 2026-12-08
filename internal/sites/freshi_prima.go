package sites

import (
	"errors"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// FreshiPrima ports recipe_scrapers.FreshiPrima for fresh.iprima.cz.
var freshiPrimaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": freshiPrimaIngredientGroups,
		"yields":            freshiPrimaYields,
	},
}

func freshiPrimaYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	points := ctx.DOM.Selections(".recipe-main-points-molecule .main-point")
	if points == nil {
		return nil, true, errors.New("freshiprima: servings point not found")
	}
	var servings *goquery.Selection
	points.EachWithBreak(func(_ int, point *goquery.Selection) bool {
		if point.Find(".i-person").Length() > 0 {
			servings = point
			return false
		}
		return true
	})
	if servings == nil {
		return nil, true, errors.New("freshiprima: servings point not found")
	}
	value, err := normalize.Yields(servings.Text())
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

// freshiPrimaIngredientGroups falls back to the default grouping when there is
// at most one ingredient box, matching the upstream super() call.
func freshiPrimaIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	boxes := ctx.DOM.Selections(".ingredients-box")
	if boxes == nil || boxes.Length() <= 1 {
		return Grouped(ctx, "", "")
	}
	return Grouped(ctx, ".ingredients-box h3", ".ingredients-box li")
}
