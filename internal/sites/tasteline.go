package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Tasteline ports recipe_scrapers.Tasteline for tasteline.com.
var tastelineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": tastelineIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return tastelineIngredients(ctx), true, nil
		},
	},
}

func tastelineIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("li.Ingredient")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(tastelineSpacedText(ctx, item)))
	})
	return out
}

func tastelineIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		tastelineIngredients(ctx),
		ctx.DOM,
		"h3.u-col-span-2",
		"li.Ingredient",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// tastelineSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func tastelineSpacedText(ctx *Context, selection *goquery.Selection) string {
	var parts []string
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}
