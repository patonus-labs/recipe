package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// AmbitiousKitchen ports recipe_scrapers.AmbitiousKitchen for
// ambitiouskitchen.com.
// Implemented fields: host, ingredient_groups, ingredients
var ambitiousKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return ambitiousKitchenIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return ambitiousKitchenIngredientGroups(ctx), true, nil
		},
	},
}

func ambitiousKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if ambitiousKitchenIsGroupHeader(element) {
			return
		}
		out = append(out, ambitiousKitchenSeparatedText(ctx, element))
	})
	return out
}

func ambitiousKitchenIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return groups
	}
	purpose := ""
	current := []string{}
	flush := func() {
		if len(current) == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     purpose,
		})
		current = []string{}
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if ambitiousKitchenIsGroupHeader(element) {
			flush()
			name := element.Find(".wprm-recipe-ingredient-name").First()
			purpose = ambitiousKitchenStrippedText(ctx, name)
			return
		}
		current = append(current, ambitiousKitchenSeparatedText(ctx, element))
	})
	flush()
	return groups
}

func ambitiousKitchenIsGroupHeader(element *goquery.Selection) bool {
	name := element.Find(".wprm-recipe-ingredient-name").First()
	if name.Length() == 0 || name.Find("strong").Length() == 0 {
		return false
	}
	return element.Find(".wprm-recipe-ingredient-amount").Length() == 0 &&
		element.Find(".wprm-recipe-ingredient-unit").Length() == 0
}

// ambitiousKitchenSeparatedText mirrors BeautifulSoup's
// get_text(" ", strip=True): every stripped non-empty text node is joined with
// a single space.
func ambitiousKitchenSeparatedText(ctx *Context, element *goquery.Selection) string {
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(element) {
		if node = strings.TrimSpace(node); node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}

// ambitiousKitchenStrippedText mirrors BeautifulSoup's get_text(strip=True)
// without a separator.
func ambitiousKitchenStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
