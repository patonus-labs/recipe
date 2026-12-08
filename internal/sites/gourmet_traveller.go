package sites

import (
	"regexp"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GourmetTraveller ports recipe_scrapers.GourmetTraveller for
// gourmettraveller.com.au.
// Implemented fields: category, host, ingredient_groups, ingredients
var gourmetTravellerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": gourmetTravellerCategory,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return gourmetTravellerIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".recipe-ingredients__title",
				".recipe-ingredients__item",
			)
		},
	},
}

var gourmetTravellerCategoryLabel = regexp.MustCompile("Recipe Course")

func gourmetTravellerCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	labels := ctx.DOM.Selections("span.related-tags__label")
	if labels == nil {
		return "", true, nil
	}
	value := ""
	labels.EachWithBreak(func(_ int, label *goquery.Selection) bool {
		if !gourmetTravellerCategoryLabel.MatchString(label.Text()) {
			return true
		}
		next := label.NextAllFiltered("span").First()
		if next.Length() > 0 {
			value = normalize.String(next.Text())
		}
		return false
	})
	return value, true, nil
}

func gourmetTravellerIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.Schema == nil || ctx.DOM == nil {
		return out
	}
	ingredients := append([]string(nil), ctx.Schema.Ingredients()...)
	headings := ctx.DOM.Texts("div.recipe-ingredients__title")
	for _, heading := range headings {
		heading = normalize.String(heading)
		for i, ingredient := range ingredients {
			if ingredient == heading {
				ingredients = append(ingredients[:i], ingredients[i+1:]...)
				break
			}
		}
	}
	if ingredients == nil {
		return out
	}
	return ingredients
}
