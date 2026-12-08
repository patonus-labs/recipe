package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// AldiSued ports recipe_scrapers.AldiSued for aldi-sued.de, aldi.hu, and
// aldi.it.
var aldiSuedScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  aldiSuedIngredients,
		"instructions": aldiSuedInstructions,
	},
}

func aldiSuedIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.DOM != nil {
		if ingredients := aldiSuedVueIngredients(ctx); len(ingredients) > 0 {
			return ingredients, true, nil
		}
		if ingredients := aldiSuedLegacyIngredients(ctx); len(ingredients) > 0 {
			return ingredients, true, nil
		}
	}
	if ctx.Schema == nil {
		return []string{}, true, nil
	}
	return ctx.Schema.Ingredients(), true, nil
}

// aldiSuedVueIngredients mirrors the Nuxt/Vue template parser. It first looks
// for a Zutaten section under div.base-rich-text, then falls back to headings
// or labels followed by a sibling list.
func aldiSuedVueIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	containers := ctx.DOM.Selections("div.base-rich-text")
	for i := 0; i < containers.Length(); i++ {
		container := containers.Eq(i)
		if !strings.Contains(container.Text(), "Zutaten") {
			continue
		}
		list := container.Find("ul").First()
		if list.Length() == 0 {
			continue
		}
		if ingredients := aldiSuedListIngredients(list); len(ingredients) > 0 {
			return ingredients
		}
	}

	tags := ctx.DOM.Selections("p, h1, h2, h3, h4, h5, h6, b, strong")
	var result []string
	tags.EachWithBreak(func(_ int, tag *goquery.Selection) bool {
		if !strings.Contains(tag.Text(), "Zutaten") {
			return true
		}
		list := tag.NextAllFiltered("ul").First()
		if list.Length() == 0 {
			sibling := tag.Next()
			if sibling.Length() > 0 {
				if goquery.NodeName(sibling) == "ul" {
					list = sibling
				} else {
					list = sibling.Find("ul").First()
				}
			}
		}
		if list.Length() == 0 {
			return true
		}
		ingredients := aldiSuedListIngredients(list)
		if len(ingredients) == 0 {
			return true
		}
		result = ingredients
		return false
	})
	return result
}

func aldiSuedListIngredients(list *goquery.Selection) []string {
	items := list.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		var parts []string
		for _, part := range strings.Split(strings.TrimSpace(item.Text()), "\n") {
			if part = strings.TrimSpace(part); part != "" {
				parts = append(parts, part)
			}
		}
		out = append(out, strings.Join(parts, " "))
	})
	return out
}

func aldiSuedLegacyIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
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

func aldiSuedInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.Schema == nil {
		return "", true, nil
	}
	raw, ok := ctx.Schema.Raw()["recipeInstructions"]
	if !ok {
		return "", true, nil
	}
	var parts []string
	if steps, ok := raw.([]any); ok {
		for _, item := range steps {
			step, ok := item.(map[string]any)
			if !ok {
				continue
			}
			text, ok := step["text"].(string)
			if !ok || text == "" {
				continue
			}
			parts = append(parts, strings.ReplaceAll(text, "\u00ad", ""))
		}
	}
	return strings.Join(parts, "\n"), true, nil
}
