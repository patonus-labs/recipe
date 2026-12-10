package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// JustAPinch ports recipe_scrapers.JustAPinch for justapinch.com.
var justAPinchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": justAPinchIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return justAPinchIngredients(ctx), true, nil
		},
	},
}

// justAPinchIngredients joins the quantity (upstream's misspelled
// data-ingrient-quantity attribute) and the ingredient name.
func justAPinchIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("#recipe-ingredients-list > li:has([data-ingredient-name])")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		quantityText := ""
		if quantity := item.Find("[data-ingrient-quantity]").First(); quantity.Length() > 0 {
			quantityText = justAPinchSpacedText(ctx, quantity)
		}
		nameText := ""
		if name := item.Find("[data-ingredient-name]").First(); name.Length() > 0 {
			nameText = justAPinchSpacedText(ctx, name)
		}
		parts := make([]string, 0, 2)
		if quantityText != "" {
			parts = append(parts, quantityText)
		}
		if nameText != "" {
			parts = append(parts, nameText)
		}
		out = append(out, normalize.String(strings.Join(parts, " ")))
	})
	return out
}

func justAPinchIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		justAPinchIngredients(ctx),
		ctx.DOM,
		"#recipe-ingredients-list > li.lead",
		"#recipe-ingredients-list > li:has([data-ingredient-name])",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// justAPinchSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func justAPinchSpacedText(ctx *Context, selection *goquery.Selection) string {
	var parts []string
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}
