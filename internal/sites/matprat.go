package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

const (
	matpratIngredientItemSelector = `li[class*='IngredientsGroup_ingredients-group__item']`
	matpratGroupTitleSelector     = `h3[class*='IngredientsGroup_ingredients-group__title']`
)

// matpratScraper ports recipe_scrapers.Matprat for matprat.no.
var matpratScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": matpratIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return matpratIngredients(ctx), true, nil
		},
		"nutrients": matpratNutrients,
		"site_name": func(ctx *Context) (any, bool, error) {
			return "MatPrat", true, nil
		},
	},
}

// matpratIngredients joins each ingredient list item's spans with single
// spaces, dropping empty span texts.
func matpratIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	items := ctx.DOM.Selections(matpratIngredientItemSelector)
	if items == nil {
		return nil
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		spans := item.Find("span")
		parts := make([]string, 0, spans.Length())
		spans.Each(func(_ int, span *goquery.Selection) {
			text := matpratSpanText(ctx, span)
			if text != "" {
				parts = append(parts, text)
			}
		})
		if ingredient := strings.Join(parts, " "); ingredient != "" {
			out = append(out, ingredient)
		}
	})
	return out
}

// matpratSpanText mirrors `span.get_text(" ", strip=True)` followed by
// normalize_string: text nodes are stripped and joined with a space.
func matpratSpanText(ctx *Context, span *goquery.Selection) string {
	nodes := ctx.DOM.TextNodes(span)
	parts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		node = strings.TrimSpace(node)
		if node != "" {
			parts = append(parts, node)
		}
	}
	return normalize.String(strings.Join(parts, " "))
}

func matpratIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		matpratIngredients(ctx),
		ctx.DOM,
		matpratGroupTitleSelector,
		matpratIngredientItemSelector,
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// matpratNutrients mirrors upstream's broken BS4 call, which always yields an
// empty list and therefore None.
func matpratNutrients(ctx *Context) (any, bool, error) {
	return nil, true, nil
}
