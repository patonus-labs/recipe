package sites

import (
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GreatBritishChefs ports recipe_scrapers.GreatBritishChefs for
// greatbritishchefs.com.
var greatBritishChefsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": greatBritishChefsIngredientGroups,
		"yields":            greatBritishChefsYields,
	},
}

func greatBritishChefsIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(
		ctx,
		"#recipe-ingredients-start div[id] > h4",
		"#recipe-ingredients-start div[id] > ul > li",
	)
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if !ok || len(groups) != 1 || ctx == nil || ctx.Schema == nil {
		return value, handled, nil
	}
	title, titleErr := ctx.Schema.Title()
	if titleErr != nil || groups[0].Purpose != title {
		return groups, handled, nil //nolint:nilerr // keep the extracted groups
	}
	return []grouping.Group{{Ingredients: ctx.Schema.Ingredients()}}, handled, nil
}

func greatBritishChefsYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	serves := ctx.DOM.Selection(".gbcicon-serves")
	if serves == nil {
		return "", true, nil
	}
	parent := serves.Parent()
	if parent == nil || parent.Length() == 0 {
		return "", true, nil
	}
	value, err := normalize.Yields(parent.Text())
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
