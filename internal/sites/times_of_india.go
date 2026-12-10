package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// TimesOfIndia ports recipe_scrapers.TimesOfIndia for recipes.timesofindia.com.
var timesOfIndiaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": timesOfIndiaIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return timesOfIndiaIngredients(ctx), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, "meta[http-equiv='content-language']", "content")), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Times of India - Recipes", true, nil
		},
	},
}

func timesOfIndiaIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("#ingredata")
	if container == nil {
		return nil
	}
	labels := container.Find("label.clearfix")
	if labels == nil {
		return nil
	}
	ingredients := make([]string, 0, labels.Length())
	labels.Each(func(_ int, label *goquery.Selection) {
		ingredients = append(ingredients, normalize.String(label.Text()))
	})
	return ingredients
}

func timesOfIndiaIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := timesOfIndiaIngredients(ctx)
	if ctx == nil || ctx.HTML == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		".specialingrs span",
		"ul[data-convert] label.clearfix",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}
