package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// JoyTheBaker ports recipe_scrapers.JoyTheBaker for joythebaker.com.
var joyTheBakerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"total_time": func(ctx *Context) (any, bool, error) {
			return joyTheBakerMinutes(ctx, "span.tasty-recipes-total-time")
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return joyTheBakerMinutes(ctx, "span.tasty-recipes-cook-time")
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return joyTheBakerMinutes(ctx, "span.tasty-recipes-prep-time")
		},
		"ingredient_groups": joyTheBakerIngredientGroups,
	},
}

func joyTheBakerMinutes(ctx *Context, selector string) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has(selector) {
		return nil, true, nil
	}
	value, ok, err := normalize.Minutes(ctx.DOM.Text(selector))
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return value, true, nil
}

// joyTheBakerIngredientGroups pairs every paragraph with the ingredient list
// at the same position, matching the upstream zip() behavior without grouping
// the schema ingredient list.
func joyTheBakerIngredientGroups(ctx *Context) (any, bool, error) {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups, true, nil
	}
	body := ctx.DOM.Selection("div.tasty-recipes-ingredients-body")
	if body == nil {
		return groups, true, nil
	}
	titles := body.Find("p")
	lists := body.Find("ul")
	count := titles.Length()
	if lists.Length() < count {
		count = lists.Length()
	}
	for i := 0; i < count; i++ {
		ingredients := []string{}
		lists.Eq(i).Find("li").Each(func(_ int, item *goquery.Selection) {
			ingredients = append(ingredients, item.Text())
		})
		groups = append(groups, grouping.Group{
			Ingredients: ingredients,
			Purpose:     titles.Eq(i).Text(),
		})
	}
	return groups, true, nil
}
