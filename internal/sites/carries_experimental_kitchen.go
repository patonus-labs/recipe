package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// CarriesExperimentalKitchen ports
// recipe_scrapers.CarriesExperimentalKitchen for
// carriesexperimentalkitchen.com.
var carriesExperimentalKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return carriesExperimentalKitchenEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return carriesExperimentalKitchenIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return carriesExperimentalKitchenIngredients(ctx), true, nil
		},
	},
}

// carriesExperimentalKitchenEquipment finds the list after the
// "Equipment needed" heading.
func carriesExperimentalKitchenEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	var list *goquery.Selection
	found := false
	ctx.DOM.Selections("h4, ul.wprm-recipe-ingredients").EachWithBreak(func(_ int, element *goquery.Selection) bool {
		if !found {
			if goquery.NodeName(element) == "h4" && strings.Contains(strings.ToLower(element.Text()), "equipment needed") {
				found = true
			}
			return true
		}
		if goquery.NodeName(element) != "ul" {
			return true
		}
		list = element
		return false
	})
	if list == nil {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

// carriesExperimentalKitchenIngredientGroups rebuilds each ingredient from its
// amount, unit, name, and notes parts, skipping the equipment section.
func carriesExperimentalKitchenIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	ctx.DOM.Selections(".wprm-recipe-ingredient-group").Each(func(_ int, group *goquery.Selection) {
		purpose := ""
		if heading := group.Find(".wprm-recipe-ingredient-group-name").First(); heading.Length() > 0 {
			purpose = carriesExperimentalKitchenStrippedText(ctx, heading)
		}
		if purpose != "" && strings.Contains(strings.ToLower(purpose), "equipment") {
			return
		}
		ingredients := []string{}
		group.Find(".wprm-recipe-ingredient").Each(func(_ int, ingredient *goquery.Selection) {
			parts := []string{}
			for _, selector := range []string{
				".wprm-recipe-ingredient-amount",
				".wprm-recipe-ingredient-unit",
				".wprm-recipe-ingredient-name",
				".wprm-recipe-ingredient-notes",
			} {
				if part := ingredient.Find(selector).First(); part.Length() > 0 {
					parts = append(parts, carriesExperimentalKitchenStrippedText(ctx, part))
				}
			}
			text := strings.Join(parts, " ")
			ingredients = append(ingredients, strings.Join(strings.Fields(text), " "))
		})
		groups = append(groups, grouping.Group{Ingredients: ingredients, Purpose: purpose})
	})
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: carriesExperimentalKitchenIngredients(ctx)}}
	}
	return groups
}

// carriesExperimentalKitchenIngredients ports the site's own ingredients
// method, which skips the equipment section and normalizes each list item.
func carriesExperimentalKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection("div.wprm-recipe-ingredients-container")
	if container == nil {
		return out
	}
	container.Find("div.wprm-recipe-ingredient-group").Each(func(_ int, group *goquery.Selection) {
		name := ""
		if header := group.Find("h4.wprm-recipe-group-name").First(); header.Length() > 0 {
			name = normalize.String(header.Text())
		}
		if strings.Contains(strings.ToLower(name), "equipment") {
			return
		}
		group.Find("li.wprm-recipe-ingredient").Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
	})
	return out
}

// carriesExperimentalKitchenStrippedText mirrors BeautifulSoup's
// get_text(strip=True): trim every text node and concatenate without a
// separator.
func carriesExperimentalKitchenStrippedText(ctx *Context, selection *goquery.Selection) string {
	var builder strings.Builder
	for _, text := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(text))
	}
	return builder.String()
}
