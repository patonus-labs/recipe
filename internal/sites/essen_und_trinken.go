package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// EssenUndTrinken ports recipe_scrapers.EssenUndTrinken for
// essen-und-trinken.de.
var essenUndTrinkenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return essenUndTrinkenIngredients(ctx), true, nil
		},
		"ingredient_groups": essenUndTrinkenIngredientGroups,
	},
}

func essenUndTrinkenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	labels := ctx.DOM.Selections(".recipe-ingredients__label")
	if labels == nil {
		return out
	}
	labels.Each(func(_ int, label *goquery.Selection) {
		amount := ""
		if element := essenUndTrinkenPreviousSibling(label, "x-beautify-number"); element != nil {
			amount = essenUndTrinkenSeparatedText(ctx, element)
		}
		labelText := essenUndTrinkenSeparatedText(ctx, label)
		out = append(out, essenUndTrinkenJoinNonEmpty(amount, labelText))
	})
	return out
}

func essenUndTrinkenIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := essenUndTrinkenIngredients(ctx)
	fallback := []grouping.Group{{Ingredients: ingredients}}
	if ctx == nil || ctx.DOM == nil {
		return fallback, true, nil
	}
	container := ctx.DOM.Selection(".recipe-ingredients__list")
	if container == nil {
		return fallback, true, nil
	}
	separators := container.Find(".recipe-ingredients__separator")
	if separators == nil || separators.Length() == 0 {
		return fallback, true, nil
	}

	groups := []grouping.Group{}
	current := []string{}
	purpose := ""
	hasPurpose := false

	container.Children().Each(func(_ int, element *goquery.Selection) {
		if element.HasClass("recipe-ingredients__separator") {
			if hasPurpose && len(current) > 0 {
				groups = append(groups, grouping.Group{
					Ingredients: current,
					Purpose:     purpose,
				})
			}
			heading := element.Find("p").First()
			if heading.Length() > 0 {
				purpose = essenUndTrinkenSeparatedText(ctx, heading)
				hasPurpose = true
			} else {
				purpose = ""
				hasPurpose = false
			}
			current = []string{}
			return
		}
		if goquery.NodeName(element) != "x-beautify-number" {
			return
		}
		amount := essenUndTrinkenSeparatedText(ctx, element)
		label := essenUndTrinkenNextSibling(element, "p.recipe-ingredients__label")
		if label == nil {
			return
		}
		current = append(current, essenUndTrinkenJoinNonEmpty(amount, essenUndTrinkenSeparatedText(ctx, label)))
	})

	if hasPurpose && len(current) > 0 {
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     purpose,
		})
	}
	return groups, true, nil
}

// essenUndTrinkenSeparatedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func essenUndTrinkenSeparatedText(ctx *Context, selection *goquery.Selection) string {
	parts := make([]string, 0)
	for _, node := range ctx.DOM.TextNodes(selection) {
		node = strings.TrimSpace(node)
		if node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}

func essenUndTrinkenJoinNonEmpty(parts ...string) string {
	nonEmpty := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}
	return strings.Join(nonEmpty, " ")
}

func essenUndTrinkenPreviousSibling(selection *goquery.Selection, selector string) *goquery.Selection {
	for sibling := selection.Prev(); sibling.Length() > 0; sibling = sibling.Prev() {
		if sibling.Is(selector) {
			return sibling
		}
	}
	return nil
}

func essenUndTrinkenNextSibling(selection *goquery.Selection, selector string) *goquery.Selection {
	for sibling := selection.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		if sibling.Is(selector) {
			return sibling
		}
	}
	return nil
}
