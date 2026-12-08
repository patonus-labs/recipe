package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// BudapestCookingClass ports recipe_scrapers.BudapestCookingClass for
// budapestcookingclass.com.
var budapestCookingClassScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"image": func(ctx *Context) (any, bool, error) {
			return budapestCookingClassImage(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return budapestCookingClassIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return budapestCookingClassIngredients(ctx), true, nil
		},
	},
}

// budapestCookingClassText mirrors get_text(" ", strip=True).
func budapestCookingClassText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	parts := make([]string, 0)
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				if text := strings.TrimSpace(child.Text()); text != "" {
					parts = append(parts, text)
				}
			case "#comment", "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return strings.Join(parts, " ")
}

func budapestCookingClassImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	image := ctx.DOM.Selection(".fusion-text img.wp-image-5808, .fusion-text p img")
	if image == nil {
		return ""
	}
	if original, ok := image.Attr("data-orig-src"); ok && original != "" {
		return original
	}
	if source, ok := image.Attr("src"); ok {
		return source
	}
	return ""
}

func budapestCookingClassIngredient(item *goquery.Selection) string {
	if item == nil {
		return ""
	}
	parts := make([]string, 0, 4)
	for _, className := range []string{"amount", "unit", "name", "notes"} {
		element := item.Find(".wprm-recipe-ingredient-" + className).First()
		if element.Length() == 0 {
			continue
		}
		value := budapestCookingClassText(element)
		if value == "" {
			continue
		}
		if className == "notes" {
			value = "(" + value + ")"
		}
		parts = append(parts, value)
	}
	return strings.Join(parts, " ")
}

func budapestCookingClassIngredients(ctx *Context) []string {
	ingredients := make([]string, 0)
	if ctx == nil || ctx.DOM == nil {
		return ingredients
	}
	container := ctx.DOM.Selection(".wprm-recipe-ingredients-container")
	if container == nil {
		return ingredients
	}
	container.Find("li.wprm-recipe-ingredient").Each(func(_ int, item *goquery.Selection) {
		if ingredient := budapestCookingClassIngredient(item); ingredient != "" {
			ingredients = append(ingredients, ingredient)
		}
	})
	return ingredients
}

func budapestCookingClassRemoveRemaining(remaining []string, ingredient string) ([]string, bool) {
	for i, value := range remaining {
		if value != ingredient {
			continue
		}
		return append(remaining[:i:i], remaining[i+1:]...), true
	}
	return remaining, false
}

func budapestCookingClassIngredientGroups(ctx *Context) []grouping.Group {
	ingredients := budapestCookingClassIngredients(ctx)
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{{Ingredients: ingredients}}
	}
	container := ctx.DOM.Selection(".wprm-recipe-ingredients-container")
	if container == nil {
		return []grouping.Group{{Ingredients: ingredients}}
	}

	groups := make([]grouping.Group, 0)
	remaining := append([]string(nil), ingredients...)
	container.Find(".wprm-recipe-ingredient-group").Each(func(_ int, group *goquery.Selection) {
		purpose := ""
		if heading := group.Find(".wprm-recipe-ingredient-group-name").First(); heading.Length() > 0 {
			purpose = budapestCookingClassText(heading)
		}
		groupItems := make([]string, 0)
		group.Find("li.wprm-recipe-ingredient").Each(func(_ int, item *goquery.Selection) {
			ingredient := budapestCookingClassIngredient(item)
			var found bool
			remaining, found = budapestCookingClassRemoveRemaining(remaining, ingredient)
			if found {
				groupItems = append(groupItems, ingredient)
			}
		})
		if len(groupItems) > 0 {
			groups = append(groups, grouping.Group{
				Ingredients: groupItems,
				Purpose:     purpose,
			})
		}
	})

	if len(remaining) > 0 {
		if len(groups) > 0 {
			groups[len(groups)-1].Ingredients = append(groups[len(groups)-1].Ingredients, remaining...)
		} else {
			groups = append(groups, grouping.Group{Ingredients: remaining})
		}
	}
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: ingredients}}
	}
	return groups
}
