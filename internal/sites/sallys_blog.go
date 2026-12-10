package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

const (
	sallysBlogIngredientListClass     = "shop-studio-recipes-recipe-detail-tabs-description-ingredients__content__ingredient-list"
	sallysBlogIngredientClass         = "shop-studio-recipes-recipe-detail-tabs-description-ingredients__content__ingredient-list__ingredient"
	sallysBlogIngredientQuantityClass = "shop-studio-recipes-recipe-detail-tabs-description-ingredients__content__ingredient-list__ingredient__quantity"
	sallysBlogIngredientTitleClass    = "shop-studio-recipes-recipe-detail-tabs-description-ingredients__content__ingredient-list__ingredient__title"
	sallysBlogGroupTitleClass         = "shop-studio-recipes-recipe-detail-tabs-description-ingredients__content__ingredient-list__title"
)

// SallysBlog ports recipe_scrapers.SallysBlog for sallys-blog.de.
var sallysBlogScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Sally's Blog", true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return sallysBlogIngredients(ctx), true, nil
		},
		"ingredient_groups": sallysBlogIngredientGroups,
	},
}

func sallysBlogIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	groupings := ctx.DOM.Selections("." + sallysBlogIngredientListClass)
	if groupings == nil {
		return out
	}
	groupings.Each(func(_ int, grouping *goquery.Selection) {
		grouping.Children().Filter("." + sallysBlogIngredientClass).Each(func(_ int, ingredient *goquery.Selection) {
			quantity := ingredient.Find("." + sallysBlogIngredientQuantityClass).First()
			title := ingredient.Find("." + sallysBlogIngredientTitleClass).First()
			out = append(out, quantity.Text()+" "+title.Text())
		})
	})
	return out
}

func sallysBlogIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := sallysBlogIngredients(ctx)
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		"."+sallysBlogGroupTitleClass,
		"."+sallysBlogIngredientClass,
	)
	if err != nil {
		return nil, true, err
	}
	if len(groups) > 1 {
		return groups, true, nil
	}
	return []grouping.Group{{Ingredients: ingredients}}, true, nil
}
