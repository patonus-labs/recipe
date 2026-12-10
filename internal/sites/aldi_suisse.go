package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// AldiSuisse ports recipe_scrapers.AldiSuisse for aldi-suisse.ch.
// It inherits the AldiSued field implementations.
var aldiSuisseScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  aldiSuisseIngredients,
		"instructions": aldiSuisseInstructions,
	},
}

func aldiSuisseIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if ingredients := aldiSuisseVueIngredients(ctx); len(ingredients) > 0 {
		return ingredients, true, nil
	}
	if ingredients := aldiSuisseLegacyIngredients(ctx); len(ingredients) > 0 {
		return ingredients, true, nil
	}
	if ctx.Schema == nil {
		return []string{}, true, nil
	}
	return ctx.Schema.Ingredients(), true, nil
}

func aldiSuisseVueIngredients(ctx *Context) []string {
	containers := ctx.DOM.Selections("div.base-rich-text")
	for i := 0; i < containers.Length(); i++ {
		container := containers.Eq(i)
		if !strings.Contains(container.Text(), "Zutaten") {
			continue
		}
		ul := container.Find("ul").First()
		if ul.Length() == 0 {
			continue
		}
		if ingredients := aldiSuisseListIngredients(ul); len(ingredients) > 0 {
			return ingredients
		}
	}

	tags := ctx.DOM.Selections("p, h1, h2, h3, h4, h5, h6, b, strong")
	var result []string
	tags.EachWithBreak(func(_ int, tag *goquery.Selection) bool {
		if !strings.Contains(tag.Text(), "Zutaten") {
			return true
		}
		ul := tag.NextAllFiltered("ul").First()
		if ul.Length() == 0 {
			sibling := tag.Next()
			if sibling.Length() > 0 {
				if goquery.NodeName(sibling) != "ul" {
					ul = sibling.Find("ul").First()
				} else {
					ul = sibling
				}
			}
		}
		if ul.Length() == 0 {
			return true
		}
		ingredients := aldiSuisseListIngredients(ul)
		if len(ingredients) == 0 {
			return true
		}
		result = ingredients
		return false
	})
	return result
}

func aldiSuisseListIngredients(ul *goquery.Selection) []string {
	items := ul.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		var parts []string
		for part := range strings.SplitSeq(item.Text(), "\n") {
			if part = strings.TrimSpace(part); part != "" {
				parts = append(parts, part)
			}
		}
		out = append(out, strings.Join(parts, " "))
	})
	return out
}

func aldiSuisseLegacyIngredients(ctx *Context) []string {
	list := ctx.DOM.Selection("ul#recipeIngredients")
	if list == nil {
		return nil
	}
	spans := list.Find("span.receipe-list-item-text")
	if spans.Length() == 0 {
		return nil
	}
	out := make([]string, 0, spans.Length())
	spans.Each(func(_ int, span *goquery.Selection) {
		out = append(out, normalize.String(span.Text()))
	})
	return out
}

func aldiSuisseInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	raw, ok := ctx.Schema.Raw()["recipeInstructions"]
	if !ok {
		return "", true, nil
	}
	var parts []string
	switch value := raw.(type) {
	case []any:
		for _, item := range value {
			if step, ok := item.(map[string]any); ok {
				if text, ok := step["text"].(string); ok && text != "" {
					parts = append(parts, strings.ReplaceAll(text, "\u00ad", ""))
				}
			}
		}
	case map[string]any:
		if text, ok := value["text"].(string); ok && text != "" {
			parts = append(parts, strings.ReplaceAll(text, "\u00ad", ""))
		}
	}
	return strings.Join(parts, "\n"), true, nil
}
